package api

import (
	"testing"
	"time"
)

// visitsSeenBy lists the visits the token's owner sees from week 0 on, as
// "day" strings of the client.
func visitsSeenBy(t *testing.T, e *itEnv, token string, w rhythmWeeks, client string) []string {
	t.Helper()
	out := e.expect(t, 200, "GET", "/api/v1/visits?from="+w.day(0)+"&to="+w.day(40)+"&clientId="+client, token, nil)
	var days []string
	for _, raw := range out["items"].([]any) {
		v := raw.(map[string]any)
		days = append(days, v["plannedStart"].(string)[:10])
	}
	return days
}

// Story: vierzehntaegige-serien: Plan mit 14-tägiger Serie veröffentlichen
func TestPublishingShowsTheVisitsOfAFourteenDaySeriesWeekByWeek(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, field := fx.Tokens["office"], fx.Tokens["field"]
	w := rhythmWeeks{mondayOf(time.Now()).AddDate(0, 0, 7)}

	tuesdaySeries(t, e, fx, w, map[string]any{"intervalWeeks": 2})
	publish := func(week int) {
		e.expect(t, 200, "POST", "/api/v1/schedule/publish", office, map[string]string{"weekStart": w.day(7 * week)})
	}
	if seen := visitsSeenBy(t, e, field, w, fx.ClientID); len(seen) != 0 {
		t.Fatalf("before publishing Petra sees %v, want nothing", seen)
	}
	publish(0)
	if seen := visitsSeenBy(t, e, field, w, fx.ClientID); !sameList(seen, []string{w.day(1)}) {
		t.Fatalf("after publishing week 0 Petra sees %v, want %s", seen, w.day(1))
	}
	publish(1)
	if seen := visitsSeenBy(t, e, field, w, fx.ClientID); !sameList(seen, []string{w.day(1)}) {
		t.Fatalf("after publishing the free week 1 Petra sees %v, want no further visit", seen)
	}
	publish(2)
	if seen := visitsSeenBy(t, e, field, w, fx.ClientID); !sameList(seen, []string{w.day(1), w.day(15)}) {
		t.Fatalf("after publishing week 2 Petra sees %v, want %s and %s", seen, w.day(1), w.day(15))
	}
}

// Story: vierzehntaegige-serien: Vertretung für einen 14-tägigen Besuch
func TestSubstitutingOneVisitOfAFourteenDaySeriesLeavesTheNext(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	w := newRhythmWeeks()
	other := e.addEmployee(t, fx.ID, "Team A")

	tuesdaySeries(t, e, fx, w, map[string]any{"intervalWeeks": 2})
	e.expect(t, 201, "POST", "/api/v1/absences", office, map[string]any{
		"employeeId": fx.EmployeeID, "type": "sick", "startDate": w.day(15), "endDate": w.day(15)})
	visit := func(day int) string {
		return e.scalar(t, `SELECT id::text FROM visits WHERE client_id=$1 AND planned_start::date=$2::date`, fx.ClientID, w.day(day))
	}
	affected := e.expect(t, 200, "GET", "/api/v1/absences/"+e.scalar(t, `SELECT id::text FROM absences WHERE employee_id=$1`, fx.EmployeeID)+"/affected-visits", office, nil)
	if items := affected["items"].([]any); len(items) != 1 || items[0].(map[string]any)["id"] != visit(15) {
		t.Fatalf("affected visits = %v, want only the visit on %s", affected["items"], w.day(15))
	}

	var suggested string
	for _, raw := range e.expect(t, 200, "GET", "/api/v1/visits/"+visit(15)+"/substitute-suggestions", office, nil)["items"].([]any) {
		if id := raw.(map[string]any)["employeeId"].(string); id == other {
			suggested = id
		}
	}
	if suggested == "" {
		t.Fatalf("the colleague is missing from the suggestions")
	}
	e.expect(t, 200, "POST", "/api/v1/visits/"+visit(15)+"/substitute", office, map[string]string{"employeeId": suggested})

	for day, want := range map[int]string{1: fx.EmployeeID, 15: other, 29: fx.EmployeeID} {
		if got := e.scalar(t, `SELECT employee_id::text FROM visits WHERE id=$1`, visit(day)); got != want {
			t.Errorf("visit on %s belongs to %s, want %s", w.day(day), got, want)
		}
	}
}

// Visits of a 14-day series are cancelled one by one and stay cancelled when
// the series is saved; a client's absence suspends only the visits inside it.
func TestCancellationsAndClientAbsencesWorkOnFourteenDayVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	w := newRhythmWeeks()

	series := tuesdaySeries(t, e, fx, w, map[string]any{"intervalWeeks": 2})
	visit := func(day int) string {
		return e.scalar(t, `SELECT id::text FROM visits WHERE client_id=$1 AND planned_start::date=$2::date`, fx.ClientID, w.day(day))
	}
	state := func(day int) string {
		return e.scalar(t, `SELECT status FROM visits WHERE id=$1`, visit(day))
	}

	e.expect(t, 200, "POST", "/api/v1/visits/"+visit(15)+"/cancel", office, map[string]any{"status": "missed", "reason": "Kunde krank"})
	e.expect(t, 200, "PUT", "/api/v1/assignments/"+series["id"].(string), office,
		assignmentBody(fx, fx.EmployeeID, 2, "09:00", "12:00", map[string]any{"validFrom": w.day(0)}))
	if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE client_id=$1 AND planned_start::date=$2::date`, fx.ClientID, w.day(15)); got != "1" || state(15) != "missed" {
		t.Fatalf("cancelled visit after saving the series: %s visits, status %s, want one that stays missed", got, state(15))
	}

	got := e.expect(t, 201, "POST", "/api/v1/clients/"+fx.ClientID+"/absences", office,
		map[string]any{"startDate": w.day(26), "endDate": w.day(30), "reason": "urlaub"})
	if got["suspendedCount"] != 1.0 || state(29) != "cancelled" || state(1) == "cancelled" {
		t.Fatalf("client absence: %v, visit on %s is %s, want only that one suspended", got, w.day(29), state(29))
	}
}
