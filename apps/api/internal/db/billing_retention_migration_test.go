package db

import (
	"context"
	"testing"
)

// The migration of the board decision on billing records: eight years for new
// tenants, while a tenant that exists keeps the period it has stored.
func TestBillingRetentionMigrationKeepsStoredPeriods(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "094"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	untouched := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('Alt', 'alt') RETURNING id::text`)
	longer := p.scalar(`INSERT INTO tenants (name, slug, billing_record_retention_years) VALUES ('Lang', 'lang', 12) RETURNING id::text`)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	fresh := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('Neu', 'neu') RETURNING id::text`)
	for id, want := range map[string]string{untouched: "10", longer: "12", fresh: "8"} {
		if got := p.scalar(`SELECT billing_record_retention_years::text FROM tenants WHERE id=$1`, id); got != want {
			t.Errorf("tenant keeps billing records %s years, want %s", got, want)
		}
	}
	if _, err := pool.Exec(ctx, `UPDATE tenants SET billing_record_retention_years=8 WHERE id=$1`, untouched); err != nil {
		t.Errorf("eight years are refused: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE tenants SET billing_record_retention_years=7 WHERE id=$1`, untouched); err == nil {
		t.Error("seven years are accepted")
	}
}
