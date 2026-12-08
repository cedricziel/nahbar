package db

import (
	"context"
	"testing"
)

// Story: vierzehntaegige-serien: Bestehende Serien bleiben wöchentlich
func TestSeriesRhythmMigrationKeepsExistingSeriesWeekly(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "060"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	client := p.scalar(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date)
		VALUES ($1, 'Anna', 'Meier', '1950-01-01') RETURNING id::text`, tenant)
	employee := p.scalar(`INSERT INTO employees (tenant_id, first_name, last_name, employment_type)
		VALUES ($1, 'Petra', 'Weber', 'part_time') RETURNING id::text`, tenant)
	service := p.scalar(`INSERT INTO service_types (tenant_id, code, name, category, price_cents)
		VALUES ($1, 'T', 'Betreuung', 'einzelbetreuung', 2000) RETURNING id::text`, tenant)
	series := p.scalar(`INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time, valid_from)
		VALUES ($1, $2, $3, $4, 2, '09:00', '12:00', '2026-06-01') RETURNING id::text`, tenant, client, employee, service)
	for _, day := range []string{"2026-06-02", "2026-06-09", "2026-06-16"} {
		p.exec(`INSERT INTO visits (tenant_id, assignment_id, client_id, employee_id, service_type_id, planned_start, planned_end)
			VALUES ($1, $2, $3, $4, $5, $6::date + time '09:00', $6::date + time '12:00')`, tenant, series, client, employee, service, day)
	}

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if got := p.scalar(`SELECT count(*)::text FROM visits WHERE assignment_id=$1`, series); got != "3" {
		t.Errorf("visits of the existing series: %s, want the 3 weekly ones unchanged", got)
	}
	if got := p.scalar(`SELECT interval_weeks::text || '/' || COALESCE(anchor_week::text, '-') FROM assignments WHERE id=$1`, series); got != "1/-" {
		t.Errorf("existing series: interval/anchor = %s, want 1/-", got)
	}

	insert := func(interval int, anchor string) error {
		_, err := pool.Exec(ctx, `INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time,
				valid_from, interval_weeks, anchor_week)
			VALUES ($1, $2, $3, $4, 2, '09:00', '12:00', '2027-01-04', $5, NULLIF($6, '')::date)`, tenant, client, employee, service, interval, anchor)
		return err
	}
	for name, c := range map[string]struct {
		interval int
		anchor   string
		ok       bool
	}{
		"14-day on a Monday":          {2, "2027-01-04", true},
		"weekly without anchor":       {1, "", true},
		"14-day without anchor":       {2, "", false},
		"14-day on a Tuesday":         {2, "2027-01-05", false},
		"weekly with an anchor":       {1, "2027-01-04", false},
		"every third week is unknown": {3, "2027-01-04", false},
	} {
		if err := insert(c.interval, c.anchor); (err == nil) != c.ok {
			t.Errorf("%s: err = %v, want ok=%v", name, err, c.ok)
		}
	}
}
