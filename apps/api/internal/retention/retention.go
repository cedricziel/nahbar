// Package retention removes raw location data once its retention period is
// over. Distances, amounts, visit times, statements and invoices are billing
// records and stay untouched; only coordinates and their accuracy are nulled.
//
// The job runs as the application role, one transaction per tenant with the
// tenant context set, so row-level security applies exactly as it does for
// requests and no owner credentials are needed in the API process.
package retention

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Result counts the rows that lost their coordinates.
type Result struct {
	Tenants int
	Visits  int
	Trips   int
}

// Purge nulls the check-in/out geotags of visits and the coordinates of trips
// that are older than the given number of days at now. Visits age from their
// actual start (planned start if never started), trips from their trip date.
// Zero or negative days purge nothing. It is idempotent: rows without
// coordinates are not selected again.
func Purge(ctx context.Context, pool *pgxpool.Pool, now time.Time, days int) (Result, error) {
	var res Result
	if days <= 0 {
		return res, nil
	}
	cutoff := now.AddDate(0, 0, -days)

	ids, err := tenantIDs(ctx, pool)
	if err != nil {
		return res, err
	}
	for _, id := range ids {
		visits, trips, err := purgeTenant(ctx, pool, id, cutoff)
		if err != nil {
			return res, fmt.Errorf("tenant %s: %w", id, err)
		}
		res.Tenants++
		res.Visits += visits
		res.Trips += trips
	}
	return res, nil
}

func tenantIDs(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	rows, err := pool.Query(ctx, `SELECT id::text FROM tenants ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func purgeTenant(ctx context.Context, pool *pgxpool.Pool, tenantID string, cutoff time.Time) (visits, trips int, err error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenantID); err != nil {
		return 0, 0, err
	}
	visits, err = exec(ctx, tx, `
		UPDATE visits SET start_lat=NULL, start_lng=NULL, start_accuracy=NULL,
		                  end_lat=NULL, end_lng=NULL, end_accuracy=NULL
		WHERE tenant_id=$1 AND COALESCE(actual_start, planned_start) < $2
		  AND (start_lat IS NOT NULL OR start_lng IS NOT NULL OR start_accuracy IS NOT NULL
		    OR end_lat IS NOT NULL OR end_lng IS NOT NULL OR end_accuracy IS NOT NULL)`,
		tenantID, cutoff)
	if err != nil {
		return 0, 0, err
	}
	trips, err = exec(ctx, tx, `
		UPDATE trips SET from_lat=NULL, from_lng=NULL, to_lat=NULL, to_lng=NULL
		WHERE tenant_id=$1 AND trip_date < ($2::timestamptz)::date
		  AND (from_lat IS NOT NULL OR from_lng IS NOT NULL OR to_lat IS NOT NULL OR to_lng IS NOT NULL)`,
		tenantID, cutoff)
	if err != nil {
		return 0, 0, err
	}
	return visits, trips, tx.Commit(ctx)
}

func exec(ctx context.Context, tx pgx.Tx, sql string, args ...any) (int, error) {
	tag, err := tx.Exec(ctx, sql, args...)
	return int(tag.RowsAffected()), err
}

// Schedule calls run immediately and then every interval until ctx ends.
func Schedule(ctx context.Context, interval time.Duration, run func(context.Context)) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		run(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// RunAndLog is the scheduled unit of work: one purge whose outcome is logged.
func RunAndLog(pool *pgxpool.Pool, days int) func(context.Context) {
	return func(ctx context.Context) {
		res, err := Purge(ctx, pool, time.Now(), days)
		if err != nil {
			slog.Error("location retention failed", "error", err)
			return
		}
		slog.Info("location retention finished", "days", days, "tenants", res.Tenants, "visits", res.Visits, "trips", res.Trips)
	}
}
