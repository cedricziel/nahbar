// Package retention removes personal data once its retention period is
// over: raw location data after RETENTION_LOCATION_DAYS (this file), and the
// care records and identity of archived clients and employees after the
// tenant's periods (erasure.go).
//
// For location data, distances, amounts, visit times, statements and
// invoices are billing records and stay untouched; only coordinates and their accuracy are nulled.
// The from/to labels of trips name clients and employees' home addresses; they
// are generalised to "Wohnung", "Büro" and "Kunde" unless the trip belongs to a
// statement that is submitted or approved and still needs them as evidence.
//
// The job also deletes webhook deliveries from the log once they are
// WebhookDeliveryDays old; they hold no payload, but they name the events a
// tenant's systems received.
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

	"matthias/api/internal/erasure"
)

// WebhookDeliveryDays is how long the webhook delivery log is kept.
const WebhookDeliveryDays = 30

// Result counts the rows that lost their coordinates (Visits, Trips) and the
// trips whose labels were generalised (Labels).
type Result struct {
	Tenants int
	Visits  int
	Trips   int
	Labels  int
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
		tenant, err := purgeTenant(ctx, pool, id, cutoff)
		if err != nil {
			return res, fmt.Errorf("tenant %s: %w", id, err)
		}
		res.Tenants++
		res.Visits += tenant.Visits
		res.Trips += tenant.Trips
		res.Labels += tenant.Labels
	}
	return res, nil
}

// PurgeDeliveries deletes webhook deliveries last touched more than the given
// number of days before now and returns how many it deleted. Zero or negative
// days delete nothing.
func PurgeDeliveries(ctx context.Context, pool *pgxpool.Pool, now time.Time, days int) (int, error) {
	if days <= 0 {
		return 0, nil
	}
	cutoff := now.AddDate(0, 0, -days)
	ids, err := tenantIDs(ctx, pool)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, id := range ids {
		n, err := purgeTenantDeliveries(ctx, pool, id, cutoff)
		if err != nil {
			return total, fmt.Errorf("tenant %s: %w", id, err)
		}
		total += n
	}
	return total, nil
}

func purgeTenantDeliveries(ctx context.Context, pool *pgxpool.Pool, tenantID string, cutoff time.Time) (int, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenantID); err != nil {
		return 0, err
	}
	n, err := exec(ctx, tx, `DELETE FROM webhook_deliveries WHERE tenant_id=$1 AND updated_at < $2`, tenantID, cutoff)
	if err != nil {
		return 0, err
	}
	return n, tx.Commit(ctx)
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

// inTenant runs fn in one transaction with the tenant context set, so
// row-level security applies as it does for requests.
func inTenant(ctx context.Context, pool *pgxpool.Pool, tenantID string, fn func(pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenantID); err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func purgeTenant(ctx context.Context, pool *pgxpool.Pool, tenantID string, cutoff time.Time) (res Result, err error) {
	err = inTenant(ctx, pool, tenantID, func(tx pgx.Tx) (err error) {
		res.Visits, err = exec(ctx, tx, `
			UPDATE visits SET start_lat=NULL, start_lng=NULL, start_accuracy=NULL,
			                  end_lat=NULL, end_lng=NULL, end_accuracy=NULL
			WHERE tenant_id=$1 AND COALESCE(actual_start, planned_start) < $2
			  AND (start_lat IS NOT NULL OR start_lng IS NOT NULL OR start_accuracy IS NOT NULL
			    OR end_lat IS NOT NULL OR end_lng IS NOT NULL OR end_accuracy IS NOT NULL)`,
			tenantID, cutoff)
		if err != nil {
			return err
		}
		res.Trips, err = exec(ctx, tx, `
			UPDATE trips SET from_lat=NULL, from_lng=NULL, to_lat=NULL, to_lng=NULL
			WHERE tenant_id=$1 AND trip_date < ($2::timestamptz)::date
			  AND (from_lat IS NOT NULL OR from_lng IS NOT NULL OR to_lat IS NOT NULL OR to_lng IS NOT NULL)`,
			tenantID, cutoff)
		if err != nil {
			return err
		}
		res.Labels, err = exec(ctx, tx, `
			UPDATE trips t SET from_label=`+erasure.GeneralLabel("t.from_label")+`, to_label=`+erasure.GeneralLabel("t.to_label")+`
			FROM employees e, tenants tn
			WHERE e.id=t.employee_id AND tn.id=t.tenant_id
			  AND t.tenant_id=$1 AND t.trip_date < ($2::timestamptz)::date
			  AND (t.from_label <> `+erasure.GeneralLabel("t.from_label")+` OR t.to_label <> `+erasure.GeneralLabel("t.to_label")+`)
			  AND NOT EXISTS (SELECT 1 FROM travel_statements s
			                  WHERE s.id=t.statement_id AND s.status IN ('submitted','approved'))`,
			tenantID, cutoff)
		if err != nil {
			return err
		}
		return nil
	})
	return res, err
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

// RunAndLog is the scheduled unit of work: the location purge, unless days
// switches it off, then the webhook delivery log purge and the erasure of archived records. Outcomes are logged.
func RunAndLog(pool *pgxpool.Pool, days int) func(context.Context) {
	return func(ctx context.Context) {
		_ = PurgeAndLog(ctx, pool, days)
		_ = PurgeDeliveriesAndLog(ctx, pool)
		_ = EraseAndLog(ctx, pool)
	}
}

// PurgeAndLog runs one location purge; days <= 0 skips it.
func PurgeAndLog(ctx context.Context, pool *pgxpool.Pool, days int) error {
	if days <= 0 {
		slog.Info("location retention disabled", "RETENTION_LOCATION_DAYS", days)
		return nil
	}
	res, err := Purge(ctx, pool, time.Now(), days)
	if err != nil {
		slog.Error("location retention failed", "error", err)
		return err
	}
	slog.Info("location retention finished", "days", days, "tenants", res.Tenants, "visits", res.Visits, "trips", res.Trips, "tripLabels", res.Labels)
	return nil
}

// PurgeDeliveriesAndLog deletes webhook deliveries older than
// WebhookDeliveryDays.
func PurgeDeliveriesAndLog(ctx context.Context, pool *pgxpool.Pool) error {
	n, err := PurgeDeliveries(ctx, pool, time.Now(), WebhookDeliveryDays)
	if err != nil {
		slog.Error("webhook delivery retention failed", "error", err)
		return err
	}
	slog.Info("webhook delivery retention finished", "days", WebhookDeliveryDays, "deliveries", n)
	return nil
}

// EraseAndLog runs one erasure of archived records.
func EraseAndLog(ctx context.Context, pool *pgxpool.Pool) error {
	res, err := Erase(ctx, pool, time.Now())
	if err != nil {
		slog.Error("record retention failed", "error", err)
		return err
	}
	slog.Info("record retention finished", "tenants", res.Tenants, "careRecords", res.CareRecords, "anonymized", res.Anonymized)
	return nil
}
