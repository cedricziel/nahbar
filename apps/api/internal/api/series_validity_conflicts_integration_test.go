package api

import (
	"strings"
	"testing"
)

// A one-day series on the last day of a month stays out of the way of a weekly
// series of the same weekday and time that starts after it, and the other way
// round. The overlap check once looked at weekday and time only, so a carer
// with a visit on the last Monday of a month was refused for every Monday
// series, whenever it started; the double-staffing journey failed on exactly
// such a fixture day. The dates are fixed: the check must not depend on today.
func TestSeriesOverlapOnlyOnDaysTheValiditiesShare(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	sandra := e.addEmployee(t, fx.ID, "Team A")

	// Monday, 31 December 2029: the last day of the month and of the year.
	if status, out := seriesOf(t, e, fx, fx.ClientID, sandra, "10:00", "12:00", "2029-12-31",
		map[string]any{"pattern": "weekly", "weekdays": []int{1}, "validTo": "2029-12-31"}); status != 201 {
		t.Fatalf("one-day series on the last day of the month: status %d, %v", status, out)
	}

	later := map[string]any{"pattern": "weekly", "weekdays": []int{1}}
	if status, out := seriesOf(t, e, fx, e.addClient(t, fx), sandra, "10:00", "12:00", "2030-01-07", later); status != 201 {
		t.Fatalf("Monday series from the Monday after: status %d, %v, want no conflict", status, out)
	}
	if status, out := seriesOf(t, e, fx, e.addClient(t, fx), sandra, "10:00", "12:00", "2029-12-24",
		map[string]any{"pattern": "weekly", "weekdays": []int{1}, "validTo": "2029-12-30"}); status != 201 {
		t.Fatalf("Monday series that ends the day before: status %d, %v, want no conflict", status, out)
	}

	status, out := seriesOf(t, e, fx, e.addClient(t, fx), sandra, "11:00", "13:00", "2029-12-31", later)
	if status != 409 || !strings.HasPrefix(out["error"].(string), overlapConflict) || !strings.Contains(out["error"].(string), "Montag, 31. Dezember 2029") {
		t.Fatalf("Monday series from the last day of the month: status %d, %v, want the conflict naming Montag, 31. Dezember 2029", status, out)
	}
}
