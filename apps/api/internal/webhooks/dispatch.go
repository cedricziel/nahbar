package webhooks

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/db"
)

// Delivery sources of the change log.
const (
	SourceEntityChange = "entity_change"
	SourceAuditLog     = "audit_log"
)

// sourceMap lists, row by row, which change-log rows raise which event type:
// entity plus op (entity_changes) or entity plus action (audit_log).
type sourceMap struct{ entity, op, action, eventType []string }

var changeSources, processSources = buildSourceMaps()

func buildSourceMaps() (changes, procs sourceMap) {
	for _, e := range entities {
		for _, o := range changeOps {
			changes.entity, changes.op = append(changes.entity, e.name), append(changes.op, o.op)
			changes.eventType = append(changes.eventType, e.name+"."+o.suffix)
		}
	}
	for _, p := range processes {
		procs.entity, procs.action = append(procs.entity, p.entity), append(procs.action, p.action)
		procs.eventType = append(procs.eventType, p.Type)
	}
	return changes, procs
}

// Dispatcher turns committed changes into deliveries. The change log is the
// outbox: a change reaches it in the transaction of the change itself, so a
// rolled-back change leaves nothing behind and the dispatcher needs no hook in
// the request path.
type Dispatcher struct {
	pool    *pgxpool.Pool
	timeout time.Duration
}

// DefaultDispatchTimeout bounds one dispatch round.
const DefaultDispatchTimeout = 30 * time.Second

// NewDispatcher returns a dispatcher that reads and queues through pool. A
// round that takes longer than timeout is rolled back; a timeout of zero or
// less selects DefaultDispatchTimeout.
func NewDispatcher(pool *pgxpool.Pool, timeout time.Duration) *Dispatcher {
	if timeout <= 0 {
		timeout = DefaultDispatchTimeout
	}
	return &Dispatcher{pool: pool, timeout: timeout}
}

// Run dispatches every interval until ctx ends.
func (d *Dispatcher) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if _, err := d.RunOnce(ctx); err != nil {
			slog.Error("webhook dispatch failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// RunOnce queues the deliveries of every change that was committed since the
// last run and returns how many it queued.
//
// seq does not follow commit order: a long transaction can make a smaller
// number visible later. The window therefore runs over transaction ids, from
// the cursor to the oldest transaction still open (the snapshot's xmin). Every
// transaction below that has ended, so each row is read once, and a late
// transaction is picked up as soon as it ends. Cursor and deliveries move in
// one transaction, so a crash repeats the window, and the unique key on the
// source row drops what was queued already.
//
// A run that finds the cursor locked returns 0: another replica is dispatching
// the same window, and waiting would pin a connection. A stuck run must not
// hold the cursor row and its transaction id either, because that stalls
// pg_snapshot_xmin for every tenant. The round therefore runs under a deadline,
// and the lock and statement timeouts end a query the deadline cannot reach.
func (d *Dispatcher) RunOnce(ctx context.Context) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, d.timeout)
	defer cancel()
	queued := 0
	err := pgx.BeginFunc(ctx, d.pool, func(tx pgx.Tx) error {
		limit := fmt.Sprintf("%dms", d.timeout.Milliseconds())
		if _, err := tx.Exec(ctx, `SELECT set_config('lock_timeout', $1, true), set_config('statement_timeout', $1, true)`, limit); err != nil {
			return err
		}
		var from, to string
		err := tx.QueryRow(ctx, `SELECT next_tx::text FROM webhook_dispatch_cursor FOR UPDATE SKIP LOCKED`).Scan(&from)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT pg_snapshot_xmin(pg_current_snapshot())::text`).Scan(&to); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT webhook_tenants_with_changes($1::text::xid8, $2::text::xid8)::text`, from, to)
		if err != nil {
			return err
		}
		tenants, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		for _, id := range tenants {
			n, err := d.queueTenant(ctx, tx, id, from, to)
			if err != nil {
				return fmt.Errorf("tenant %s: %w", id, err)
			}
			queued += n
		}
		_, err = tx.Exec(ctx, `UPDATE webhook_dispatch_cursor SET next_tx=$1::text::xid8 WHERE next_tx < $1::text::xid8`, to)
		return err
	})
	if err != nil {
		return 0, errors.Join(errors.New("webhook dispatch"), err)
	}
	return queued, nil
}

// queueTenant queues a delivery for each change in the window that matches the
// type of an active subscription of the tenant and happened while it was
// active.
func (d *Dispatcher) queueTenant(ctx context.Context, tx pgx.Tx, tenantID, from, to string) (int, error) {
	if err := db.WithActor(ctx, tx, db.Actor{TenantID: tenantID, Channel: "system", Job: "Webhook-Verteiler"}); err != nil {
		return 0, err
	}
	tag, err := tx.Exec(ctx, `
		WITH events AS (
			SELECT $4::text AS source, c.seq, m.event_type, c.created_at
			FROM entity_changes c
			JOIN unnest($6::text[], $7::text[], $8::text[]) AS m(entity, op, event_type)
			  ON m.entity = c.entity AND m.op = c.op
			WHERE c.tenant_id=$1 AND c.tx_id >= $2::text::xid8 AND c.tx_id < $3::text::xid8
			UNION ALL
			SELECT $5::text, a.seq, m.event_type, a.created_at
			FROM audit_log a
			JOIN unnest($9::text[], $10::text[], $11::text[]) AS m(entity, action, event_type)
			  ON m.entity = a.entity AND m.action = a.action
			WHERE a.tenant_id=$1 AND a.tx_id >= $2::text::xid8 AND a.tx_id < $3::text::xid8)
		INSERT INTO webhook_deliveries (tenant_id, subscription_id, source, source_seq, event_type)
		SELECT $1, s.id, e.source, e.seq, e.event_type
		FROM events e
		JOIN webhook_subscriptions s ON s.tenant_id=$1 AND s.active
		 AND e.event_type = ANY(s.event_types) AND e.created_at >= s.active_since
		ORDER BY e.seq
		ON CONFLICT DO NOTHING`,
		tenantID, from, to, SourceEntityChange, SourceAuditLog,
		changeSources.entity, changeSources.op, changeSources.eventType,
		processSources.entity, processSources.action, processSources.eventType)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}
