package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"

	"matthias/api/internal/accessdelivery"
	"matthias/api/internal/auth"
	"matthias/api/internal/db"
	"matthias/api/internal/fieldcheck"
	"matthias/api/internal/passwordlink"
	"matthias/api/internal/ratelimit"
)

const passwordResetWindow = 15 * time.Minute

type passwordResetRequests struct {
	perAddress *ratelimit.FailureLimiter
	perContact *ratelimit.FailureLimiter
	slots      chan struct{}
	jobs       sync.WaitGroup
}

func newPasswordResetRequests() *passwordResetRequests {
	return &passwordResetRequests{
		perAddress: ratelimit.NewFailureLimiter(10, passwordResetWindow, nil),
		perContact: ratelimit.NewFailureLimiter(3, passwordResetWindow, nil),
		slots:      make(chan struct{}, 16),
	}
}

type forgotPasswordRequest struct {
	Email   string                 `json:"email"`
	Phone   string                 `json:"phone"`
	Channel accessdelivery.Channel `json:"channel"`
}

var (
	internationalResetPhone = regexp.MustCompile(`^[+][1-9][0-9]{6,14}$`)
	nationalResetPhone      = regexp.MustCompile(`^0[1-9][0-9]{5,12}$`)
)

func (req *forgotPasswordRequest) normalize() bool {
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Phone = strings.TrimSpace(req.Phone)
	if req.Channel != accessdelivery.Email && req.Channel != accessdelivery.SMS {
		return false
	}
	if req.Email != "" {
		return req.Phone == "" && len(req.Email) <= 254 && fieldcheck.Email.MatchString(req.Email)
	}
	if req.Channel != accessdelivery.SMS || len(req.Phone) > 40 {
		return false
	}
	req.Phone = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || strings.ContainsRune("()-./", r) {
			return -1
		}
		return r
	}, req.Phone)
	if strings.HasPrefix(req.Phone, "00") {
		req.Phone = "+" + req.Phone[2:]
	} else if nationalResetPhone.MatchString(req.Phone) {
		req.Phone = "+49" + req.Phone[1:]
	}
	return internationalResetPhone.MatchString(req.Phone)
}

func (s *Server) forgotPassword(w http.ResponseWriter, r *http.Request) {
	var req forgotPasswordRequest
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := decode(r, &req); err != nil || !req.normalize() {
		fail(w, http.StatusBadRequest, "a valid contact and delivery channel are required")
		return
	}

	limits := s.passwordResets
	if _, retry, ok := limits.perAddress.Take(s.clientIP(r).String()); !ok {
		failRateLimited(w, retry, "too many password reset requests, try again later")
		return
	}
	if _, retry, ok := limits.perContact.Take("contact:" + auth.HashToken(req.Email+"|"+req.Phone)); !ok {
		failRateLimited(w, retry, "too many password reset requests, try again later")
		return
	}

	select {
	case limits.slots <- struct{}{}:
		ctx := context.WithoutCancel(r.Context())
		requestID := middleware.GetReqID(ctx)
		limits.jobs.Go(func() {
			defer func() { <-limits.slots }()
			s.sendPasswordReset(ctx, requestID, req)
		})
	default:
		failRateLimited(w, time.Second, "too many password reset requests, try again later")
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{
		"message": "Wenn der Zugang erreichbar ist, erhältst du einen Link zum Zurücksetzen deines Passworts.",
	})
}

func (s *Server) sendPasswordReset(ctx context.Context, requestID string, req forgotPasswordRequest) {
	lookupCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var userID, tenantID string
	err := s.db.QueryRow(lookupCtx, `SELECT user_id::text, tenant_id::text FROM lookup_password_reset($1, $2)`,
		req.Email, req.Phone).Scan(&userID, &tenantID)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			slog.Warn("password reset delivery", "channel", req.Channel, "result", "failed")
		}
		return
	}

	// Limit the account shared by both identifiers without revealing the link
	// between them in the HTTP response.
	if _, _, ok := s.passwordResets.perContact.Take("user:" + userID); !ok {
		return
	}
	actor := db.Actor{TenantID: tenantID, Channel: "public", RequestID: requestID}
	var link passwordlink.Link
	var recipient string
	err = s.withTenantTx(lookupCtx, actor, func(tx pgx.Tx) error {
		if _, err := tx.Exec(lookupCtx, `SELECT 1 FROM users WHERE id=$1 FOR UPDATE`, userID); err != nil {
			return err
		}
		err := tx.QueryRow(lookupCtx, `
			SELECT CASE WHEN $4 = 'email' THEN u.email ELSE password_reset_phone(e.phone) END
			FROM users u LEFT JOIN employees e ON e.id = u.employee_id
			WHERE u.id=$1 AND u.active AND u.password_hash IS NOT NULL
			  AND (e.exit_date IS NULL OR e.exit_date >= (now() AT TIME ZONE 'Europe/Berlin')::date)
			  AND ($2 = '' OR lower(u.email) = $2)
			  AND ($3 = '' OR password_reset_phone(e.phone) = $3)
			  AND ($4 = 'email' OR password_reset_phone(e.phone) IS NOT NULL)`,
			userID, req.Email, req.Phone, req.Channel).Scan(&recipient)
		if err != nil {
			return err
		}
		link, err = passwordlink.Issue(lookupCtx, tx, tenantID, userID, "reset", nil)
		return err
	})
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			slog.Warn("password reset delivery", "channel", req.Channel, "result", "failed")
		}
		return
	}

	sendCtx, stopSend := context.WithTimeout(ctx, 5*time.Second)
	err = s.delivery.Send(sendCtx, req.Channel, accessdelivery.Message{
		To: recipient, Link: passwordlink.URL(s.cfg.PublicBaseURL, link.Token),
	})
	stopSend()
	result := "sent"
	if err != nil {
		result = "failed"
	}
	s.auditPasswordResetDelivery(ctx, actor, userID, req.Channel, result)
}

func (s *Server) auditPasswordResetDelivery(ctx context.Context, actor db.Actor, userID string, channel accessdelivery.Channel, result string) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	err := s.withTenantTx(ctx, actor, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO audit_log (tenant_id, action, entity, entity_id, after)
			VALUES ($1, 'deliver_link', 'user', $2, jsonb_build_object('channel', $3::text, 'result', $4::text))`,
			actor.TenantID, userID, channel, result)
		return err
	})
	if err != nil {
		slog.Warn("could not write delivery audit", "channel", channel, "result", result)
	}
}
