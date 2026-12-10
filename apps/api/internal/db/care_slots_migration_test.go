package db

import (
	"context"
	"strconv"
	"testing"
)

// Story: betreuungsbedarf: Bedarf nach der Umstellung
func TestCareSlotsMigrationMakesEveryDemandEinsatz1(t *testing.T) {
	pool := freshDatabase(t)
	ctx := context.Background()
	if err := migrateBefore(ctx, pool, "083"); err != nil {
		t.Fatal(err)
	}
	p := &pgxTest{t: t, pool: pool}
	tenant := p.scalar(`INSERT INTO tenants (name, slug) VALUES ('T', 't') RETURNING id::text`)
	service := p.scalar(`INSERT INTO service_types (tenant_id, code, name, category, price_cents)
		VALUES ($1, 'T', 'Alltagsbegleitung', 'einzelbetreuung', 2000) RETURNING id::text`, tenant)
	employee := p.scalar(`INSERT INTO employees (tenant_id, first_name, last_name, employment_type)
		VALUES ($1, 'Petra', 'Weber', 'part_time') RETURNING id::text`, tenant)

	type old struct {
		visits, weeks, minutes any
		staff                  int
		serviceType            any
		pattern, weekdays      any
		dailyKind              any
		intervalDays           any
		monthOrdinal, weekday  any
		skipHolidays           bool
	}
	insert := func(last string, d old) string {
		return p.scalar(`INSERT INTO clients (tenant_id, first_name, last_name, birth_date,
				care_visits, care_interval_weeks, care_minutes, care_staff, care_service_type_id,
				care_pattern, care_weekdays, care_daily_kind, care_interval_days, care_month_ordinal, care_weekday, care_skip_holidays)
			VALUES ($1, 'Test', $2, '1950-01-01', $3, $4, $5, $6, $7, $8, $9::smallint[], $10, $11, $12, $13, $14) RETURNING id::text`,
			tenant, last, d.visits, d.weeks, d.minutes, d.staff, d.serviceType,
			d.pattern, d.weekdays, d.dailyKind, d.intervalDays, d.monthOrdinal, d.weekday, d.skipHolidays)
	}
	demands := map[string]old{
		"Lange":               {visits: 2, weeks: 1, minutes: 90, staff: 1, serviceType: service, pattern: "weekly", weekdays: "{1,4}"},
		"Mueller":             {visits: 1, weeks: 2, minutes: 180, staff: 1, pattern: "weekly"},
		"Werktag":             {minutes: 30, staff: 1, pattern: "daily", dailyKind: "workdays", skipHolidays: true},
		"Alle3Tage":           {minutes: 45, staff: 1, pattern: "daily", dailyKind: "every_n", intervalDays: 3},
		"Monat":               {minutes: 60, staff: 1, pattern: "monthly", monthOrdinal: -1, weekday: 5},
		"NachBedarf":          {staff: 1, pattern: "on_demand"},
		"NurZweiKraefte":      {staff: 2},
		"NurMinuten":          {minutes: 60, staff: 1},
		"NurLeistung":         {staff: 1, serviceType: service},
		"ZweiKraefteTaeglich": {minutes: 20, staff: 2, pattern: "daily", dailyKind: "every_n", intervalDays: 1},
	}
	ids := map[string]string{}
	for last, d := range demands {
		ids[last] = insert(last, d)
	}
	noDemand := insert("OhneBedarf", old{staff: 1})
	series := p.scalar(`INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time, valid_from)
		VALUES ($1, $2, $3, $4, 1, '08:00', '08:45', '2027-01-04') RETURNING id::text`, tenant, ids["Lange"], employee, service)

	wantRows := len(demands)
	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	if got := p.scalar(`SELECT count(*)::text FROM client_care_slots`); got != strconv.Itoa(wantRows) {
		t.Fatalf("slots after the migration: %s, want one per client with a demand (%d)", got, wantRows)
	}
	if got := p.scalar(`SELECT count(*)::text FROM client_care_slots WHERE client_id=$1`, noDemand); got != "0" {
		t.Errorf("client without demand has %s slots, want 0", got)
	}
	read := func(id string) string {
		return p.scalar(`SELECT concat_ws('/', position, label, COALESCE(care_pattern, '-'), COALESCE(care_visits::text, '-'),
				COALESCE(care_interval_weeks::text, '-'), COALESCE(care_weekdays::text, '-'), COALESCE(care_daily_kind, '-'),
				COALESCE(care_interval_days::text, '-'), COALESCE(care_month_ordinal::text, '-'), COALESCE(care_weekday::text, '-'),
				care_skip_holidays::text, COALESCE(care_minutes::text, '-'), care_staff, COALESCE(care_service_type_id::text, '-'),
				COALESCE(time_from::text, '-'), COALESCE(time_to::text, '-'), COALESCE(employee_id::text, '-'))
			FROM client_care_slots WHERE client_id=$1`, id)
	}
	for name, want := range map[string]string{
		"Lange":               "1/Einsatz 1/weekly/2/1/{1,4}/-/-/-/-/false/90/1/" + service + "/-/-/-",
		"Mueller":             "1/Einsatz 1/weekly/1/2/-/-/-/-/-/false/180/1/-/-/-/-",
		"Werktag":             "1/Einsatz 1/daily/-/-/-/workdays/-/-/-/true/30/1/-/-/-/-",
		"Alle3Tage":           "1/Einsatz 1/daily/-/-/-/every_n/3/-/-/false/45/1/-/-/-/-",
		"Monat":               "1/Einsatz 1/monthly/-/-/-/-/-/-1/5/false/60/1/-/-/-/-",
		"NachBedarf":          "1/Einsatz 1/on_demand/-/-/-/-/-/-/-/false/-/1/-/-/-/-",
		"NurZweiKraefte":      "1/Einsatz 1/-/-/-/-/-/-/-/-/false/-/2/-/-/-/-",
		"NurMinuten":          "1/Einsatz 1/-/-/-/-/-/-/-/-/false/60/1/-/-/-/-",
		"NurLeistung":         "1/Einsatz 1/-/-/-/-/-/-/-/-/false/-/1/" + service + "/-/-/-",
		"ZweiKraefteTaeglich": "1/Einsatz 1/daily/-/-/-/every_n/1/-/-/false/20/2/-/-/-/-",
	} {
		if got := read(ids[name]); got != want {
			t.Errorf("%s: slot = %s, want %s", name, got, want)
		}
	}

	// The old demand columns are gone, the series keep running without a slot.
	if got := p.scalar(`SELECT count(*)::text FROM information_schema.columns
		WHERE table_name='clients' AND column_name IN ('care_pattern', 'care_visits', 'care_interval_weeks', 'care_weekdays',
			'care_daily_kind', 'care_interval_days', 'care_month_ordinal', 'care_weekday', 'care_skip_holidays',
			'care_minutes', 'care_staff', 'care_service_type_id')`); got != "0" {
		t.Errorf("%s demand columns are left on clients, want 0", got)
	}
	if got := p.scalar(`SELECT COALESCE(care_slot_id::text, '-') FROM assignments WHERE id=$1`, series); got != "-" {
		t.Errorf("the existing series belongs to slot %s, want none", got)
	}
	// The conversion is nobody's change.
	if got := p.scalar(`SELECT count(*)::text FROM entity_changes WHERE entity='client_care_slot'`); got != "0" {
		t.Errorf("%s history rows for the converted slots, want 0", got)
	}
	// The remaining rules of a slot.
	for name, sql := range map[string]string{
		"a fifth position":                `INSERT INTO client_care_slots (tenant_id, client_id, position, label) VALUES ($1, $2, 5, 'Einsatz 5')`,
		"the same position twice":         `INSERT INTO client_care_slots (tenant_id, client_id, position, label) VALUES ($1, $2, 1, 'Anders')`,
		"the same label in other case":    `INSERT INTO client_care_slots (tenant_id, client_id, position, label) VALUES ($1, $2, 2, 'EINSATZ 1')`,
		"a window that ends before start": `INSERT INTO client_care_slots (tenant_id, client_id, position, label, time_from, time_to) VALUES ($1, $2, 2, 'abends', '19:00', '17:30')`,
		"a label of 41 characters":        `INSERT INTO client_care_slots (tenant_id, client_id, position, label) VALUES ($1, $2, 2, repeat('x', 41))`,
	} {
		if _, err := pool.Exec(ctx, sql, tenant, ids["Lange"]); err == nil {
			t.Errorf("%s was accepted, want refused", name)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO client_care_slots (tenant_id, client_id, position, label, time_from, time_to, care_staff)
		VALUES ($1, $2, 2, 'abends', '17:30', '19:00', 1)`, tenant, ids["Lange"]); err != nil {
		t.Errorf("a second slot with a window: %v", err)
	}
}
