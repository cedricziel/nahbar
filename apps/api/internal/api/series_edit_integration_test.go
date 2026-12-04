package api

import (
	"testing"
	"time"
)

// Saving a series regenerates its untouched planned visits only; a visit that
// was substituted, moved or started keeps its state, also when the series ends
// before it.
func TestSeriesEditKeepsIndividuallyChangedVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	monday := mondayOf(time.Now()).AddDate(0, 0, 7)
	week := func(n int) time.Time { return monday.AddDate(0, 0, 7*n) }
	day := func(n int) string { return week(n).Format("2006-01-02") }
	body := assignmentBody(fx, fx.EmployeeID, 1, "08:00", "09:00", map[string]any{"validFrom": monday.Format("2006-01-02")})
	series := e.expect(t, 201, "POST", "/api/v1/assignments", office, body)["id"].(string)
	visit := func(n int) string { return scheduleSlot(t, e, office, week(n), series)["visitId"].(string) }
	substituted, moved, started := visit(0), visit(1), visit(2)

	substitute := e.addEmployee(t, fx.ID, "Team A")
	e.expect(t, 200, "POST", "/api/v1/visits/"+substituted+"/substitute", office, map[string]string{"employeeId": substitute})
	e.expect(t, 200, "PUT", "/api/v1/visits/"+moved+"/reschedule", office,
		map[string]any{"date": week(1).AddDate(0, 0, 3).Format("2006-01-02"), "startTime": "10:00", "endTime": "11:00"})
	e.exec(t, `UPDATE visits SET actual_start=planned_start WHERE id=$1`, started)

	kept := func(t *testing.T) {
		t.Helper()
		if got := e.scalar(t, `SELECT employee_id::text FROM visits WHERE id=$1`, substituted); got != substitute {
			t.Errorf("substituted visit now with %s, want %s", got, substitute)
		}
		if got := e.scalar(t, `SELECT to_char(planned_start,'HH24:MI') || ' ' || rescheduled_from::text FROM visits WHERE id=$1`, moved); got != "10:00 "+day(1) {
			t.Errorf("moved visit = %s", got)
		}
		if got := e.scalar(t, `SELECT (actual_start IS NOT NULL)::text FROM visits WHERE id=$1`, started); got != "true" {
			t.Errorf("started visit lost its check-in: %s", got)
		}
		if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE assignment_id=$1 AND planned_start::date < $2::date`, series, day(3)); got != "3" {
			t.Errorf("visits in the first three weeks: %s, want 3", got)
		}
	}

	t.Run("a new time regenerates only untouched visits", func(t *testing.T) {
		body["startTime"], body["endTime"] = "08:30", "09:30"
		e.expect(t, 200, "PUT", "/api/v1/assignments/"+series, office, body)
		kept(t)
		if slot := scheduleSlot(t, e, office, week(0), series); slot["visitId"] != substituted || slot["employeeId"] != substitute {
			t.Errorf("week slot of the substituted visit = %v", slot)
		}
		if got := e.scalar(t, `SELECT COALESCE(string_agg(to_char(planned_start,'HH24:MI'), ','), '') FROM visits WHERE assignment_id=$1 AND planned_start::date=$2::date`,
			series, day(3)); got != "08:30" {
			t.Errorf("untouched visit starts at %s, want 08:30", got)
		}
	})

	t.Run("a new weekday leaves weeks with a kept visit alone", func(t *testing.T) {
		body["weekday"] = 4
		e.expect(t, 200, "PUT", "/api/v1/assignments/"+series, office, body)
		kept(t)
		if slot := scheduleSlot(t, e, office, week(0), series); slot["visitId"] != substituted || slot["weekday"] != 1.0 {
			t.Errorf("week slot of the substituted visit = %v", slot)
		}
	})

	t.Run("ending the series keeps the changed visits after its end", func(t *testing.T) {
		body["validTo"] = monday.Format("2006-01-02")
		e.expect(t, 200, "PUT", "/api/v1/assignments/"+series, office, body)
		kept(t)
		if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE assignment_id=$1 AND planned_start::date >= $2::date`, series, day(3)); got != "0" {
			t.Errorf("untouched visits after the new end: %s, want 0", got)
		}
	})
}

// After an exit the series ends on the exit day and its later visits wait for a
// substitute; saving the series again must not remove them.
func TestSeriesEditAfterExitKeepsVisitsNeedingSubstitute(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	exit := time.Now().AddDate(0, 0, 10).Format("2006-01-02")
	body := assignmentBody(fx, fx.EmployeeID, 1, "09:00", "10:00", nil)
	series := e.expect(t, 201, "POST", "/api/v1/assignments", office, body)["id"].(string)
	afterExit := func() string {
		return e.scalar(t, `SELECT count(*)::text FROM visits WHERE assignment_id=$1 AND status='planned' AND `+afterExitSQL("planned_start", "$2::date"), series, exit)
	}
	want := afterExit()
	if want == "0" {
		t.Fatal("fixture has no planned visits after the exit")
	}

	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, map[string]any{"exitDate": exit})
	body["validTo"], body["notes"] = exit, "Schlüssel beim Nachbarn"
	e.expect(t, 200, "PUT", "/api/v1/assignments/"+series, office, body)

	if got := afterExit(); got != want {
		t.Errorf("planned visits after the exit: %s, want %s", got, want)
	}
}
