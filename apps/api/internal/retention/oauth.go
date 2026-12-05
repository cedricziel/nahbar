package retention

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// OAuthGrantDays is the longest an OAuth grant lives, however often its
	// refresh token is rotated. After that the user connects the app again.
	OAuthGrantDays = 90

	// oauthUnusedHours is how long a grant that was never redeemed, or a
	// client that no authorization ever used, is kept.
	oauthUnusedHours = 24
)

// OAuthResult counts the rows PurgeOAuth deleted.
type OAuthResult struct {
	Tenants, Codes, Tokens, Grants, Clients int
}

// PurgeOAuth deletes OAuth credentials that can no longer be used:
//   - authorization codes past their expiry,
//   - access tokens past their expiry and refresh tokens past theirs. A
//     rotated refresh token stays until it expires, because presenting it
//     again is how reuse is detected,
//   - grants nobody redeemed within a day (they take their codes along) and
//     grants older than OAuthGrantDays,
//   - registered clients that no authorization used within a day.
//
// Revoked grants stay: the audit trail names them. Like the other jobs it
// runs per tenant under row-level security; clients are global.
func PurgeOAuth(ctx context.Context, pool *pgxpool.Pool, now time.Time) (OAuthResult, error) {
	var res OAuthResult
	ids, err := tenantIDs(ctx, pool)
	if err != nil {
		return res, err
	}
	unused := now.Add(-oauthUnusedHours * time.Hour)
	lifetime := now.Add(-OAuthGrantDays * 24 * time.Hour)
	for _, id := range ids {
		err := inTenant(ctx, pool, id, jobOAuth, func(tx pgx.Tx) (err error) {
			steps := []struct {
				n   *int
				sql string
				arg time.Time
			}{
				{&res.Codes, `DELETE FROM oauth_codes WHERE tenant_id=$1 AND expires_at < $2`, now},
				{&res.Tokens, `DELETE FROM oauth_tokens WHERE tenant_id=$1 AND expires_at < $2`, now},
				{&res.Grants, `DELETE FROM oauth_grants WHERE tenant_id=$1 AND activated_at IS NULL AND created_at < $2`, unused},
				{&res.Grants, `DELETE FROM oauth_grants WHERE tenant_id=$1 AND created_at < $2`, lifetime},
			}
			for _, step := range steps {
				n, err := exec(ctx, tx, step.sql, id, step.arg)
				if err != nil {
					return err
				}
				*step.n += n
			}
			return nil
		})
		if err != nil {
			return res, fmt.Errorf("tenant %s: %w", id, err)
		}
		res.Tenants++
	}
	tag, err := pool.Exec(ctx, `DELETE FROM oauth_clients WHERE last_used_at IS NULL AND created_at < $1`, unused)
	if err != nil {
		return res, err
	}
	res.Clients = int(tag.RowsAffected())
	return res, nil
}

// PurgeOAuthAndLog runs one OAuth clean-up.
func PurgeOAuthAndLog(ctx context.Context, pool *pgxpool.Pool) error {
	res, err := PurgeOAuth(ctx, pool, time.Now())
	if err != nil {
		slog.Error("oauth retention failed", "error", err)
		return err
	}
	slog.Info("oauth retention finished", "tenants", res.Tenants, "codes", res.Codes, "tokens", res.Tokens, "grants", res.Grants, "clients", res.Clients)
	return nil
}
