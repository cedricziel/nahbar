package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// Actor says who changes data in a transaction. The change history and the
// business events read it from the transaction's settings.
type Actor struct {
	TenantID  string // empty for work that belongs to no tenant, such as a migration
	Channel   string // app, api, mcp, assistant, system or public; required
	UserID    string
	APIKeyID  string
	RequestID string
	Job       string // names a background job; the history shows it when no user acts
}

// Execer is the part of a transaction WithActor needs.
type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// WithActor sets the actor for the rest of the transaction tx. The application
// role cannot change tracked rows without a channel, so every job calls it
// right after it begins.
func WithActor(ctx context.Context, tx Execer, a Actor) error {
	if a.Channel == "" {
		return errors.New("actor needs a channel")
	}
	_, err := tx.Exec(ctx, `
		SELECT set_config('app.tenant_id', $1, true), set_config('app.channel', $2, true),
		       set_config('app.user_id', $3, true), set_config('app.api_key_id', $4, true),
		       set_config('app.request_id', $5, true), set_config('app.job', $6, true)`,
		a.TenantID, a.Channel, a.UserID, a.APIKeyID, a.RequestID, a.Job)
	return err
}
