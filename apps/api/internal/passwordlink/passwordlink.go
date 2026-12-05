// Package passwordlink issues the one-time links to set a password that the
// API's user management and the operator command hand out. Only the hash of a
// link is stored.
package passwordlink

import (
	"context"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"matthias/api/internal/auth"
)

// Querier is the part of a pool or transaction Issue needs.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Link is a new link's secret token and when it expires.
type Link struct {
	Token     string
	ExpiresAt time.Time
}

// Issue expires the login's open links and stores a new one. createdBy is the
// issuing login, or nil for the operator.
func Issue(ctx context.Context, q Querier, tenantID, userID, purpose string, createdBy *string) (Link, error) {
	token, err := auth.NewLinkToken()
	if err != nil {
		return Link{}, err
	}
	link := Link{Token: token}
	if err := ExpireOpen(ctx, q, userID); err != nil {
		return link, err
	}
	err = q.QueryRow(ctx, `
		INSERT INTO password_tokens (tenant_id, user_id, purpose, token_hash, expires_at, created_by)
		VALUES ($1, $2, $3, $4, now() + make_interval(secs => $5), $6) RETURNING expires_at`,
		tenantID, userID, purpose, auth.HashToken(token), auth.PasswordLinkTTL.Seconds(), createdBy).Scan(&link.ExpiresAt)
	return link, err
}

// ExpireOpen makes the login's unused links invalid.
func ExpireOpen(ctx context.Context, q Querier, userID string) error {
	_, err := q.Exec(ctx, `
		UPDATE password_tokens SET expires_at = now()
		WHERE user_id = $1 AND used_at IS NULL AND expires_at > now()`, userID)
	return err
}

// URL is the app page at baseURL where the token sets a password.
func URL(baseURL, token string) string {
	return strings.TrimRight(baseURL, "/") + "/passwort-festlegen?" + url.Values{"token": {token}}.Encode()
}
