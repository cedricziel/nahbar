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
	if got := p.scalar(`SELECT pattern || '/' || weekdays::text || '/' || skip_holidays::text FROM assignments WHERE id=$1`, series); got != "weekly/{2}/false" {
		t.Errorf("existing series: pattern/weekdays/skip = %s, want weekly/{2}/false", got)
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
		"14-day on a Monday":         {2, "2027-01-04", true},
		"weekly without anchor":      {1, "", true},
		"14-day without anchor":      {2, "", false},
		"14-day on a Tuesday":        {2, "2027-01-05", false},
		"weekly with an anchor":      {1, "2027-01-04", false},
		"every third week":           {3, "2027-01-04", true},
		"every twelfth week":         {12, "2027-01-04", true},
		"every 13th week is unknown": {13, "2027-01-04", false},
		"every third week no anchor": {3, "", false},
	} {
		if err := insert(c.interval, c.anchor); (err == nil) != c.ok {
			t.Errorf("%s: err = %v, want ok=%v", name, err, c.ok)
		}
	}
}

// Story: vierzehntaegige-serien: Bestehende 14-tägige Serie bleibt jede 2. Woche
func TestSeriesPatternMigrationKeepsAFortnightlySeriesEverySecondWeek(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "066"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	client := p.scalar(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date)
		VALUES ($1, 'Werner', 'Müller', '1945-01-01') RETURNING id::text`, tenant)
	employee := p.scalar(`INSERT INTO employees (tenant_id, first_name, last_name, employment_type)
		VALUES ($1, 'Petra', 'Weber', 'part_time') RETURNING id::text`, tenant)
	service := p.scalar(`INSERT INTO service_types (tenant_id, code, name, category, price_cents)
		VALUES ($1, 'T', 'Betreuung', 'einzelbetreuung', 2000) RETURNING id::text`, tenant)
	weekly := p.scalar(`INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time, valid_from)
		VALUES ($1, $2, $3, $4, 3, '10:00', '11:00', '2026-12-01') RETURNING id::text`, tenant, client, employee, service)
	fortnightly := p.scalar(`INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time,
			valid_from, interval_weeks, anchor_week)
		VALUES ($1, $2, $3, $4, 2, '09:00', '12:00', '2027-01-04', 2, '2027-01-04') RETURNING id::text`, tenant, client, employee, service)
	for _, day := range []string{"2027-01-05", "2027-01-19"} {
		p.exec(`INSERT INTO visits (tenant_id, assignment_id, client_id, employee_id, service_type_id, planned_start, planned_end)
			VALUES ($1, $2, $3, $4, $5, $6::date + time '09:00', $6::date + time '12:00')`, tenant, fortnightly, client, employee, service, day)
	}
	changesBefore := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE entity='assignment'`)

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	row := func(id string) string {
		return p.scalar(`SELECT pattern || '/' || weekdays::text || '/' || weekday || '/' || interval_weeks || '/' || COALESCE(anchor_week::text, '-') || '/' || skip_holidays
			FROM assignments WHERE id=$1`, id)
	}
	if got := row(weekly); got != "weekly/{3}/3/1/-/false" {
		t.Errorf("weekly series = %s, want weekly/{3}/3/1/-/false", got)
	}
	if got := row(fortnightly); got != "weekly/{2}/2/2/2027-01-04/false" {
		t.Errorf("14-day series = %s, want weekly/{2}/2/2/2027-01-04/false: every second week on Tuesday from the same start week", got)
	}
	if got := p.scalar(`SELECT string_agg(planned_start::date::text, ',' ORDER BY planned_start) FROM visits WHERE assignment_id=$1`, fortnightly); got != "2027-01-05,2027-01-19" {
		t.Errorf("visits of the 14-day series = %s, want them unchanged", got)
	}
	if got := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE entity='assignment'`); got != changesBefore {
		t.Errorf("the migration wrote %s change history entries for existing series, want none", got)
	}
}

func TestSeriesPatternChecksKeepTheFieldsTogether(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := Migrate(ctx, pool); err != nil {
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
	insert := func(columns, values string) error {
		_, err := pool.Exec(ctx, `INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, start_time, end_time, valid_from, `+columns+`)
			VALUES ($1, $2, $3, $4, '09:00', '10:00', '2027-01-04', `+values+`)`, tenant, client, employee, service)
		return err
	}
	for name, c := range map[string]struct {
		columns, values string
		ok              bool
	}{
		"weekly on two days":            {"pattern, weekday, weekdays", "'weekly', 1, '{1,4}'", true},
		"weekly without a day":          {"pattern, weekday, weekdays", "'weekly', 1, '{}'", false},
		"weekly with day 8":             {"pattern, weekday, weekdays", "'weekly', 1, '{1,8}'", false},
		"weekly with a daily kind":      {"pattern, weekday, weekdays, daily_kind", "'weekly', 1, '{1}', 'workdays'", false},
		"every third day":               {"pattern, weekday, daily_kind, interval_days", "'daily', 1, 'every_n', 3", true},
		"every 32nd day":                {"pattern, weekday, daily_kind, interval_days", "'daily', 1, 'every_n', 32", false},
		"workdays skipping holidays":    {"pattern, weekday, daily_kind, skip_holidays", "'daily', 1, 'workdays', true", true},
		"sundays and holidays skipping": {"pattern, weekday, daily_kind, skip_holidays", "'daily', 1, 'sundays_holidays', true", false},
		"weekend and holidays skipping": {"pattern, weekday, daily_kind, skip_holidays", "'daily', 1, 'weekend_holidays', true", false},
		"daily without a kind":          {"pattern, weekday", "'daily', 1", false},
		"last Friday of the month":      {"pattern, weekday, month_ordinal", "'monthly', 5, -1", true},
		"fifth Monday of the month":     {"pattern, weekday, month_ordinal", "'monthly', 1, 5", false},
		"monthly without an ordinal":    {"pattern, weekday", "'monthly', 1", false},
		"unknown pattern":               {"pattern, weekday", "'yearly', 1", false},
	} {
		if err := insert(c.columns, c.values); (err == nil) != c.ok {
			t.Errorf("%s: err = %v, want ok=%v", name, err, c.ok)
		}
	}
}
