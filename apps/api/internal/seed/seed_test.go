package seed

import (
	"context"
	"os"
	"testing"

	"matthias/api/internal/db"
)

// TestBackfillAddsMissingClientUser runs in a rolled-back transaction, so the
// shared test database keeps its demo users.
func TestBackfillAddsMissingClientUser(t *testing.T) {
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

	const email = "kunde@matthias.de"
	var wantClient string
	if err := tx.QueryRow(ctx, `DELETE FROM users WHERE email=$1 RETURNING client_id::text`, email).Scan(&wantClient); err != nil {
		t.Fatalf("demo client user missing before the test: %v", err)
	}
	for range 2 {
		if err := backfillClientUsers(ctx, tx); err != nil {
			t.Fatal(err)
		}
	}

	var role, gotClient string
	var count int
	if err := tx.QueryRow(ctx, `SELECT count(*), min(role), min(client_id::text) FROM users WHERE email=$1`, email).
		Scan(&count, &role, &gotClient); err != nil {
		t.Fatal(err)
	}
	if count != 1 || role != "client" || gotClient != wantClient {
		t.Fatalf("after backfill: %d users, role %q, client %s; want one client user for %s", count, role, gotClient, wantClient)
	}
}

func TestDemoInsuranceNumbersCarryAValidCheckDigit(t *testing.T) {
	if got := kvnrCheckDigit('A', "12345678"); got != 0 {
		t.Fatalf("check digit of A12345678: %d, want 0", got)
	}
	seen := map[string]bool{}
	for tenant := range specs {
		for i := range 40 {
			n := demoInsuranceNumber(tenant, i)
			if len(n) != 10 || seen[n] || kvnrCheckDigit(n[0], n[1:9]) != int(n[9]-'0') {
				t.Fatalf("tenant %d client %d: %q", tenant, i, n)
			}
			seen[n] = true
		}
	}
}

func TestBackfillGivesAssignmentClientsAnInsuranceNumber(t *testing.T) {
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

	// Only the seed tenant: other packages' tests write clients of their own
	// tenants concurrently, and a table-wide update deadlocks with them.
	if _, err := tx.Exec(ctx, `
		UPDATE clients c SET insurance_number='' FROM tenants t
		WHERE t.id=c.tenant_id AND t.slug=$1`, specs[0].Slug); err != nil {
		t.Fatal(err)
	}
	if err := backfillInsuranceNumbers(ctx, tx); err != nil {
		t.Fatal(err)
	}
	var missing, private int
	if err := tx.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE c.billing_mode='assignment' AND c.insurance_number=''),
		       count(*) FILTER (WHERE c.billing_mode='private' AND c.insurance_number<>'')
		FROM clients c JOIN tenants t ON t.id=c.tenant_id WHERE t.slug=$1`, specs[0].Slug).Scan(&missing, &private); err != nil {
		t.Fatal(err)
	}
	if missing != 0 || private != 0 {
		t.Fatalf("%d assignment clients without and %d private clients with an insurance number", missing, private)
	}
}

// seededCodes are the codes of the demo catalogue; a tenant may hold services
// that other tests added.
func seededCodes() []string {
	codes := make([]string, len(services))
	for i, s := range services {
		codes[i] = s.Code
	}
	return codes
}

// Story: anfahrtspauschale: Demorechnung an die Pflegekasse mit Anfahrt
// The invoice itself is billed in e2etest; here every demo tenant hangs the
// 5,00 € flat on Einzelbetreuung and on nothing else.
func TestDemoTenantsHangTheTravelFlatOnEinzelbetreuungOnly(t *testing.T) {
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

	check := func(when string) {
		t.Helper()
		rows, err := tx.Query(ctx, `
			SELECT t.slug, s.code, COALESCE(a.code, ''), COALESCE(a.price_cents, 0), COALESCE(a.billing_unit, '')
			FROM tenants t JOIN service_types s ON s.tenant_id=t.id
			LEFT JOIN service_types a ON a.id=s.addon_service_type_id
			WHERE t.slug = ANY($1) AND s.code = ANY($2)`, demoSlugs(), seededCodes())
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		seen := 0
		for rows.Next() {
			var slug, code, addon, unit string
			var cents int
			if err := rows.Scan(&slug, &code, &addon, &cents, &unit); err != nil {
				t.Fatal(err)
			}
			want := ""
			if code == "EB" {
				want, seen = "AF", seen+1
			}
			if addon != want || (want != "" && (cents != 500 || unit != "per_visit")) {
				t.Errorf("%s: service %s has the add-on %q at %d (%s) %s, want %q at 500 per visit", slug, code, addon, cents, unit, when, want)
			}
		}
		if seen != len(specs) {
			t.Errorf("%d demo tenants have an Einzelbetreuung, want %d", seen, len(specs))
		}
	}
	check("after seeding")

	if _, err := tx.Exec(ctx, `UPDATE service_types SET addon_service_type_id=NULL WHERE code='EB'`); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := backfillTravelFlat(ctx, tx); err != nil {
			t.Fatal(err)
		}
	}
	check("after the backfill of a tenant seeded before the flat existed")
}
