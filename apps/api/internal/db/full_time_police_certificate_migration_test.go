package db

import (
	"context"
	"strings"
	"testing"
)

// The migration of the change vollzeit-und-fuehrungszeugnis: full time at 39.5
// hours for the tenants still on the old default, and no new document without a
// file.

// Story: mitarbeiter-erfassung: Frühere Vorgabe 40 wird 39,5
func TestMigrationMovesTheOldDefaultOfFortyHoursToThirtyNineAndAHalf(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "080"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	old := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('Alt', 'alt') RETURNING id::text`)
	own := p.scalar(`INSERT INTO tenants (name, slug, full_time_weekly_hours) VALUES ('Eigen', 'eigen', 38) RETURNING id::text`)
	employee := func(tenant, name, employmentType string, hours float64, honorary bool) string {
		return p.scalar(`INSERT INTO employees (tenant_id, first_name, last_name, employment_type, weekly_hours)
			VALUES ($1, 'E', $2, $3, $4) RETURNING id::text`, tenant, name, employmentType, hours)
	}
	sandra := employee(old, "Sandra", "part_time", 39.5, false)
	melanie := employee(old, "Melanie", "part_time", 26, false)
	minijob := employee(old, "Mini", "minijob", 40, false)
	honorary := employee(old, "Ehren", "honorary", 40, true)
	other := employee(own, "Andere", "part_time", 39.5, false)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	for tenant, want := range map[string]string{old: "39.50", own: "38.00"} {
		if got := p.scalar(`SELECT full_time_weekly_hours::text FROM tenants WHERE id=$1`, tenant); got != want {
			t.Errorf("tenant %s is on %s hours, want %s", tenant, got, want)
		}
	}
	for id, want := range map[string]string{
		sandra: "full_time", melanie: "part_time", minijob: "minijob", honorary: "honorary", other: "part_time",
	} {
		if got := p.scalar(`SELECT employment_type FROM employees WHERE id=$1`, id); got != want {
			t.Errorf("employee %s is %s, want %s", id, got, want)
		}
	}
	if got := p.scalar(`SELECT (before->>'fullTimeWeeklyHours') || ' -> ' || (after->>'fullTimeWeeklyHours') || ' ' || coalesce(user_id::text, 'no user')
		FROM audit_log WHERE tenant_id=$1 AND entity='full_time_hours'`, old); got != "40 -> 39.5 no user" {
		t.Errorf("the audit entry of the moved tenant is %q", got)
	}
	if got := p.scalar(`SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity='full_time_hours'`, own); got != "0" {
		t.Errorf("the tenant with its own value got %s audit entries", got)
	}
	if got := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('Neu', 'neu') RETURNING full_time_weekly_hours::text`); got != "39.50" {
		t.Errorf("a new tenant starts with %s hours, want 39.50", got)
	}
}

type documentFixture struct {
	*pgxTest
	tenant, employee string
}

func newDocumentFixture(t *testing.T) documentFixture {
	t.Helper()
	p, tenant := migrated(t)
	employee := p.scalar(`INSERT INTO employees (tenant_id, first_name, last_name, employment_type)
		VALUES ($1, 'Petra', 'Weber', 'part_time') RETURNING id::text`, tenant)
	return documentFixture{p, tenant, employee}
}

func TestMigrationKeepsAnEarlierInspectionAsSeenOnly(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "080"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('Alt', 'alt') RETURNING id::text`)
	employee := p.scalar(`INSERT INTO employees (tenant_id, first_name, last_name, employment_type)
		VALUES ($1, 'Petra', 'Weber', 'part_time') RETURNING id::text`, tenant)
	seen := p.scalar(`INSERT INTO employee_documents (tenant_id, employee_id, kind, checked_on)
		VALUES ($1, $2, 'fuehrungszeugnis', '2026-01-10') RETURNING id::text`, tenant, employee)
	filed := p.scalar(`INSERT INTO employee_documents (tenant_id, employee_id, kind, checked_on, content_type, filename, size_bytes, data)
		VALUES ($1, $2, 'fuehrerschein', '2026-01-10', 'application/pdf', 'f.pdf', 3, '\x010203') RETURNING id::text`, tenant, employee)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{seen: "true", filed: "false"} {
		if got := p.scalar(`SELECT seen_only::text FROM employee_documents WHERE id=$1`, id); got != want {
			t.Errorf("document %s has seen_only=%s, want %s", id, got, want)
		}
	}
}

// Even a fault in the API cannot store a new document without a file: the
// application role has no right to write seen_only, and the table demands a
// file unless that flag is set.
func TestApplicationRoleCannotStoreADocumentWithoutAFile(t *testing.T) {
	f := newDocumentFixture(t)
	app := appPool(t, f.pool)
	ctx := context.Background()

	insert := func(kind string, columns, values string) error {
		tx, err := app.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if err := WithActor(ctx, tx, Actor{TenantID: f.tenant, Channel: "app"}); err != nil {
			t.Fatal(err)
		}
		_, err = tx.Exec(ctx, `INSERT INTO employee_documents (tenant_id, employee_id, kind, checked_on`+columns+`)
			VALUES ($1, $2, $3, '2026-01-10'`+values+`)`, f.tenant, f.employee, kind)
		return err
	}
	const file = `, content_type, filename, size_bytes, data`
	const fileValues = `, 'application/pdf', 'f.pdf', 3, '\x010203'`

	for _, kind := range []string{"fuehrungszeugnis", "erste_hilfe"} {
		if err := insert(kind, "", ""); err == nil {
			t.Errorf("a %s without file was stored", kind)
		}
		if err := insert(kind, `, seen_only`, `, true`); err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Errorf("a %s with seen_only=true gave %v, want permission denied", kind, err)
		}
		if err := insert(kind, file, fileValues); err != nil {
			t.Errorf("a %s with a file was refused: %v", kind, err)
		}
	}
}

func TestOwnerMayStillMarkAnInspectionAsSeenOnly(t *testing.T) {
	f := newDocumentFixture(t)
	f.exec(`INSERT INTO employee_documents (tenant_id, employee_id, kind, checked_on, seen_only)
		VALUES ($1, $2, 'fuehrungszeugnis', '2026-01-10', true)`, f.tenant, f.employee)
	if _, err := f.pool.Exec(context.Background(), `UPDATE employee_documents SET seen_only=false WHERE employee_id=$1`, f.employee); err == nil {
		t.Error("a document without file lost its seen_only flag")
	}
}
