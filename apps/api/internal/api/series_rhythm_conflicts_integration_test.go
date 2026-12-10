package api

import (
	"strings"
	"testing"
)

// seriesFor books a Tuesday series for the client with the employee.
func seriesFor(t *testing.T, e *itEnv, fx tenantFx, w rhythmWeeks, client, employee, start, end string, extra map[string]any) (int, map[string]any) {
	t.Helper()
	body := assignmentBody(fx, employee, 2, start, end, withExtra(map[string]any{"validFrom": w.day(0)}, extra))
	body["clientId"] = client
	return e.call(t, "POST", "/api/v1/assignments", fx.Tokens["office"], body)
}

const overlapConflict = "Mitarbeiter:in hat bereits einen überschneidenden Einsatz"

// Story: vierzehntaegige-serien: Abwechselnde Serien ohne Doppelbelegung
// Story: vierzehntaegige-serien: Doppelbelegung in derselben Woche
func TestFourteenDaySeriesOverlapOnlyInTheSameWeeks(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	w := newRhythmWeeks()
	second := e.addClient(t, fx)

	tuesdaySeries(t, e, fx, w, map[string]any{"intervalWeeks": 2, "anchorWeek": w.day(0)})

	if status, out := seriesFor(t, e, fx, w, second, fx.EmployeeID, "09:00", "11:00",
		map[string]any{"intervalWeeks": 2, "anchorWeek": w.day(7)}); status != 201 {
		t.Fatalf("alternating weeks: status %d, %v, want the series saved without conflict", status, out)
	}

	third := e.addClient(t, fx)
	for name, extra := range map[string]map[string]any{
		"same start week":            {"intervalWeeks": 2, "anchorWeek": w.day(0)},
		"start week two weeks later": {"intervalWeeks": 2, "anchorWeek": w.day(14)},
		"weekly series":              nil,
	} {
		status, out := seriesFor(t, e, fx, w, third, fx.EmployeeID, "09:00", "11:00", extra)
		if status != 409 || !strings.HasPrefix(out["error"].(string), overlapConflict) {
			t.Errorf("%s: status %d, %v, want the conflict %q", name, status, out, overlapConflict)
		}
	}
}

// Story: vierzehntaegige-serien: Urlaub in der freien Woche
func TestFourteenDaySeriesIgnoresAbsencesInItsFreeWeek(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	w := newRhythmWeeks()
	petra := e.addEmployee(t, fx.ID, "Team A")
	e.expect(t, 201, "POST", "/api/v1/absences", fx.Tokens["office"], map[string]any{
		"employeeId": petra, "type": "sick", "startDate": w.day(7), "endDate": w.day(11)})

	if status, out := seriesFor(t, e, fx, w, fx.ClientID, petra, "09:00", "12:00", map[string]any{"intervalWeeks": 2, "anchorWeek": w.day(0)}); status != 201 {
		t.Fatalf("series that skips the absence week: status %d, %v, want no conflict", status, out)
	}
	status, out := seriesFor(t, e, fx, w, e.addClient(t, fx), petra, "13:00", "14:00", map[string]any{"intervalWeeks": 2, "anchorWeek": w.day(7)})
	if status != 409 || !strings.Contains(out["error"].(string), "abwesend") {
		t.Fatalf("series that runs in the absence week: status %d, %v, want an absence conflict", status, out)
	}
}

// The weekly-hours warning counts a 14-day series only in the weeks it runs,
// and judges a new one in the first week it runs.
func TestFourteenDaySeriesCountsForWeeklyHoursOnlyInItsWeeks(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	w := newRhythmWeeks()
	// This week is week 1: the existing series (15 h, start week 0) does not run in it.
	status, out := e.call(t, "POST", "/api/v1/assignments", fx.Tokens["office"],
		assignmentBody(fx, fx.EmployeeID, 3, "08:00", "23:00", map[string]any{"validFrom": w.day(0), "intervalWeeks": 2, "anchorWeek": w.day(0)}))
	if status != 201 {
		t.Fatalf("existing series: status %d, %v", status, out)
	}
	book := func(anchor int) []string {
		body := assignmentBody(fx, fx.EmployeeID, 4, "08:00", "18:00",
			map[string]any{"validFrom": w.day(0), "intervalWeeks": 2, "anchorWeek": w.day(anchor)})
		return stringsOf(t, e.expect(t, 201, "POST", "/api/v1/assignments", fx.Tokens["office"], body), "warnings")
	}
	if warnings := book(7); len(warnings) != 0 {
		t.Errorf("a series in the other weeks (10 h of 20 h): warnings %v, want none", warnings)
	}
	if warnings := book(0); !anyContains(warnings, "25 h geplant bei 20 h Vertrag") {
		t.Errorf("a series in the same weeks (25 h of 20 h): warnings %v, want the overrun", warnings)
	}
}
