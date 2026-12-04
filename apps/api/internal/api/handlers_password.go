package api

import (
	"errors"
	"math"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/auth"
)

type setPasswordRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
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
	var userID string
	err = s.db.QueryRow(r.Context(), `SELECT user_id::text FROM redeem_password_token($1, $2)`,
		hashAPIKey(req.Token), hash).Scan(&userID)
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
	s.writeSession(w, claims)
}

// takeFailureSlot reserves one attempt in the failure budget of key. When the
// budget is spent it answers 429 itself and reports false.
func (s *Server) takeFailureSlot(w http.ResponseWriter, key string) (refund func(), ok bool) {
	refund, retry, ok := s.loginFailures.Take(key)
	if !ok {
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(retry.Seconds()))))
		fail(w, http.StatusTooManyRequests, "too many failed attempts, try again later")
	}
	return refund, ok
}
