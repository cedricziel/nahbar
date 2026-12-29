package retention

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PurgeChat deletes, for each tenant that set a period, the chat conversations
// whose newest message is older than it at now: a message of a room with its
// replies and reactions. A tenant without a period keeps everything, and the
// notes about the members of a room stay. It returns the messages deleted.
func PurgeChat(ctx context.Context, pool *pgxpool.Pool, now time.Time) (int, error) {
	ids, err := TenantIDs(ctx, pool)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, id := range ids {
		err := InTenant(ctx, pool, id, jobRetention, func(tx pgx.Tx) error {
			var months *int
			if err := tx.QueryRow(ctx, `SELECT chat_retention_months FROM tenants WHERE id=$1`, id).Scan(&months); err != nil || months == nil {
				return err
			}
			cutoff := now.AddDate(0, -*months, 0)
			// The rooms that lose something wait first: a reply being sent would
			// otherwise go with a conversation that just came alive.
			if _, err := tx.Exec(ctx, `SELECT 1 FROM chat_rooms WHERE tenant_id=$1
				AND id IN (`+expiredChat("room_id")+`) ORDER BY id FOR NO KEY UPDATE`, id, cutoff); err != nil {
				return err
			}
			n, err := exec(ctx, tx, `
				WITH expired AS (`+expiredChat("id")+`)
				DELETE FROM chat_messages m WHERE m.tenant_id=$1
					AND (m.id IN (SELECT id FROM expired) OR m.parent_id IN (SELECT id FROM expired))`,
				id, cutoff)
			total += n
			return err
		})
		if err != nil {
			return total, fmt.Errorf("tenant %s: %w", id, err)
		}
	}
	return total, nil
}

// expiredChat selects column of the messages of tenant $1 that start a
// conversation with nothing written since $2.
func expiredChat(column string) string {
	return `SELECT m.` + column + ` FROM chat_messages m
		WHERE m.tenant_id=$1 AND m.parent_id IS NULL AND m.event IS NULL AND m.created_at < $2
		  AND NOT EXISTS (SELECT 1 FROM chat_messages a WHERE a.parent_id = m.id AND a.created_at >= $2)`
}

// PurgeChatAndLog deletes the chat messages past the tenants' periods.
func PurgeChatAndLog(ctx context.Context, pool *pgxpool.Pool) error {
	n, err := PurgeChat(ctx, pool, time.Now())
	if err != nil {
		slog.Error("chat retention failed", "error", err)
		return err
	}
	slog.Info("chat retention finished", "messages", n)
	return nil
}
