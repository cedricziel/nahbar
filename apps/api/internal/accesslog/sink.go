package accesslog

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var columns = []string{"at", "tenant_id", "user_id", "api_key_id", "role", "channel", "method", "route",
	"entity", "entity_ids", "tool", "status", "duration_ms", "request_id", "client_ip"}

const (
	// checkViolation is what Postgres answers when a row fits no partition (the
	// error then names no constraint) and when it breaks a check of the table
	// (the error names it).
	checkViolation = "23514"
	// foreignKeyViolation is what it answers for a row of a tenant that is gone.
	foreignKeyViolation = "23503"
)

var insertRow = `INSERT INTO access_log (` + strings.Join(columns, ", ") + `) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`

// PoolSink writes batches with COPY. A batch that fits no partition, because
// the retention run did not create the month yet, makes the sink create the
// current and the next month and write again. A batch with an entry of a tenant
// that was deleted meanwhile, or one that breaks a check of the table, is
// written row by row, so one such entry cannot take the others down. The
// entries of the deleted tenant are dropped with it; a broken one is reported.
func PoolSink(pool *pgxpool.Pool) Sink {
	return func(ctx context.Context, entries []Entry) error {
		rows := make([][]any, len(entries))
		for i, e := range entries {
			rows[i] = row(e)
		}
		copyRows := func() error {
			_, err := pool.CopyFrom(ctx, pgx.Identifier{"access_log"}, columns, pgx.CopyFromRows(rows))
			return err
		}
		err := copyRows()
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == checkViolation && pgErr.ConstraintName == "" {
			if _, ensureErr := pool.Exec(ctx, `SELECT ensure_access_log_partitions()`); ensureErr != nil {
				return errors.Join(err, ensureErr)
			}
			err = copyRows()
		}
		if errors.As(err, &pgErr) && (pgErr.Code == foreignKeyViolation || pgErr.Code == checkViolation) {
			return insertEach(ctx, pool, rows)
		}
		return err
	}
}

// insertEach writes rows one by one, skips those of a deleted tenant and returns
// the errors of the others.
func insertEach(ctx context.Context, pool *pgxpool.Pool, rows [][]any) error {
	var failed error
	for _, r := range rows {
		_, err := pool.Exec(ctx, insertRow, r...)
		var pgErr *pgconn.PgError
		if err != nil && !(errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation) {
			failed = errors.Join(failed, err)
		}
	}
	return failed
}

func row(e Entry) []any {
	at := e.At
	if at.IsZero() {
		at = time.Now()
	}
	ids := e.EntityIDs
	if ids == nil {
		ids = []string{}
	}
	return []any{at, orNull(e.TenantID), orNull(e.UserID), orNull(e.APIKeyID), orNull(e.Role), e.Channel,
		e.Method, e.Route, e.Entity, ids, orNull(e.Tool), e.Status, e.DurationMS, orNull(e.RequestID), orNull(e.ClientIP)}
}

func orNull(s string) any {
	if s == "" {
		return nil
	}
	return s
}
