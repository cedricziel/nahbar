package db

import (
	"context"
	"strings"
	"testing"
)

func TestAvailabilityMigrationLeavesExistingEmployeesUnrestricted(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "086"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	employee := p.scalar(`INSERT INTO employees (tenant_id, first_name, last_name, employment_type, weekly_hours)
		VALUES ($1,'Petra','Peters','part_time',20) RETURNING id::text`, tenant)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	got := p.scalar(`SELECT unavailable_weekdays::text || '|' || planning_note || '|' || COALESCE(max_weekly_hours::text, 'NULL')
		FROM employees WHERE id=$1`, employee)
	if got != "{}||NULL" {
		t.Errorf("availability of an existing employee = %q, want {}||NULL", got)
	}

	for name, set := range map[string]string{
		"weekday 0":      `unavailable_weekdays='{0}'`,
		"weekday 8":      `unavailable_weekdays='{8}'`,
		"81 characters":  `planning_note='` + strings.Repeat("x", 81) + `'`,
		"zero maximum":   `max_weekly_hours=0`,
		"negative hours": `max_weekly_hours=-1`,
	} {
		if _, err := pool.Exec(ctx, `UPDATE employees SET `+set+` WHERE id=$1`, employee); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}
