package api

import "testing"

// A series plans the visits of the 14 days before the time the request is
// judged at, and the 28 days after it. Under TEST_CLOCK that time is the one
// in X-Test-Now, so a test can plan a day in the past without waiting for the
// calendar. The dates are fixed: the window must not depend on today.
func TestSeriesPlansVisitsAroundTheRequestClock(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	visitsOn := func(day string) int {
		t.Helper()
		items, _ := e.expect(t, 200, "GET", "/api/v1/visits?clientId="+fx.ClientID+"&date="+day, office, nil)["items"].([]any)
		return len(items)
	}
	oneDay := func(weekday int, day, start, end string) {
		t.Helper()
		e.expect(t, 201, "POST", "/api/v1/assignments", office,
			assignmentBody(fx, fx.EmployeeID, weekday, start, end, map[string]any{"validFrom": day, "validTo": day}))
	}

	// Without the clock the wall clock decides: 2024 is far outside the 14 days back.
	oneDay(1, "2024-03-04", "08:00", "09:00")
	if got := visitsOn("2024-03-04"); got != 0 {
		t.Fatalf("visits on 2024-03-04 planned at the wall clock = %d, want none: the day is long past", got)
	}

	e.at("2024-03-05T12:00:00Z")
	oneDay(2, "2024-03-05", "10:00", "11:00")
	oneDay(1, "2024-03-04", "10:00", "11:00")
	oneDay(3, "2024-03-20", "10:00", "11:00")
	oneDay(1, "2024-02-19", "10:00", "11:00")
	for day, want := range map[string]int{"2024-03-05": 1, "2024-03-04": 1, "2024-03-20": 1, "2024-02-19": 0} {
		if got := visitsOn(day); got != want {
			t.Errorf("visits on %s planned at 2024-03-05 = %d, want %d", day, got, want)
		}
	}
}
