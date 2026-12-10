package api

import (
	"math"
	"testing"
)

// Story: betreuungsbedarf: Jeden dritten Tag und monatlich umgerechnet
func TestWeeklyVisitsOfEveryPattern(t *testing.T) {
	for name, c := range map[string]struct {
		rate visitRate
		want float64
	}{
		"weekly, 2 visits":           {visitRate{Kind: patternWeekly, Visits: 2, IntervalWeeks: 1}, 2},
		"weekly, every 2nd week":     {visitRate{Kind: patternWeekly, Visits: 1, IntervalWeeks: 2}, 0.5},
		"weekly, 3 visits every 3rd": {visitRate{Kind: patternWeekly, Visits: 3, IntervalWeeks: 3}, 1},
		"daily":                      {visitRate{Kind: patternDaily, DailyKind: dailyEveryN, IntervalDays: 1}, 7},
		"every 3rd day":              {visitRate{Kind: patternDaily, DailyKind: dailyEveryN, IntervalDays: 3}, 7.0 / 3},
		"workdays":                   {visitRate{Kind: patternDaily, DailyKind: dailyWorkdays}, 5},
		"sundays and holidays":       {visitRate{Kind: patternDaily, DailyKind: dailySundaysHolidays}, 1},
		"weekend and holidays":       {visitRate{Kind: patternDaily, DailyKind: dailyWeekendHolidays}, 2},
		"monthly":                    {visitRate{Kind: patternMonthly}, 12.0 / 52},
	} {
		if got := c.rate.perWeek(); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%s: %v visits per week, want %v", name, got, c.want)
		}
	}
	if round2(7.0/3) != 2.33 || round2(12.0/52) != 0.23 || round2(12.0/52*120) != 27.69 {
		t.Errorf("rounding: %v %v %v, want 2.33 0.23 27.69", round2(7.0/3), round2(12.0/52), round2(12.0/52*120))
	}
}

// demandClient inserts an active client with a care demand and returns its id.
func demandClient(t *testing.T, e *itEnv, fx tenantFx, last string, demand map[string]any) string {
	t.Helper()
	id := e.scalar(t, `INSERT INTO clients (tenant_id, first_name, last_name, birth_date, status, start_date)
		VALUES ($1, 'Kunde', $2, '1940-02-01', 'active', '2026-01-01') RETURNING id::text`, fx.ID, last)
	e.expect(t, 200, "PUT", "/api/v1/clients/"+id+"/care-demand", fx.Tokens["office"], demand)
	return id
}

// patternSeries inserts an active series of the client with the pattern.
func openDemandSeries(t *testing.T, e *itEnv, fx tenantFx, clientID, pattern, weekdays, dailyKind string, intervalDays int, skip bool, minutes int) {
	t.Helper()
	e.exec(t, `INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time, valid_from,
			pattern, weekdays, daily_kind, interval_days, month_ordinal, skip_holidays)
		VALUES ($1, $2, $3, $4, 1, '09:00', ('09:00'::time + make_interval(mins => $5)), '2026-01-05',
			$6, NULLIF($7, '')::smallint[], NULLIF($8, ''), NULLIF($9, 0), CASE WHEN $6 = 'monthly' THEN 1 END, $10)`,
		fx.ID, clientID, fx.EmployeeID, fx.ServiceID, minutes, pattern, weekdays, dailyKind, intervalDays, skip)
}

func openEntry(t *testing.T, e *itEnv, fx tenantFx, week, clientID string) map[string]any {
	t.Helper()
	out := e.expect(t, 200, "GET", "/api/v1/care-demand/open?week="+week, fx.Tokens["office"], nil)
	for _, item := range out["items"].([]any) {
		if entry := item.(map[string]any); entry["clientId"] == clientID {
			return entry
		}
	}
	return nil
}

func wantCoverage(t *testing.T, entry map[string]any, needVisits, planVisits, needMinutes, planMinutes float64) {
	t.Helper()
	if entry == nil {
		t.Fatalf("client is not on the open demand, want %v of %v visits and %v of %v minutes", planVisits, needVisits, planMinutes, needMinutes)
	}
	if entry["neededVisitsPerWeek"] != needVisits || entry["plannedVisitsPerWeek"] != planVisits ||
		entry["neededMinutesPerWeek"] != needMinutes || entry["plannedMinutesPerWeek"] != planMinutes {
		t.Errorf("coverage = %v of %v visits, %v of %v minutes, want %v of %v and %v of %v",
			entry["plannedVisitsPerWeek"], entry["neededVisitsPerWeek"], entry["plannedMinutesPerWeek"], entry["neededMinutesPerWeek"],
			planVisits, needVisits, planMinutes, needMinutes)
	}
}

// Story: betreuungsbedarf: Werktage decken keinen täglichen Bedarf
func TestWorkdaysDoNotCoverADailyDemand(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	werner := demandClient(t, e, fx, "Müller", map[string]any{"pattern": "daily", "dailyKind": "every_n", "intervalDays": 1, "minutes": 30})
	openDemandSeries(t, e, fx, werner, "daily", "", "workdays", 0, false, 30)

	wantCoverage(t, openEntry(t, e, fx, "2027-01-04", werner), 7, 5, 210, 150)
}

// Story: betreuungsbedarf: Jeden dritten Tag und monatlich umgerechnet
// Story: betreuungsbedarf: Betreuung nach Bedarf
func TestEveryThirdDayAndMonthlyAreConverted(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	meier := demandClient(t, e, fx, "Meier", map[string]any{"pattern": "daily", "dailyKind": "every_n", "intervalDays": 3, "minutes": 60})
	becker := demandClient(t, e, fx, "Becker", map[string]any{"pattern": "monthly", "monthOrdinal": 1, "weekday": 1, "minutes": 120})
	kunde := demandClient(t, e, fx, "Bedarf", map[string]any{"pattern": "on_demand", "minutes": 60})

	wantCoverage(t, openEntry(t, e, fx, "2027-01-04", meier), 2.33, 0, 140, 0)
	wantCoverage(t, openEntry(t, e, fx, "2027-01-04", becker), 0.23, 0, 27.69, 0)
	if entry := openEntry(t, e, fx, "2027-01-04", kunde); entry != nil {
		t.Errorf("client with a demand on demand is on the open demand: %v", entry)
	}
}

// Story: betreuungsbedarf: Gleiches Muster deckt den Bedarf
func TestTheSamePatternCoversTheDemandAlsoAroundEaster(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	werner := demandClient(t, e, fx, "Müller", map[string]any{"pattern": "daily", "dailyKind": "workdays", "skipHolidays": true, "minutes": 30})
	openDemandSeries(t, e, fx, werner, "daily", "", "workdays", 0, false, 30)

	for _, week := range []string{"2027-03-22", "2027-03-29"} {
		if entry := openEntry(t, e, fx, week, werner); entry != nil {
			t.Errorf("week of %s: client is on the open demand: %v, want it covered (Ostermontag does not change the conversion)", week, entry)
		}
	}
}

// Story: betreuungsbedarf: 14-tägiger Bedarf zählt halb
func TestAnEveryThirdWeekSeriesCoversAnEveryThirdWeekDemand(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	client := demandClient(t, e, fx, "Lange", map[string]any{"visits": 2, "intervalWeeks": 3, "weekdays": []int{1, 4}, "minutes": 60})
	// One series with both weekdays every third week: two visits per three weeks, whatever the week.
	e.exec(t, `INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time, valid_from,
			pattern, weekdays, interval_weeks, anchor_week)
		VALUES ($1, $2, $3, $4, 1, '09:00', '10:00', '2026-01-05', 'weekly', '{1,4}', 3, '2026-01-05')`,
		fx.ID, client, fx.EmployeeID, fx.ServiceID)

	for _, week := range []string{"2027-01-04", "2027-01-11", "2027-01-18"} {
		if entry := openEntry(t, e, fx, week, client); entry != nil {
			t.Errorf("week of %s: client is on the open demand: %v, want 2/3 visits covered", week, entry)
		}
	}
}
