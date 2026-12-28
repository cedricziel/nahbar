// Package retention removes personal data once its retention period is
// over: raw location data after RETENTION_LOCATION_DAYS and the change history
// after ten years (this file), and the care records and identity of archived
// clients and employees after the tenant's periods (erasure.go).
//
// For location data, distances, amounts, visit times, statements and
// invoices are billing records and stay untouched; only coordinates and their accuracy are nulled.
// The from/to labels of trips name clients and employees' home addresses; they
// are generalised to "Wohnung", "Büro" and "Kunde" unless the trip belongs to a
// statement that is submitted or approved and still needs them as evidence.
// The history entries of those trips are generalised in the same transaction.
//
// The job also deletes webhook deliveries from the log once they are
// WebhookDeliveryDays old; they hold no payload, but they name the events a
// tenant's systems received. OAuth codes, tokens, unused grants and clients are
// removed as oauth.go describes.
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

	"matthias/api/internal/db"
	"matthias/api/internal/erasure"
)

// WebhookDeliveryDays is how long the webhook delivery log is kept.
const WebhookDeliveryDays = 30

// NoticeReadDays and NoticeUnreadDays are how long a notice in the app is kept
// after it was read and after it was created if nobody read it.
const (
	NoticeReadDays   = 30
	NoticeUnreadDays = 90
)

// HistoryYears is how long the change history and the business events are kept,
// like invoices (§ 147 AO).
const HistoryYears = 10

// Result counts the rows that lost their coordinates (Visits, Trips), the
// trips whose labels were generalised (Labels) and the history rows deleted
// after HistoryYears (HistoryChanges, HistoryEvents).
type Result struct {
	Tenants        int
	Visits         int
	Trips          int
	Labels         int
	HistoryChanges int
	HistoryEvents  int
}

// Purge nulls the check-in/out geotags of visits and the coordinates of trips
// that are older than the given number of days at now. Visits age from their
// actual start (planned start if never started), trips from their trip date.
// Zero or negative days leave coordinates and labels alone. Change history and
// business events older than HistoryYears are deleted either way. It is
// idempotent: rows without coordinates are not selected again.
func Purge(ctx context.Context, pool *pgxpool.Pool, now time.Time, days int) (Result, error) {
	var res Result
	cutoff := now.AddDate(0, 0, -days)
	if days <= 0 {
		cutoff = time.Time{}
	}
	historyCutoff := now.AddDate(-HistoryYears, 0, 0)

	ids, err := TenantIDs(ctx, pool)
	if err != nil {
		return res, err
	}
	for _, id := range ids {
		tenant, err := purgeTenant(ctx, pool, id, cutoff, historyCutoff)
		if err != nil {
			return res, fmt.Errorf("tenant %s: %w", id, err)
		}
		res.Tenants++
		res.Visits += tenant.Visits
		res.Trips += tenant.Trips
		res.Labels += tenant.Labels
		res.HistoryChanges += tenant.HistoryChanges
		res.HistoryEvents += tenant.HistoryEvents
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
	ids, err := TenantIDs(ctx, pool)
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

func purgeTenantDeliveries(ctx context.Context, pool *pgxpool.Pool, tenantID string, cutoff time.Time) (n int, err error) {
	err = InTenant(ctx, pool, tenantID, jobRetention, func(tx pgx.Tx) (err error) {
		n, err = exec(ctx, tx, `DELETE FROM webhook_deliveries WHERE tenant_id=$1 AND updated_at < $2`, tenantID, cutoff)
		return err
	})
	return n, err
}

// PurgeNotices deletes the notices read more than NoticeReadDays before now and
// the unread ones created more than NoticeUnreadDays before now. It returns how
// many it deleted. The notice of a fixed-term question that is still open stays:
// the question is created for a login once, and a purged notice would bring it back.
func PurgeNotices(ctx context.Context, pool *pgxpool.Pool, now time.Time) (int, error) {
	ids, err := TenantIDs(ctx, pool)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, id := range ids {
		err := InTenant(ctx, pool, id, jobRetention, func(tx pgx.Tx) error {
			n, err := exec(ctx, tx, `
				DELETE FROM notices n WHERE n.tenant_id=$1 AND (n.read_at < $2 OR n.created_at < $3)
				AND NOT (n.kind='contract_decision_due' AND EXISTS (
					SELECT 1 FROM employees e WHERE e.tenant_id=n.tenant_id AND e.id=n.employee_id AND e.contract_end=n.contract_end
					AND e.active AND e.archived_at IS NULL AND (e.exit_date IS NULL OR e.exit_date > e.contract_end)
					AND NOT EXISTS (SELECT 1 FROM employee_contract_decisions d
					                WHERE d.tenant_id=e.tenant_id AND d.employee_id=e.id AND d.contract_end=e.contract_end)))`,
				id, now.AddDate(0, 0, -NoticeReadDays), now.AddDate(0, 0, -NoticeUnreadDays))
			total += n
			return err
		})
		if err != nil {
			return total, fmt.Errorf("tenant %s: %w", id, err)
		}
	}
	return total, nil
}

// TenantIDs lists every tenant, for jobs that run per tenant.
func TenantIDs(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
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

// Names the history shows as the actor of each job's changes.
const (
	jobRetention = "Aufbewahrung"
	jobOAuth     = "OAuth-Bereinigung"
	jobErasure   = "Löschung"
)

// InTenant runs fn in one transaction with the tenant context set, so
// row-level security applies as it does for requests. Changes the job makes to
// tracked rows appear in the change history on the system channel, with the job's name.
func InTenant(ctx context.Context, pool *pgxpool.Pool, tenantID, job string, fn func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := db.WithActor(ctx, tx, db.Actor{TenantID: tenantID, Channel: "system", Job: job}); err != nil {
			return err
		}
		return fn(tx)
	})
}

// purgeTenant runs the retention of one tenant in one transaction. A zero
// cutoff skips coordinates and labels.
func purgeTenant(ctx context.Context, pool *pgxpool.Pool, tenantID string, cutoff, historyCutoff time.Time) (res Result, err error) {
	err = InTenant(ctx, pool, tenantID, jobRetention, func(tx pgx.Tx) error {
		if !cutoff.IsZero() {
			if err := purgeLocations(ctx, tx, tenantID, cutoff, &res); err != nil {
				return err
			}
		}
		return tx.QueryRow(ctx, `SELECT changes, events FROM purge_expired_history($1, $2)`, tenantID, historyCutoff).
			Scan(&res.HistoryChanges, &res.HistoryEvents)
	})
	return res, err
}

// PurgeLocations removes the location data past its period in a transaction of
// the caller, for work that writes trips of old days again.
func PurgeLocations(ctx context.Context, tx pgx.Tx, tenantID string, now time.Time, days int) error {
	if days <= 0 {
		return nil
	}
	return purgeLocations(ctx, tx, tenantID, now.AddDate(0, 0, -days), &Result{})
}

func purgeLocations(ctx context.Context, tx pgx.Tx, tenantID string, cutoff time.Time, res *Result) (err error) {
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
	// The generalisation and the history of the same trips go in one transaction,
	// so no entry keeps an address the trip itself has given up.
	rows, err := tx.Query(ctx, `
		UPDATE trips t SET from_label=`+erasure.GeneralLabel("t.from_label")+`, to_label=`+erasure.GeneralLabel("t.to_label")+`
		FROM employees e, tenants tn
		WHERE e.id=t.employee_id AND tn.id=t.tenant_id
		  AND t.tenant_id=$1 AND t.trip_date < ($2::timestamptz)::date
		  AND (t.from_label <> `+erasure.GeneralLabel("t.from_label")+` OR t.to_label <> `+erasure.GeneralLabel("t.to_label")+`)
		  AND NOT EXISTS (SELECT 1 FROM travel_statements s
		                  WHERE s.id=t.statement_id AND s.status IN ('submitted','approved'))
		RETURNING t.id::text`,
		tenantID, cutoff)
	if err != nil {
		return err
	}
	var generalised []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		generalised = append(generalised, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	res.Labels = len(generalised)
	if len(generalised) == 0 {
		return nil
	}
	_, err = tx.Exec(ctx, `SELECT redact_trip_labels_in_history($1, $2::uuid[])`, tenantID, generalised)
	return err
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

// RunAndLog is the scheduled unit of work: the purge of location data and
// history, then the webhook delivery log, notice and OAuth purges and the
// erasure of archived records, and the partitions of the access log. Outcomes
// are logged.
func RunAndLog(pool *pgxpool.Pool, days int) func(context.Context) {
	return func(ctx context.Context) {
		_ = PurgeAndLog(ctx, pool, days)
		_ = PurgeDeliveriesAndLog(ctx, pool)
		_ = PurgeNoticesAndLog(ctx, pool)
		_ = PurgeOAuthAndLog(ctx, pool)
		_ = EraseAndLog(ctx, pool)
		_ = MaintainAccessLogAndLog(ctx, pool)
	}
}

// PurgeAndLog runs one purge. days <= 0 skips the location data but not the
// change history, which expires after HistoryYears in any case.
func PurgeAndLog(ctx context.Context, pool *pgxpool.Pool, days int) error {
	if days <= 0 {
		slog.Info("location retention disabled; the change history is still purged after ten years", "RETENTION_LOCATION_DAYS", days)
	}
	res, err := Purge(ctx, pool, time.Now(), days)
	if err != nil {
		slog.Error("retention failed", "error", err)
		return err
	}
	slog.Info("retention finished", "locationDays", days, "tenants", res.Tenants, "visits", res.Visits, "trips", res.Trips,
		"tripLabels", res.Labels, "historyChanges", res.HistoryChanges, "historyEvents", res.HistoryEvents)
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

// PurgeNoticesAndLog deletes the notices past their retention.
func PurgeNoticesAndLog(ctx context.Context, pool *pgxpool.Pool) error {
	n, err := PurgeNotices(ctx, pool, time.Now())
	if err != nil {
		slog.Error("notice retention failed", "error", err)
		return err
	}
	slog.Info("notice retention finished", "readDays", NoticeReadDays, "unreadDays", NoticeUnreadDays, "notices", n)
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
