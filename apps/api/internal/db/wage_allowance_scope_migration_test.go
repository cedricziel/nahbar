package db

import (
	"context"
	"testing"
)

// The migration of the change lohn-zulage-und-einsicht: the § 45b allowance
// next to the base wage, and the scope of verguetung.lesen in custom roles.

// Story: lohn-und-befristung: Eigene Rolle behält die Einsicht
func TestMigrationGivesACustomRoleWithWageAccessTheScopeAll(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "081"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	p.exec(`INSERT INTO roles (tenant_id, key, name, kind, permissions) VALUES
		($1, 'buchhaltung', 'Buchhaltung', 'personal', '{rechnungen.lesen:alle,verguetung.lesen,verguetung.bearbeiten}'),
		($1, 'ohne-lohn', 'Ohne Lohn', 'personal', '{rechnungen.lesen:alle}')`, tenant)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	for key, want := range map[string]string{
		"buchhaltung": "rechnungen.lesen:alle,verguetung.lesen:alle,verguetung.bearbeiten,chat.nutzen",
		"ohne-lohn":   "rechnungen.lesen:alle,chat.nutzen",
	} {
		if got := p.scalar(`SELECT array_to_string(permissions, ',') FROM roles WHERE tenant_id=$1 AND key=$2`, tenant, key); got != want {
			t.Errorf("role %s holds %q, want %q", key, got, want)
		}
	}
}

// Story: lohn-und-befristung: Bisheriger Stundenlohn bleibt der Gesamtlohn
func TestMigrationKeepsAnExistingHourlyWageAsTheBaseWageWithoutAllowance(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "081"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	employee := p.scalar(`INSERT INTO employees (tenant_id, first_name, last_name, employment_type)
		VALUES ($1, 'Sandra', 'Hoffmeister', 'part_time') RETURNING id::text`, tenant)
	p.exec(`INSERT INTO employee_wages (tenant_id, employee_id, valid_from, hourly_cents) VALUES ($1, $2, '2025-02-01', 1500)`, tenant, employee)
	before := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='employee_wage'`, tenant)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	if got := p.scalar(`SELECT hourly_cents::text || '/' || coalesce(allowance_45b_cents::text, 'none') FROM employee_wages WHERE employee_id=$1`, employee); got != "1500/none" {
		t.Errorf("the wage is %s, want 1500 without allowance", got)
	}
	if got := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='employee_wage'`, tenant); got != before {
		t.Errorf("the migration wrote %s instead of %s wage history entries", got, before)
	}
}

func TestAllowanceNeedsAnHourlyWageAndAPositiveAmount(t *testing.T) {
	p, tenant := migrated(t)
	employee := p.scalar(`INSERT INTO employees (tenant_id, first_name, last_name, employment_type)
		VALUES ($1, 'Andrea', 'Schulte', 'minijob') RETURNING id::text`, tenant)
	insert := func(hourly, monthly, allowance string) error {
		_, err := p.pool.Exec(context.Background(), `INSERT INTO employee_wages (tenant_id, employee_id, valid_from, hourly_cents, monthly_cents, allowance_45b_cents)
			VALUES ($1, $2, '2027-01-01', `+hourly+`, `+monthly+`, `+allowance+`)`, tenant, employee)
		return err
	}
	if err := insert("NULL", "55600", "50"); err == nil {
		t.Error("an allowance without an hourly wage was accepted")
	}
	if err := insert("1450", "NULL", "0"); err == nil {
		t.Error("an allowance of zero was accepted")
	}
	if err := insert("1450", "NULL", "50"); err != nil {
		t.Errorf("a base wage with an allowance was refused: %v", err)
	}
}
