package api

import "testing"

// planDemand posts the choice of the office for the client's demand.
func planDemand(t *testing.T, e *itEnv, fx tenantFx, clientID string, want int, body map[string]any) map[string]any {
	t.Helper()
	body["employeeId"] = fx.EmployeeID
	body["serviceTypeId"] = fx.ServiceID
	return e.expect(t, want, "POST", "/api/v1/clients/"+clientID+"/care-demand/series", fx.Tokens["office"], body)
}

func storedSeries(t *testing.T, e *itEnv, fx tenantFx, clientID string) string {
	t.Helper()
	return e.scalar(t, `SELECT COALESCE(string_agg(pattern || '/' || COALESCE(weekdays::text, '-') || '/' || COALESCE(daily_kind, '-') || '/' ||
			COALESCE(interval_days::text, '-') || '/' || COALESCE(month_ordinal::text, '-') || '/' || interval_weeks || '/' ||
			skip_holidays || '/' || start_time || '-' || end_time, ' ' ORDER BY weekday), '')
		FROM assignments WHERE tenant_id=$1 AND client_id=$2`, fx.ID, clientID)
}

// Story: betreuungsbedarf: Täglichen Bedarf einplanen
func TestPlanningADailyDemandCreatesOneSeriesWithTheSamePattern(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	werner := demandClient(t, e, fx, "Müller", map[string]any{"pattern": "daily", "dailyKind": "workdays", "skipHolidays": true, "minutes": 30})

	out := planDemand(t, e, fx, werner, 201, map[string]any{"startTime": "08:00", "validFrom": "2027-01-04"})
	if items := out["items"].([]any); len(items) != 1 {
		t.Fatalf("series created = %d, want exactly one without asking for weekdays", len(items))
	}
	if got, want := storedSeries(t, e, fx, werner), "daily/-/workdays/-/-/1/true/08:00:00-08:30:00"; got != want {
		t.Errorf("series = %s, want %s", got, want)
	}
	if entry := openEntry(t, e, fx, "2027-01-04", werner); entry != nil {
		t.Errorf("client is still on the open demand: %v", entry)
	}
}

// Story: betreuungsbedarf: Täglichen Bedarf einplanen
func TestPlanningAMonthlyDemandCreatesOneSeries(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	becker := demandClient(t, e, fx, "Becker", map[string]any{"pattern": "monthly", "monthOrdinal": 1, "weekday": 1, "minutes": 120})

	planDemand(t, e, fx, becker, 201, map[string]any{"startTime": "10:00", "validFrom": "2027-01-04", "weekdays": []int{2}})
	if got, want := storedSeries(t, e, fx, becker), "monthly/-/-/-/1/1/false/10:00:00-12:00:00"; got != want {
		t.Errorf("series = %s, want %s (the chosen weekdays are not asked for)", got, want)
	}
}

// Story: betreuungsbedarf: Wunschtage sind vorausgewählt
func TestWishDaysComeWithTheOpenDemandAndNothingIsCreatedWithoutConfirmation(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	meier := demandClient(t, e, fx, "Meier", map[string]any{"visits": 2, "intervalWeeks": 1, "weekdays": []int{4, 1}, "minutes": 90})

	entry := openEntry(t, e, fx, "2027-01-04", meier)
	if entry == nil || entry["visits"] != float64(2) || len(entry["weekdays"].([]any)) != 2 || entry["weekdays"].([]any)[0] != 1.0 || entry["weekdays"].([]any)[1] != 4.0 {
		t.Fatalf("open demand entry = %v, want the wish days Mo and Do to preselect", entry)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM assignments WHERE tenant_id=$1 AND client_id=$2`, fx.ID, meier); n != "0" {
		t.Errorf("series before the confirmation = %s, want none", n)
	}
	planDemand(t, e, fx, meier, 201, map[string]any{"startTime": "10:00", "validFrom": "2027-01-04", "weekdays": []int{1, 4}})
	if n := e.scalar(t, `SELECT count(*)::text FROM assignments WHERE tenant_id=$1 AND client_id=$2`, fx.ID, meier); n != "2" {
		t.Errorf("series after the confirmation = %s, want 2", n)
	}
}

// Story: betreuungsbedarf: Zwei Wochentage einplanen
func TestPlanningAnEveryThirdWeekDemandCreatesOneSeriesPerWeekday(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	lange := demandClient(t, e, fx, "Lange", map[string]any{"visits": 2, "intervalWeeks": 3, "minutes": 60})
	planDemand(t, e, fx, lange, 201, map[string]any{"startTime": "10:00", "validFrom": "2027-01-04", "weekdays": []int{1, 4}, "anchorWeek": "2027-01-04"})
	if got, want := storedSeries(t, e, fx, lange), "weekly/{1}/-/-/-/3/false/10:00:00-11:00:00 weekly/{4}/-/-/-/3/false/10:00:00-11:00:00"; got != want {
		t.Errorf("series = %s, want one every-third-week series per weekday", got)
	}
}

// Story: betreuungsbedarf: Mehr Wochentage als Bedarf
func TestPlanningRefusesMoreWeekdaysThanTheDemandLacks(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	schneider := demandClient(t, e, fx, "Schneider", map[string]any{"visits": 1, "intervalWeeks": 3, "minutes": 60})

	out := planDemand(t, e, fx, schneider, 422, map[string]any{"startTime": "10:00", "validFrom": "2027-01-04", "weekdays": []int{1, 4}, "anchorWeek": "2027-01-04"})
	if out["error"] == nil {
		t.Errorf("answer = %v, want a German reason", out)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM assignments WHERE tenant_id=$1 AND client_id=$2`, fx.ID, schneider); n != "0" {
		t.Errorf("series after the refusal = %s, want none", n)
	}
}

// Story: betreuungsbedarf: Betreuung nach Bedarf
func TestPlanningRefusesADemandOnDemand(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	becker := demandClient(t, e, fx, "Becker", map[string]any{"pattern": "on_demand", "minutes": 60})
	planDemand(t, e, fx, becker, 422, map[string]any{"startTime": "10:00", "validFrom": "2027-01-04", "weekdays": []int{1}})
}
