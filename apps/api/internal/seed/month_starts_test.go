package seed

import (
	"context"
	"os"
	"testing"
	"time"

	"matthias/api/internal/db"
	"matthias/api/internal/zone"
)

// monthStartViolations counts the demo rows whose period does not run from the
// first to the last day of one month, and the household agreements that do not
// start on the first.
const monthStartViolations = `
	SELECT (SELECT count(*) FROM invoices i JOIN tenants t ON t.id=i.tenant_id
	        WHERE t.slug = ANY($1) AND (i.period_start <> date_trunc('month', i.period_start)::date
	              OR i.period_end <> (date_trunc('month', i.period_start) + interval '1 month - 1 day')::date)),
	       (SELECT count(*) FROM travel_statements s JOIN tenants t ON t.id=s.tenant_id
	        WHERE t.slug = ANY($1) AND (s.period_start <> date_trunc('month', s.period_start)::date
	              OR s.period_end <> (date_trunc('month', s.period_start) + interval '1 month - 1 day')::date)),
	       (SELECT count(*) FROM client_addon_prices p JOIN tenants t ON t.id=p.tenant_id
	        WHERE t.slug = ANY($1) AND p.note LIKE 'Gleicher Haushalt wie%' AND p.valid_from <> date_trunc('month', p.valid_from)::date)`

// Month starts are computed as local midnight in the service's zone. They must
// reach the DATE columns as that day: 1 November 00:00 in Europe/Berlin is
// 31 October 23:00 UTC, and the demo showed an agreement valid from
// 31 October and the November invoices as October.
func TestDemoPeriodsStartOnTheFirstOfTheMonth(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	t.Setenv("TZ", "Europe/Berlin")
	previous := time.Local
	if err := zone.Apply(); err != nil {
		t.Fatal(err)
	}
	defer func() { time.Local = previous }()

	ctx := context.Background()
	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := Run(ctx, pool); err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := db.WithActor(ctx, tx, db.Actor{Channel: "system", Job: "Demodaten"}); err != nil {
		t.Fatal(err)
	}

	count := func() (invoices, statements, agreements int) {
		t.Helper()
		if err := tx.QueryRow(ctx, monthStartViolations, demoSlugs()).Scan(&invoices, &statements, &agreements); err != nil {
			t.Fatal(err)
		}
		return
	}
	if i, s, a := count(); i+s+a != 0 {
		t.Fatalf("after seeding: %d invoices, %d statements and %d agreements off the month; want none", i, s, a)
	}

	// Seeded by an earlier build that wrote the month start a day early.
	for _, stmt := range []string{
		`UPDATE invoices SET period_start=period_start-1, period_end=period_end-1 WHERE tenant_id IN (SELECT id FROM tenants WHERE slug = ANY($1))`,
		`UPDATE travel_statements SET period_start=period_start-1, period_end=period_end-1 WHERE tenant_id IN (SELECT id FROM tenants WHERE slug = ANY($1))`,
		`UPDATE client_addon_prices SET valid_from=valid_from-1 WHERE note LIKE 'Gleicher Haushalt wie%' AND tenant_id IN (SELECT id FROM tenants WHERE slug = ANY($1))`,
	} {
		if _, err := tx.Exec(ctx, stmt, demoSlugs()); err != nil {
			t.Fatal(err)
		}
	}
	if i, s, a := count(); i == 0 || s == 0 || a == 0 {
		t.Fatalf("test setup: %d invoices, %d statements, %d agreements shifted; want some of each", i, s, a)
	}
	for range 2 {
		if err := backfillMonthStarts(ctx, tx); err != nil {
			t.Fatal(err)
		}
		if i, s, a := count(); i+s+a != 0 {
			t.Fatalf("after the repair: %d invoices, %d statements and %d agreements off the month; want none", i, s, a)
		}
	}

	// A partial period a planner billed on the last day of a month is no seed row.
	var id string
	if err := tx.QueryRow(ctx, `
		UPDATE invoices SET period_start=date '2026-11-30', period_end=date '2026-11-30'
		WHERE id = (SELECT i.id FROM invoices i JOIN tenants t ON t.id=i.tenant_id WHERE t.slug = ANY($1) LIMIT 1)
		RETURNING id::text`, demoSlugs()).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := backfillMonthStarts(ctx, tx); err != nil {
		t.Fatal(err)
	}
	var start, end string
	if err := tx.QueryRow(ctx, `SELECT period_start::text, period_end::text FROM invoices WHERE id=$1`, id).Scan(&start, &end); err != nil {
		t.Fatal(err)
	}
	if start != "2026-11-30" || end != "2026-11-30" {
		t.Fatalf("partial invoice period moved to %s..%s, want 2026-11-30..2026-11-30", start, end)
	}
}
