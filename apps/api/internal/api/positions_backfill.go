package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/addressbook"
	"matthias/api/internal/config"
	"matthias/api/internal/retention"
	"matthias/api/internal/travel"
)

const jobPositions = "Positionsabgleich"

// ErrNoRegister stops the backfill: without the register every position would
// stay unknown and every open trip would drop to 0 km.
var ErrNoRegister = errors.New("the address register is empty; load it with /app/addresses first")

// errDryRun rolls the transaction of a dry run back.
var errDryRun = errors.New("dry run")

type TripTotals struct {
	Trips, Incomplete, Estimated, Cents int
	Km                                  float64
}

// PositionBackfill holds counts only, so its output names no person or address.
type PositionBackfill struct {
	Tenant string
	// Clients, Employees and Office count the rows looked up by outcome.
	Clients, Employees, Office map[addressbook.Status]int
	// Days have an open derived trip and are calculated again; Before and After
	// are the open derived trips of these days.
	Days          int
	Before, After TripTotals
	// SkippedDays involve an anonymized person, whose position is gone for good.
	SkippedDays int
	// FailedDays could not be derived and keep their trips; the log has the reason.
	FailedDays int
	// DaysWithoutTrips have a completed visit but no trip at all. They are only
	// reported: with everyone at the same default point no trip was recorded.
	DaysWithoutTrips int
}

// BackfillPositions looks up every address with the status open and then
// derives the open trips again, tenant by tenant in one transaction each. Trips
// on a travel statement, corrected and discarded ones stay. Without apply it
// does the same work and rolls it back.
func BackfillPositions(ctx context.Context, pool *pgxpool.Pool, cfg config.Config, apply bool) ([]PositionBackfill, error) {
	if err := requireRegister(ctx, pool); err != nil {
		return nil, err
	}
	ids, err := retention.TenantIDs(ctx, pool)
	if err != nil {
		return nil, err
	}
	reports := make([]PositionBackfill, 0, len(ids))
	for _, id := range ids {
		rep, err := backfillPositionsOf(ctx, pool, cfg, id, apply)
		if err != nil {
			return reports, fmt.Errorf("tenant %s: %w", id, err)
		}
		reports = append(reports, rep)
	}
	return reports, nil
}

func requireRegister(ctx context.Context, q addressbook.Querier) error {
	loaded, err := addressbook.Loaded(ctx, q)
	if err != nil {
		return err
	}
	if !loaded {
		return ErrNoRegister
	}
	return nil
}

func backfillPositionsOf(ctx context.Context, pool *pgxpool.Pool, cfg config.Config, tenantID string, apply bool) (rep PositionBackfill, err error) {
	err = retention.InTenant(ctx, pool, tenantID, jobPositions, func(tx pgx.Tx) (err error) {
		if rep, err = backfillTenantPositions(ctx, tx, tripCalculator(cfg), tenantID); err != nil {
			return err
		}
		// Trips past the retention period got their labels and coordinates back.
		if err = retention.PurgeLocations(ctx, tx, tenantID, time.Now(), cfg.RetentionLocationDays); err == nil && !apply {
			err = errDryRun
		}
		return err
	})
	if errors.Is(err, errDryRun) {
		err = nil
	}
	return rep, err
}

func backfillTenantPositions(ctx context.Context, tx pgx.Tx, calc travel.Calculator, tenantID string) (rep PositionBackfill, err error) {
	if err = tx.QueryRow(ctx, `SELECT slug FROM tenants WHERE id=$1`, tenantID).Scan(&rep.Tenant); err != nil {
		return rep, err
	}
	if rep.Office, err = lookUpOpen(ctx, tx, addressbook.Office, tenantID,
		`SELECT id::text FROM tenants WHERE id=$1 AND geo_status='open'`); err != nil {
		return rep, err
	}
	if rep.Employees, err = lookUpOpen(ctx, tx, addressbook.Employee, tenantID,
		`SELECT id::text FROM employees WHERE tenant_id=$1 AND geo_status='open' AND anonymized_at IS NULL ORDER BY id`); err != nil {
		return rep, err
	}
	if rep.Clients, err = lookUpOpen(ctx, tx, addressbook.Client, tenantID,
		`SELECT id::text FROM clients WHERE tenant_id=$1 AND geo_status='open' AND anonymized_at IS NULL ORDER BY id`); err != nil {
		return rep, err
	}
	return rep, recalculateOpenTrips(ctx, tx, calc, tenantID, &rep)
}

func lookUpOpen(ctx context.Context, tx pgx.Tx, rec addressbook.Record, tenantID, open string) (map[addressbook.Status]int, error) {
	rows, err := tx.Query(ctx, open, tenantID)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	counts := map[addressbook.Status]int{}
	for _, id := range ids {
		row, err := rec.Load(ctx, tx, tenantID, id)
		if err != nil {
			return nil, err
		}
		found, err := addressbook.Find(ctx, tx, row.Address)
		if err != nil {
			return nil, err
		}
		if err := rec.Save(ctx, tx, tenantID, id, found); err != nil {
			return nil, err
		}
		counts[found.Status]++
	}
	return counts, nil
}

// openDerived selects the trips the chain may still replace.
const openDerived = `leg IS NOT NULL AND visit_id IS NOT NULL AND ` + tripNotFrozen

type workDay struct {
	EmployeeID string
	Day        time.Time
}

func recalculateOpenTrips(ctx context.Context, tx pgx.Tx, calc travel.Calculator, tenantID string, rep *PositionBackfill) error {
	anonymized := `(EXISTS (SELECT 1 FROM employees e WHERE e.id=t.employee_id AND e.anonymized_at IS NOT NULL)
		OR EXISTS (SELECT 1 FROM visits v JOIN clients c ON c.id=v.client_id
			WHERE v.tenant_id=t.tenant_id AND v.employee_id=t.employee_id AND ` + actualVisitDay() + `=t.trip_date AND c.anonymized_at IS NOT NULL))`
	rows, err := tx.Query(ctx, `
		SELECT t.employee_id::text, t.trip_date, `+anonymized+`
		FROM (SELECT DISTINCT tenant_id, employee_id, trip_date FROM trips t WHERE tenant_id=$1 AND `+openDerived+`) t
		ORDER BY 2, 1`, tenantID)
	if err != nil {
		return err
	}
	var (
		days    []workDay
		day     workDay
		skipped bool
	)
	if _, err = pgx.ForEachRow(rows, []any{&day.EmployeeID, &day.Day, &skipped}, func() error {
		if skipped {
			rep.SkippedDays++
		} else {
			days = append(days, day)
		}
		return nil
	}); err != nil {
		return err
	}
	rep.Days = len(days)

	if err := tripTotals(ctx, tx, tenantID, days, &rep.Before); err != nil {
		return err
	}
	for _, d := range days {
		if err := pgx.BeginFunc(ctx, tx, func(sp pgx.Tx) error {
			return deriveDay(ctx, sp, calc, tenantID, d.EmployeeID, d.Day)
		}); err != nil {
			slog.Error("could not derive trips", "employee", d.EmployeeID, "day", d.Day.Format(time.DateOnly), "error", err)
			rep.FailedDays++
		}
	}
	if err := tripTotals(ctx, tx, tenantID, days, &rep.After); err != nil {
		return err
	}
	return tx.QueryRow(ctx, `
		SELECT count(*) FROM (
			SELECT DISTINCT v.employee_id, `+actualVisitDay()+` AS day FROM visits v
			WHERE v.tenant_id=$1 AND v.employee_id IS NOT NULL AND v.status='completed' AND v.actual_start IS NOT NULL) d
		WHERE NOT EXISTS (SELECT 1 FROM trips t WHERE t.tenant_id=$1 AND t.employee_id=d.employee_id AND t.trip_date=d.day)`,
		tenantID).Scan(&rep.DaysWithoutTrips)
}

func tripTotals(ctx context.Context, tx pgx.Tx, tenantID string, days []workDay, sum *TripTotals) error {
	employees, dates := make([]string, len(days)), make([]time.Time, len(days))
	for i, d := range days {
		employees[i], dates[i] = d.EmployeeID, d.Day
	}
	return tx.QueryRow(ctx, `
		SELECT count(*), count(*) FILTER (WHERE t.status='incomplete'),
		       count(*) FILTER (WHERE t.status='complete' AND t.distance_source='`+travel.SourceEstimate+`'),
		       COALESCE(SUM(t.amount_cents),0), COALESCE(SUM(t.distance_km),0)::float8
		FROM trips t JOIN unnest($2::uuid[], $3::date[]) AS d(employee_id, day)
			ON d.employee_id=t.employee_id AND d.day=t.trip_date
		WHERE t.tenant_id=$1 AND `+openDerived, tenantID, employees, dates).
		Scan(&sum.Trips, &sum.Incomplete, &sum.Estimated, &sum.Cents, &sum.Km)
}
