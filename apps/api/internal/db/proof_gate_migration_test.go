package db

import (
	"context"
	"testing"
)

// TestProofGateStartsAfterTheMigrationForExistingTenants checks that a tenant
// that exists when the monthly release arrives is not asked to release the
// month it is in, whose visits predate the review, while a tenant created
// afterwards is.
func TestProofGateStartsAfterTheMigrationForExistingTenants(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "046"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO tenants (name, slug) VALUES ('Alt', 'alt')`); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO tenants (name, slug) VALUES ('Neu', 'neu')`); err != nil {
		t.Fatal(err)
	}

	gateMonthsAhead := func(slug string) int {
		t.Helper()
		var months int
		if err := pool.QueryRow(ctx, `
			SELECT (EXTRACT(YEAR FROM age(proof_gate_from, date_trunc('month', now())::date)) * 12
			      + EXTRACT(MONTH FROM age(proof_gate_from, date_trunc('month', now())::date)))::int
			FROM tenants WHERE slug=$1`, slug).Scan(&months); err != nil {
			t.Fatal(err)
		}
		return months
	}
	if got := gateMonthsAhead("alt"); got != 1 {
		t.Errorf("existing tenant: gate %d months after this month, want 1", got)
	}
	if got := gateMonthsAhead("neu"); got != 0 {
		t.Errorf("new tenant: gate %d months after this month, want 0", got)
	}
}
