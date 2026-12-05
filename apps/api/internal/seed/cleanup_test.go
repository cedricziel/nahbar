package seed

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/db"
)

// TestCleanupE2ERemovesOnlyE2ERecords runs in a rolled-back transaction, so the
// shared test database keeps its demo data.
func TestCleanupE2ERemovesOnlyE2ERecords(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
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
	// verify runs the e2e suite first; clear what it left before counting.
	if _, err := cleanupE2E(ctx, tx); err != nil {
		t.Fatal(err)
	}

	scalar := func(sql string, args ...any) string {
		t.Helper()
		var v string
		if err := tx.QueryRow(ctx, sql, args...).Scan(&v); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return v
	}
	tenant := scalar(`SELECT id::text FROM tenants WHERE slug=$1`, specs[0].Slug)
	demoEmployee := scalar(`SELECT id::text FROM employees WHERE tenant_id=$1 ORDER BY created_at, id LIMIT 1`, tenant)
	service := scalar(`SELECT id::text FROM service_types WHERE tenant_id=$1 LIMIT 1`, tenant)
	client := func(first, last string) string {
		return scalar(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date, start_date)
			VALUES ($1,$2,$3,'1940-01-01','2024-01-01') RETURNING id::text`, tenant, first, last)
	}
	e2eClient := client("E2E", "Klient 20261204-abc")
	keptClient := client("E2Emma", "Muster")
	e2eEmployee := scalar(`INSERT INTO employees (tenant_id, first_name, last_name, employment_type, weekly_hours, team)
		VALUES ($1,'E2E','Mitarbeiter 1','part_time',20,'E2E') RETURNING id::text`, tenant)
	scalar(`INSERT INTO users (tenant_id, email, password_hash, name, role, employee_id)
		VALUES ($1,'e2e-login-x@example.invalid','x','E2E','field',$2) RETURNING id::text`, tenant, e2eEmployee)
	visit := scalar(`INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents)
		VALUES ($1,$2,$3,$4,now()-interval '2 days',now()-interval '2 days'+interval '1 hour','completed',3000) RETURNING id::text`,
		tenant, e2eClient, demoEmployee, service)
	scalar(`INSERT INTO trips (tenant_id, employee_id, visit_id, trip_date) VALUES ($1,$2,$3,CURRENT_DATE) RETURNING id::text`,
		tenant, demoEmployee, visit)
	invoice := scalar(`INSERT INTO invoices (tenant_id, number, client_id, period_start, period_end, status, subtotal_cents, total_cents, issued_at)
		VALUES ($1,'E2E-TEST-1',$2,CURRENT_DATE-30,CURRENT_DATE,'cancelled',3000,3000,now()) RETURNING id::text`, tenant, e2eClient)
	scalar(`INSERT INTO invoice_documents (tenant_id, invoice_id, kind, filename, data)
		VALUES ($1,$2,'invoice','Rechnung_E2E-TEST-1.pdf','%PDF') RETURNING id::text`, tenant, invoice)
	scalar(`INSERT INTO invoices (tenant_id, number, client_id, period_start, period_end, status, subtotal_cents, total_cents, cancels_invoice_id)
		VALUES ($1,'ST-E2E-TEST-1',$2,CURRENT_DATE-30,CURRENT_DATE,'issued',-3000,-3000,$3) RETURNING id::text`, tenant, e2eClient, invoice)
	scalar(`INSERT INTO oauth_clients (client_name, redirect_uris) VALUES ('E2E Assistent','{https://client.example/cb}') RETURNING id::text`)

	removed := map[string]int{"clients": 1, "employees": 1, "invoices": 2, "invoice_documents": 1, "visits": 1, "trips": 1, "users": 1, "oauth_clients": 1}
	counts := func() map[string]int {
		out := map[string]int{}
		for table := range removed {
			var n int
			// Other packages' tests write to the same database in parallel, so
			// count only the demo tenant and the E2E OAuth clients.
			row := func() pgx.Row {
				if table == "oauth_clients" {
					return tx.QueryRow(ctx, "SELECT count(*) FROM oauth_clients WHERE client_name LIKE 'E2E %'")
				}
				return tx.QueryRow(ctx, "SELECT count(*) FROM "+table+" WHERE tenant_id=$1", tenant)
			}()
			if err := row.Scan(&n); err != nil {
				t.Fatal(err)
			}
			out[table] = n
		}
		return out
	}
	before := counts()
	for range 2 {
		if _, err := cleanupE2E(ctx, tx); err != nil {
			t.Fatal(err)
		}
	}
	after := counts()
	for table, n := range removed {
		if got := before[table] - after[table]; got != n {
			t.Errorf("%s: removed %d rows, want %d", table, got, n)
		}
	}
	if scalar(`SELECT count(*)::text FROM clients WHERE id=$1`, keptClient) != "1" {
		t.Error("a client whose name only starts with E2E was removed")
	}
}
