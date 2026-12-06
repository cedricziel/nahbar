package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/auth"
	"matthias/api/internal/db"
)

type setPasswordRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
	device
}

// setPassword redeems an invitation or reset link. Unknown, used, expired
// and blocked links get the same answer, and every failure per client
// address counts against the login failure budget.
func (s *Server) setPassword(w http.ResponseWriter, r *http.Request) {
	var req setPasswordRequest
	if err := decode(r, &req); err != nil || req.Token == "" || req.Password == "" {
		fail(w, http.StatusBadRequest, "token and password are required")
		return
	}
	refund, ok := s.takeFailureSlot(w, "set-password-ip:"+s.clientIP(r).String())
	if !ok {
		return
	}
	if err := auth.ValidatePassword(req.Password); err != nil {
		refund()
		failWith(w, http.StatusBadRequest, err.Error(), userMessages[err.Error()])
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		refund()
		fail(w, http.StatusInternalServerError, "could not hash password")
		return
	}
	err = pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		return redeemLink(r.Context(), tx, hashAPIKey(req.Token), hash, req.normalized())
	})
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusBadRequest, "invalid or expired link")
		return
	}
	refund()
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not set password")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type changePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

// changePassword replaces the caller's password. It revokes every other
// session and answers with a fresh token for this one.
func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req changePasswordRequest
	if err := decode(r, &req); err != nil || req.CurrentPassword == "" || req.NewPassword == "" {
		fail(w, http.StatusBadRequest, "currentPassword and newPassword are required")
		return
	}
	refund, ok := s.takeFailureSlot(w, "change-password:"+c.UserID)
	if !ok {
		return
	}
	var current *string
	if err := s.q(r).QueryRow(r.Context(), `SELECT password_hash FROM users WHERE id=$1`, c.UserID).Scan(&current); err != nil {
		refund()
		fail(w, http.StatusInternalServerError, "could not load user")
		return
	}
	if current == nil || !auth.CheckPassword(*current, req.CurrentPassword) {
		fail(w, http.StatusBadRequest, "current password is wrong")
		return
	}
	refund()
	if err := auth.ValidatePassword(req.NewPassword); err != nil {
		failWith(w, http.StatusBadRequest, err.Error(), userMessages[err.Error()])
		return
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not hash password")
		return
	}
	claims := *c
	if err := s.q(r).QueryRow(r.Context(), `
		UPDATE users SET password_hash=$1, password_changed_at=now()
		WHERE id=$2 RETURNING token_version`, hash, c.UserID).Scan(&claims.TokenVersion); err != nil {
		fail(w, http.StatusInternalServerError, "could not change password")
		return
	}
	s.audit(r, "change_password", "user", c.UserID, nil, nil)
	s.writeSession(w, &claims)
}

// takeFailureSlot reserves one attempt in the failure budget of key. When the
// budget is spent it answers 429 itself and reports false.
func (s *Server) takeFailureSlot(w http.ResponseWriter, key string) (refund func(), ok bool) {
	refund, retry, ok := s.loginFailures.Take(key)
	if !ok {
		w.Header().Set("Retry-After", retryAfterSeconds(retry))
		fail(w, http.StatusTooManyRequests, "too many failed attempts, try again later")
	}
	return refund, ok
}

// redeemLink sets the password of the link's login. The device an invitation
// is redeemed on becomes the login's first approved device.
func redeemLink(ctx context.Context, tx pgx.Tx, tokenHash, passwordHash string, d device) error {
	var userID, tenantID, purpose string
	err := tx.QueryRow(ctx, `SELECT user_id::text, tenant_id::text FROM redeem_password_token($1, $2)`,
		tokenHash, passwordHash).Scan(&userID, &tenantID)
	if err != nil || !d.valid() {
		return err
	}
	// The link's table is visible within its tenant only.
	if err := db.WithActor(ctx, tx, db.Actor{TenantID: tenantID, Channel: "public", UserID: userID}); err != nil {
		return err
	}
	if err := tx.QueryRow(ctx, `SELECT purpose FROM password_tokens WHERE token_hash=$1`, tokenHash).Scan(&purpose); err != nil {
		return err
	}
	if purpose != "invite" {
		return nil
	}
	return approveOwnDevice(ctx, tx, tenantID, userID, d)
}
