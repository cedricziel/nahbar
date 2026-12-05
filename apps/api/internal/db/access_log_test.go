package db

import (
	"context"
	"strings"
	"testing"
	"time"
)

const insertAccess = `INSERT INTO access_log (tenant_id, channel, method, route, status, duration_ms)
	VALUES ($1, 'app', 'GET', '/api/v1/clients/{id}', 200, 3)`

func TestApplicationRoleOnlyInsertsIntoTheAccessLog(t *testing.T) {
	p, tenant := migrated(t)
	app := appPool(t, p.pool)
	ctx := context.Background()
	if _, err := app.Exec(ctx, insertAccess, tenant); err != nil {
		t.Fatalf("insert: %v", err)
	}
	for _, stmt := range []string{
		`UPDATE access_log SET status = 200`,
		`DELETE FROM access_log`,
		`TRUNCATE access_log`,
		`SELECT count(*) FROM access_log`,
		`DROP TABLE access_log`,
	} {
		_, err := app.Exec(ctx, stmt)
		if err == nil || !strings.Contains(err.Error(), "42501") {
			t.Errorf("%s: got %v, want permission denied", stmt, err)
		}
	}
	if got := p.scalar(`SELECT count(*)::text FROM access_log`); got != "1" {
		t.Fatalf("%s rows left, want the inserted one", got)
	}
}

func TestAccessLogViewShowsOnlyTheTenantsRows(t *testing.T) {
	p, tenantA := migrated(t)
	tenantB := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('B', 'b') RETURNING id::text`)
	for _, tenant := range []string{tenantA, tenantA, tenantB} {
		p.exec(insertAccess, tenant)
	}
	p.exec(`INSERT INTO access_log (channel, method, route, status, duration_ms) VALUES ('public', 'POST', '/api/v1/auth/login', 401, 80)`)

	app := appPool(t, p.pool)
	count := func(tenant string) string {
		t.Helper()
		tx, err := app.Begin(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(context.Background()) }()
		if err := WithActor(context.Background(), tx, Actor{TenantID: tenant, Channel: "app"}); err != nil {
			t.Fatal(err)
		}
		return scalar(t, tx, `SELECT count(*)::text FROM access_log_visible`)
	}
	if got := count(tenantA); got != "2" {
		t.Errorf("tenant A sees %s rows, want 2", got)
	}
	if got := count(tenantB); got != "1" {
		t.Errorf("tenant B sees %s rows, want 1", got)
	}
	if got := count(""); got != "0" {
		t.Errorf("a session without tenant sees %s rows, want none", got)
	}
}

func TestAccessLogPartitionsCoverThisAndNextMonth(t *testing.T) {
	p, _ := migrated(t)
	now := time.Now().UTC()
	for _, month := range []time.Time{now, now.AddDate(0, 1, 0)} {
		name := "access_log_" + month.Format("200601")
		if got := p.scalar(`SELECT coalesce(to_regclass('public.' || $1)::text, 'missing')`, name); got != name {
			t.Errorf("partition %s: %s", name, got)
		}
	}
	if got := p.scalar(`SELECT ensure_access_log_partitions()::text`); got != "0" {
		t.Errorf("a second call created %s partitions, want none", got)
	}
}

func TestExpiredAccessLogPartitionsAreDropped(t *testing.T) {
	p, tenant := migrated(t)
	now := time.Now().UTC()
	old := now.AddDate(-11, 0, 0)
	recent := now.AddDate(-9, 0, 0)
	for _, month := range []time.Time{old, recent} {
		start := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC)
		p.exec(`CREATE TABLE access_log_` + month.Format("200601") + ` PARTITION OF access_log
			FOR VALUES FROM ('` + start.Format(time.RFC3339) + `') TO ('` + start.AddDate(0, 1, 0).Format(time.RFC3339) + `')`)
		p.exec(`INSERT INTO access_log (at, tenant_id, channel, method, route, status, duration_ms)
			VALUES ($1, $2, 'app', 'GET', '/x', 200, 1)`, start.Add(time.Hour), tenant)
	}

	app := appPool(t, p.pool)
	var dropped int
	if err := app.QueryRow(context.Background(), `SELECT drop_expired_access_log()`).Scan(&dropped); err != nil {
		t.Fatal(err)
	}
	if dropped != 1 {
		t.Fatalf("dropped %d partitions, want the 11 year old one", dropped)
	}
	exists := func(month time.Time) bool {
		return p.scalar(`SELECT (to_regclass('public.access_log_' || $1) IS NOT NULL)::text`, month.Format("200601")) == "true"
	}
	if exists(old) || !exists(recent) || !exists(now) {
		t.Fatalf("after the drop: 11 years old %v, 9 years old %v, current %v; want false, true, true", exists(old), exists(recent), exists(now))
	}
}

func TestAccessLogWritesAreNotTrackedAsEntityChanges(t *testing.T) {
	p, tenant := migrated(t)
	p.exec(insertAccess, tenant)
	if got := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE entity LIKE 'access_log%'`); got != "0" {
		t.Fatalf("%s entity changes for the access log", got)
	}
}
