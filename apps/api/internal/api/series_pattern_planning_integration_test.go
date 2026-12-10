package api

import (
	"strings"
	"testing"
	"time"

	"matthias/api/internal/holidays"
)

// seriesOf books a series for the client with the employee from validFrom.
func seriesOf(t *testing.T, e *itEnv, fx tenantFx, client, employee, start, end, validFrom string, fields map[string]any) (int, map[string]any) {
	t.Helper()
	body := assignmentBody(fx, employee, 0, start, end, withExtra(map[string]any{"validFrom": validFrom}, fields))
	body["clientId"] = client
	return e.call(t, "POST", "/api/v1/assignments", fx.Tokens["office"], body)
}

// Story: planungsrhythmus: Konflikt am gemeinsamen Tag
func TestPatternSeriesConflictsOnTheFirstCommonDay(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	petra := e.addEmployee(t, fx.ID, "Team A")

	if status, out := seriesOf(t, e, fx, fx.ClientID, petra, "10:00", "11:00", "2027-01-04", map[string]any{"pattern": "weekly", "weekdays": []int{1}}); status != 201 {
		t.Fatalf("existing Monday series: status %d, %v", status, out)
	}
	status, out := seriesOf(t, e, fx, e.addClient(t, fx), petra, "10:00", "11:00", "2027-01-04", map[string]any{"pattern": "daily", "dailyKind": "every_n", "intervalDays": 3})
	if status != 409 || !strings.HasPrefix(out["error"].(string), overlapConflict) || !strings.Contains(out["error"].(string), "Montag, 4. Januar 2027") {
		t.Fatalf("every 3rd day over a Monday series: status %d, %v, want the conflict naming Montag, 4. Januar 2027", status, out)
	}
	// Starting on the 5th, the days 5, 8, 11 (a Monday) … meet the Monday series on the 11th.
	status, out = seriesOf(t, e, fx, e.addClient(t, fx), petra, "10:00", "11:00", "2027-01-05", map[string]any{"pattern": "daily", "dailyKind": "every_n", "intervalDays": 3})
	if status != 409 || !strings.Contains(out["error"].(string), "Montag, 11. Januar 2027") {
		t.Fatalf("every 3rd day from the 5th: status %d, %v, want the first common day Montag, 11. Januar 2027", status, out)
	}
	// Tuesdays and Thursdays never meet a Monday series.
	if status, out := seriesOf(t, e, fx, e.addClient(t, fx), petra, "10:00", "11:00", "2027-01-04", map[string]any{"pattern": "weekly", "weekdays": []int{2, 4}}); status != 201 {
		t.Fatalf("Tuesday and Thursday: status %d, %v, want no conflict", status, out)
	}
}

// Story: planungsrhythmus: Abwechselnde Wochen ohne Konflikt
func TestPatternSeriesInAlternatingWeeksDoNotConflict(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	petra := e.addEmployee(t, fx.ID, "Team A")
	wednesday := func(client string, interval int, start string) (int, map[string]any) {
		return seriesOf(t, e, fx, client, petra, "09:00", "11:00", "2027-01-04",
			map[string]any{"pattern": "weekly", "weekdays": []int{3}, "intervalWeeks": interval, "anchorWeek": start})
	}

	if status, out := wednesday(fx.ClientID, 2, "2027-01-04"); status != 201 {
		t.Fatalf("every 2nd week: status %d, %v", status, out)
	}
	if status, out := wednesday(e.addClient(t, fx), 4, "2027-01-11"); status != 201 {
		t.Fatalf("every 4th week from the other week: status %d, %v, want the series saved without conflict", status, out)
	}
	// Every 4th week from 18 January runs in weeks 2, 6, … counted from 4 January: the same weeks as the 2nd-week series.
	if status, out := wednesday(e.addClient(t, fx), 4, "2027-01-18"); status != 409 || !strings.HasPrefix(out["error"].(string), overlapConflict) {
		t.Fatalf("every 4th week in a shared week: status %d, %v, want a conflict", status, out)
	}
	// Every 3rd week from 4 and from 18 January never share a week (weeks 0, 3, … and 2, 5, …).
	other := e.addEmployee(t, fx.ID, "Team A")
	if status, out := seriesOf(t, e, fx, fx.ClientID, other, "09:00", "11:00", "2027-01-04",
		map[string]any{"pattern": "weekly", "weekdays": []int{3}, "intervalWeeks": 3, "anchorWeek": "2027-01-04"}); status != 201 {
		t.Fatalf("every 3rd week: status %d, %v", status, out)
	}
	if status, out := seriesOf(t, e, fx, e.addClient(t, fx), other, "09:00", "11:00", "2027-01-04",
		map[string]any{"pattern": "weekly", "weekdays": []int{3}, "intervalWeeks": 3, "anchorWeek": "2027-01-18"}); status != 201 {
		t.Fatalf("every 3rd week from two weeks later: status %d, %v, want no conflict: weeks 0, 3, … and 2, 5, … never meet", status, out)
	}
}

// Story: planungsrhythmus: Urlaub nur an Tagen der Serie
func TestPatternSeriesOnlyConflictsWithAbsencesOnItsDays(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	petra := e.addEmployee(t, fx.ID, "Team A")
	e.expect(t, 201, "POST", "/api/v1/absences", fx.Tokens["office"], map[string]any{
		"employeeId": petra, "type": "vacation", "startDate": "2027-01-06", "endDate": "2027-01-08"})

	if status, out := seriesOf(t, e, fx, fx.ClientID, petra, "14:00", "16:00", "2027-01-01", map[string]any{"pattern": "monthly", "weekday": 1, "monthOrdinal": 1}); status != 201 {
		t.Fatalf("first Monday of the month: status %d, %v, want no absence conflict: 4 January lies before the leave", status, out)
	}
	status, out := seriesOf(t, e, fx, e.addClient(t, fx), petra, "17:00", "18:00", "2027-01-04", map[string]any{"pattern": "weekly", "weekdays": []int{5}})
	if status != 409 || !anyContains(stringsOf(t, out, "conflicts"), "abwesend") {
		t.Fatalf("a Friday series over the leave: status %d, %v, want an absence conflict", status, out)
	}
}

// nextWeekdayHoliday finds the first public holiday on a Monday to Friday at
// least three weeks ahead, and returns the Monday of its week and its weekday.
func nextWeekdayHoliday(t *testing.T) (monday time.Time, weekday int) {
	t.Helper()
	from := truncateDay(time.Now()).AddDate(0, 0, 21)
	for d := from; d.Before(from.AddDate(1, 0, 0)); d = d.AddDate(0, 0, 1) {
		if isoWeekday(d) <= 5 && holidays.IsNRW(d) {
			return mondayOf(d), isoWeekday(d)
		}
	}
	t.Fatal("no holiday in the next year")
	return
}

// Story: planungsrhythmus: Wochenstunden mit Werktagsmuster
func TestWeeklyHoursCountOnlyTheDaysOfAPattern(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	petra := e.addEmployee(t, fx.ID, "Team A")
	e.exec(t, `UPDATE employees SET weekly_hours=14 WHERE id=$1`, petra)
	monday, holiday := nextWeekdayHoliday(t)
	from := monday.Format("2006-01-02")

	// Four hours: five workdays of an hour, minus the holiday.
	if status, out := seriesOf(t, e, fx, fx.ClientID, petra, "18:00", "19:00", from, map[string]any{"pattern": "daily", "dailyKind": "workdays", "skipHolidays": true}); status != 201 {
		t.Fatalf("workdays without holidays: status %d, %v", status, out)
	}
	// Eleven more hours on a day that is no holiday: 15 h of 14 h, where counting the holiday would give 16 h.
	day := holiday%5 + 1
	status, out := seriesOf(t, e, fx, e.addClient(t, fx), petra, "06:00", "17:00", from, map[string]any{"pattern": "weekly", "weekdays": []int{day}})
	if status != 201 || !anyContains(stringsOf(t, out, "warnings"), "15 h geplant bei 14 h Vertrag") {
		t.Fatalf("second series: status %d, warnings %v, want 15 h of 14 h (the holiday has no visit)", status, out["warnings"])
	}
}

// Story: planungsrhythmus: Doppelbesetzung mit täglichem Muster
func TestDoubleStaffingSharesADailyPattern(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	sandra := e.addEmployee(t, fx.ID, "Team A")
	w := newRhythmWeeks()

	out := e.expect(t, 201, "POST", "/api/v1/assignments", fx.Tokens["office"], assignmentBody(fx, fx.EmployeeID, 0, "08:00", "09:00",
		map[string]any{"validFrom": w.day(0), "pattern": "daily", "dailyKind": "workdays", "secondEmployeeId": sandra}))
	items := out["assignments"].([]any)
	if len(items) != 2 {
		t.Fatalf("double staffing = %v, want two series", out)
	}
	for _, carer := range []string{fx.EmployeeID, sandra} {
		var got []string
		for _, line := range strings.Split(e.scalar(t, `SELECT string_agg(to_char(planned_start, 'YYYY-MM-DD'), ',' ORDER BY planned_start) FROM visits WHERE employee_id=$1 AND status <> 'cancelled'`, carer), ",") {
			got = append(got, line)
		}
		for _, d := range got {
			parsed, _ := time.ParseInLocation("2006-01-02", d, time.Local)
			if isoWeekday(parsed) > 5 {
				t.Errorf("carer %s has a visit on %s, a weekend day", carer, d)
			}
		}
		if len(got) < 15 {
			t.Errorf("carer %s has %d visits, want one on every workday in reach", carer, len(got))
		}
	}
	first := items[0].(map[string]any)
	e.expect(t, 200, "PUT", "/api/v1/assignments/"+first["id"].(string), fx.Tokens["office"], assignmentBody(fx, fx.EmployeeID, 0, "08:00", "09:00",
		map[string]any{"validFrom": w.day(0), "pattern": "weekly", "weekdays": []int{1, 3, 5}}))
	if got := e.scalar(t, `SELECT string_agg(pattern || weekdays::text, ',' ORDER BY employee_id) FROM assignments WHERE tenant_id=$1`, fx.ID); strings.Count(got, "weekly{1,3,5}") != 2 {
		t.Fatalf("patterns after the change = %s, want both series weekly on Mo, Mi, Fr", got)
	}
}

// Story: planungsrhythmus: Vertretung eines Besuchs im Muster
func TestSubstitutingOneVisitOfAMultiDaySeriesLeavesTheOthers(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	w := newRhythmWeeks()
	other := e.addEmployee(t, fx.ID, "Team A")

	patternSeries(t, e, fx, w, 201, map[string]any{"pattern": "weekly", "weekdays": []int{1, 4}})
	visit := func(day int) string {
		return e.scalar(t, `SELECT id::text FROM visits WHERE client_id=$1 AND planned_start::date=$2::date`, fx.ClientID, w.day(day))
	}
	e.expect(t, 201, "POST", "/api/v1/absences", office, map[string]any{
		"employeeId": fx.EmployeeID, "type": "sick", "startDate": w.day(17), "endDate": w.day(17)})
	e.expect(t, 200, "POST", "/api/v1/visits/"+visit(17)+"/substitute", office, map[string]string{"employeeId": other})

	for day, want := range map[int]string{14: fx.EmployeeID, 17: other, 21: fx.EmployeeID} {
		if got := e.scalar(t, `SELECT employee_id::text FROM visits WHERE id=$1`, visit(day)); got != want {
			t.Errorf("visit on %s belongs to %s, want %s", w.day(day), got, want)
		}
	}
}

// Story: planungsrhythmus: Von Werktagen auf drei Tage umstellen
func TestSplittingAWorkdaySeriesToThreeWeekdays(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	w := newRhythmWeeks()

	old := patternSeries(t, e, fx, w, 201, map[string]any{"pattern": "daily", "dailyKind": "workdays"})["id"].(string)
	visitOn := func(day int) string {
		return e.scalar(t, `SELECT COALESCE(string_agg(id::text, ','), '') FROM visits WHERE client_id=$1 AND planned_start::date=$2::date AND status <> 'cancelled'`, fx.ClientID, w.day(day))
	}
	// The Tuesday of week 2 was moved by hand one hour later.
	e.exec(t, `UPDATE visits SET planned_start=planned_start + interval '1 hour', planned_end=planned_end + interval '1 hour', rescheduled_from=$2::date
		WHERE client_id=$1 AND planned_start::date=$2::date`, fx.ClientID, w.day(15))
	moved, before := visitOn(15), visitOn(8)

	next := e.expect(t, 201, "POST", "/api/v1/assignments/"+old+"/split", office, map[string]any{
		"from": w.day(14), "pattern": "weekly", "weekdays": []int{1, 3, 5}})
	if next["pattern"] != "weekly" || !sameList(stringsOfInts(intsOf(next["weekdays"])), []string{"1", "3", "5"}) || next["validFrom"] != w.day(14) {
		t.Fatalf("new part = %v, want weekly Mo, Mi, Fr from %s", next, w.day(14))
	}
	for day, want := range map[int]bool{14: true, 15: true, 16: true, 17: false, 18: true, 21: true, 22: false} {
		if got := visitOn(day) != ""; got != want {
			t.Errorf("visit on %s: %v, want %v (Tuesday %s was moved by hand and stays)", w.day(day), got, want, w.day(15))
		}
	}
	if visitOn(15) != moved || visitOn(8) != before {
		t.Errorf("the moved visit or the visits before the split changed: %s/%s, %s/%s", visitOn(15), moved, visitOn(8), before)
	}
	if got := e.scalar(t, `SELECT pattern || '/' || valid_to::text FROM assignments WHERE id=$1`, old); got != "daily/"+w.day(13) {
		t.Errorf("old part = %s, want daily until %s", got, w.day(13))
	}
}

// A split keeps the pattern the change does not touch; every Nth day counts
// from the day of the change.
func TestSplittingAnEveryNthDaySeriesCountsFromTheNewStart(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	w := newRhythmWeeks()

	old := patternSeries(t, e, fx, w, 201, map[string]any{"pattern": "daily", "dailyKind": "every_n", "intervalDays": 3, "skipHolidays": true})["id"].(string)
	next := e.expect(t, 201, "POST", "/api/v1/assignments/"+old+"/split", fx.Tokens["office"], map[string]any{"from": w.day(14), "notes": "neu"})
	if next["pattern"] != "daily" || next["dailyKind"] != "every_n" || next["intervalDays"] != 3.0 || next["skipHolidays"] != true {
		t.Fatalf("new part = %v, want the pattern kept", next)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE client_id=$1 AND planned_start::date=$2::date AND status <> 'cancelled'`, fx.ClientID, w.day(17)); got != "1" && !holidays.IsNRW(w.monday.AddDate(0, 0, 17)) {
		t.Errorf("visit on %s (3 days after the split): %s, want one", w.day(17), got)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE client_id=$1 AND planned_start::date=$2::date AND status <> 'cancelled'`, fx.ClientID, w.day(15)); got != "0" {
		t.Errorf("visit on %s: %s, want none: the count restarts on %s", w.day(15), got, w.day(14))
	}
}
