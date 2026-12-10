package db

import (
	"context"
	"testing"
)

func TestVacationCutoffMigrationGivesExistingTenantsThe31stOfMarch(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "085"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if got := p.scalar(`SELECT vacation_carryover_cutoff_month || '-' || vacation_carryover_cutoff_day FROM tenants WHERE id=$1`, tenant); got != "3-31" {
		t.Errorf("cutoff of an existing tenant: %s, want 3-31", got)
	}
	if _, err := pool.Exec(ctx, `UPDATE tenants SET vacation_carryover_cutoff_month=13 WHERE id=$1`, tenant); err == nil {
		t.Error("month 13 was accepted")
	}
}
