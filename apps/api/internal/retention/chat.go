package retention

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// chatBatch is how many conversations one transaction deletes, so a room is
// only locked for the time such a batch takes.
var chatBatch = 500

// PurgeChat deletes, for each tenant that set a period, the chat conversations
// whose newest message is older than it at now: a message of a room with its
// replies and reactions. A tenant without a period keeps everything, and the
// notes about the members of a room stay. Every batch commits on its own, so a
// run that is cut off keeps what it deleted. It returns the messages deleted.
func PurgeChat(ctx context.Context, pool *pgxpool.Pool, now time.Time) (int, error) {
	ids, err := TenantIDs(ctx, pool)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, id := range ids {
		n, err := purgeTenantChat(ctx, pool, id, now)
		total += n
		if err != nil {
			return total, fmt.Errorf("tenant %s: %w", id, err)
		}
	}
	return total, nil
}

func purgeTenantChat(ctx context.Context, pool *pgxpool.Pool, tenantID string, now time.Time) (total int, err error) {
	// The database counts the months back, so that 31 March less one month is
	// the last day of February and not 3 March.
	var cutoff *time.Time
	var rooms []string
	err = InTenant(ctx, pool, tenantID, jobRetention, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT $2::timestamptz - make_interval(months => chat_retention_months)
			FROM tenants WHERE id=$1`, tenantID, now).Scan(&cutoff); err != nil || cutoff == nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id::text FROM chat_rooms WHERE tenant_id=$1 ORDER BY id`, tenantID)
		if err != nil {
			return err
		}
		rooms, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	})
	if err != nil || cutoff == nil {
		return 0, err
	}
	for _, room := range rooms {
		// The numbers of the room's messages let each batch start where the
		// one before ended.
		for after, more := int64(0), true; more; {
			var n int
			err := InTenant(ctx, pool, tenantID, jobRetention, func(tx pgx.Tx) (err error) {
				n, after, more, err = purgeChatBatch(ctx, tx, tenantID, room, *cutoff, after)
				return err
			})
			if err != nil {
				return total, err
			}
			total += n
		}
	}
	return total, nil
}

// answeredSince is true for a message m with a reply written since $3.
const answeredSince = `EXISTS (SELECT 1 FROM chat_messages a WHERE a.parent_id = m.id AND a.created_at >= $3)`

// purgeChatBatch deletes up to chatBatch expired conversations of the room that
// come after the message numbered after. It returns the messages deleted, where
// to go on and whether there may be more.
func purgeChatBatch(ctx context.Context, tx pgx.Tx, tenantID, room string, cutoff time.Time, after int64) (n int, last int64, more bool, err error) {
	rows, err := tx.Query(ctx, `SELECT m.id::text, m.seq FROM chat_messages m
		WHERE m.tenant_id=$1 AND m.room_id=$2 AND m.parent_id IS NULL AND m.event IS NULL
		  AND m.created_at < $3 AND m.seq > $4 AND NOT `+answeredSince+`
		ORDER BY m.seq LIMIT $5`, tenantID, room, cutoff, after, chatBatch)
	if err != nil {
		return 0, after, false, err
	}
	var ids []string
	var id string
	last = after
	if _, err := pgx.ForEachRow(rows, []any{&id, &last}, func() error {
		ids = append(ids, id)
		return nil
	}); err != nil || len(ids) == 0 {
		return 0, last, false, err
	}
	// A reply being sent waits for the room, or it would go with a
	// conversation that just came alive. The delete looks again after that.
	if _, err := tx.Exec(ctx, `SELECT 1 FROM chat_rooms WHERE tenant_id=$1 AND id=$2 FOR NO KEY UPDATE`,
		tenantID, room); err != nil {
		return 0, last, false, err
	}
	// Only the first messages are named: their replies and reactions follow by
	// the foreign keys.
	err = tx.QueryRow(ctx, `
		WITH expired AS (
			SELECT m.id FROM chat_messages m
			WHERE m.tenant_id=$1 AND m.id = ANY($2::uuid[]) AND NOT `+answeredSince+`
		), replies AS (
			SELECT count(*) AS n FROM chat_messages r WHERE r.parent_id IN (SELECT id FROM expired)
		), gone AS (
			DELETE FROM chat_messages d USING expired x WHERE d.id = x.id RETURNING 1
		)
		SELECT (SELECT count(*) FROM gone) + (SELECT n FROM replies)`,
		tenantID, ids, cutoff).Scan(&n)
	return n, last, len(ids) == chatBatch, err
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
