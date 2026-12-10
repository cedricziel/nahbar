package db

import (
	"strings"
	"testing"
)

const (
	testIBAN  = "DE89370400440532013000"
	testTaxID = "86095742719"
)

// personnelFixture is a migrated database with one employee who has a personnel
// record; the record's values are the secrets the history must never carry.
func personnelFixture(t *testing.T) (*pgxTest, string, string) {
	t.Helper()
	p, tenant := migrated(t)
	employee := p.scalar(`INSERT INTO employees (tenant_id, first_name, last_name, employment_type)
		VALUES ($1, 'Petra', 'Weber', 'part_time') RETURNING id::text`, tenant)
	p.exec(`INSERT INTO employee_personnel (tenant_id, employee_id, birth_name, iban, tax_id, severely_disabled, disability_degree)
		VALUES ($1, $2, 'Schneider', $3, $4, true, 50)`, tenant, employee, testIBAN, testTaxID)
	return p, tenant, employee
}

// Story: mitarbeiter-erfassung: Verlauf ohne Werte auch für das Büro
func TestPersonnelHistoryNamesTheChangedFieldAndNoValue(t *testing.T) {
	p, tenant, employee := personnelFixture(t)
	p.exec(`UPDATE employee_personnel SET iban='DE02120300000000202051' WHERE employee_id=$1`, employee)

	got := p.scalar(`SELECT array_to_string(changed_fields, ',') FROM entity_changes
		WHERE tenant_id=$1 AND entity='employee_personnel' AND entity_id=$2 AND op='update'`, tenant, employee)
	if got != "iban" {
		t.Fatalf("the update names the fields %q, want only iban", got)
	}
	whole := p.scalar(`SELECT coalesce(string_agg(c::text, ' '), '') FROM entity_changes c WHERE c.tenant_id=$1`, tenant)
	for _, secret := range []string{testIBAN, "DE02120300000000202051", testTaxID, "Schneider"} {
		if strings.Contains(whole, secret) {
			t.Errorf("the change history carries the value %q: %s", secret, whole)
		}
	}
	if n := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='employee_personnel'
		AND (before IS NOT NULL OR after IS NOT NULL)`, tenant); n != "0" {
		t.Errorf("%s history entries hold a state, want none", n)
	}
}

func TestPersonnelHistoryOfANewRecordNamesTheFieldsThatHoldAValueAndEveryFlag(t *testing.T) {
	p, tenant, employee := personnelFixture(t)
	got := p.scalar(`SELECT array_to_string(changed_fields, ',') FROM entity_changes
		WHERE tenant_id=$1 AND entity='employee_personnel' AND entity_id=$2 AND op='create'`, tenant, employee)
	if want := "birth_name,disability_degree,iban,other_minijob,pension_insurance_waiver,previously_employed,severely_disabled,tax_id"; got != want {
		t.Errorf("the creation names %q, want %q", got, want)
	}
}

// A flag named only when it is true would give its value away to every reader
// of the history, so a record of false flags names the same flags as one of
// true flags.
func TestPersonnelHistoryDoesNotGiveAFlagAwayByItsName(t *testing.T) {
	p, tenant, employee := personnelFixture(t)
	other := p.scalar(`INSERT INTO employees (tenant_id, first_name, last_name, employment_type)
		VALUES ($1, 'Paula', 'Pohl', 'part_time') RETURNING id::text`, tenant)
	p.exec(`INSERT INTO employee_personnel (tenant_id, employee_id, iban, tax_id, severely_disabled, other_minijob)
		VALUES ($1, $2, $3, $4, false, true)`, tenant, other, testIBAN, testTaxID)

	flags := func(id string) string {
		return p.scalar(`SELECT array_to_string(ARRAY(SELECT f FROM unnest(changed_fields) f
				WHERE f IN ('severely_disabled','previously_employed','other_minijob','pension_insurance_waiver','disability_degree') ORDER BY f), ',')
			FROM entity_changes WHERE tenant_id=$1 AND entity='employee_personnel' AND entity_id=$2 AND op='create'`, tenant, id)
	}
	if a, b := flags(employee), flags(other); a != b {
		t.Errorf("a record with flags set names %q, one with other flags %q: the names give the values away", a, b)
	}
	p.exec(`DELETE FROM employee_personnel WHERE employee_id=$1`, other)
	if got := p.scalar(`SELECT array_to_string(ARRAY(SELECT f FROM unnest(changed_fields) f
			WHERE f IN ('severely_disabled','previously_employed','other_minijob','pension_insurance_waiver','disability_degree') ORDER BY f), ',')
		FROM entity_changes WHERE tenant_id=$1 AND entity='employee_personnel' AND entity_id=$2 AND op='delete'`, tenant, other); got != flags(employee) {
		t.Errorf("the deletion names the flags %q, want %q", got, flags(employee))
	}
}

func TestPersonnelUpdateWithoutAChangeRecordsNothing(t *testing.T) {
	p, tenant, employee := personnelFixture(t)
	p.exec(`UPDATE employee_personnel SET iban = iban, updated_at = now() + interval '1 second' WHERE employee_id=$1`, employee)
	if n := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='employee_personnel' AND op='update'`, tenant); n != "0" {
		t.Errorf("%s update entries for an unchanged record, want none", n)
	}
}

// ALTER TABLE makes the automatic tracking look at the table again; it must not
// put the trigger that records values on it.
func TestPersonnelTableKeepsItsFieldNameTriggerAfterAlterTable(t *testing.T) {
	p, tenant, employee := personnelFixture(t)
	p.exec(`ALTER TABLE employee_personnel ADD COLUMN scratch TEXT`)
	p.exec(`UPDATE employee_personnel SET tax_id='12345678995' WHERE employee_id=$1`, employee)

	if n := p.scalar(`SELECT count(*)::text FROM pg_trigger g WHERE g.tgrelid='employee_personnel'::regclass
		AND g.tgfoid='record_entity_change'::regproc`); n != "0" {
		t.Fatalf("the value-recording trigger sits on employee_personnel")
	}
	whole := p.scalar(`SELECT coalesce(string_agg(c::text, ' '), '') FROM entity_changes c WHERE c.tenant_id=$1`, tenant)
	if strings.Contains(whole, "12345678995") || strings.Contains(whole, testTaxID) {
		t.Errorf("a tax id reached the history after ALTER TABLE: %s", whole)
	}
}

func TestFullTimeWeeklyHoursDefaultsTo39AndAHalfAndStaysInRange(t *testing.T) {
	p, tenant := migrated(t)
	if got := p.scalar(`SELECT full_time_weekly_hours::text FROM tenants WHERE id=$1`, tenant); got != "39.50" {
		t.Errorf("default %s, want 39.50", got)
	}
	for _, bad := range []string{"9.99", "48.01", "60"} {
		if _, err := p.pool.Exec(t.Context(), `UPDATE tenants SET full_time_weekly_hours=`+bad+` WHERE id=$1`, tenant); err == nil {
			t.Errorf("%s hours were accepted", bad)
		}
	}
}

func TestPersonnelRecordIsIsolatedByTenant(t *testing.T) {
	p, tenant, employee := personnelFixture(t)
	other := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('U', 'u') RETURNING id::text`)
	if _, err := p.pool.Exec(t.Context(), `INSERT INTO employee_personnel (tenant_id, employee_id) VALUES ($1, $2)`, other, employee); err == nil {
		t.Errorf("a record of tenant %s points at an employee of tenant %s", other, tenant)
	}
}

func TestApplicationRoleMayChangeTheFullTimeHours(t *testing.T) {
	p, tenant := migrated(t)
	ctx := t.Context()
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SET LOCAL ROLE matthias_app`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true), set_config('app.channel', 'app', true)`, tenant); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE tenants SET full_time_weekly_hours = 39 WHERE id=$1`, tenant); err != nil {
		t.Errorf("the application role may not set the full-time hours: %v", err)
	}
}
