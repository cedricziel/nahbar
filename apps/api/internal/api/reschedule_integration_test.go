package api

import (
	"testing"
	"time"
)

// rescheduleFixture plans one Wednesday series 08:00-09:00 in next week and
// returns that week's Monday, the series and its visit.
func rescheduleFixture(t *testing.T, e *itEnv, fx tenantFx, employeeID string) (monday time.Time, assignmentID, visitID string) {
	t.Helper()
	monday = mondayOf(time.Now()).AddDate(0, 0, 7)
	out := e.expect(t, 201, "POST", "/api/v1/assignments", fx.Tokens["office"], assignmentBody(fx, employeeID, 3, "08:00", "09:00",
		map[string]any{"validFrom": monday.Format("2006-01-02")}))
	assignmentID = out["id"].(string)
	visitID = scheduleSlot(t, e, fx.Tokens["office"], monday, assignmentID)["visitId"].(string)
	return monday, assignmentID, visitID
}

func scheduleSlot(t *testing.T, e *itEnv, token string, monday time.Time, assignmentID string) map[string]any {
	t.Helper()
	out := e.expect(t, 200, "GET", "/api/v1/schedule?weekStart="+monday.Format("2006-01-02"), token, nil)
	for _, a := range out["assignments"].([]any) {
		if slot := a.(map[string]any); slot["id"] == assignmentID {
			return slot
		}
	}
	t.Fatalf("assignment %s missing from the schedule", assignmentID)
	return nil
}

// Story: dienstplanung: Einzelnen Termin verschieben
func TestRescheduleVisit(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	monday, assignmentID, visitID := rescheduleFixture(t, e, fx, fx.EmployeeID)
	path := "/api/v1/visits/" + visitID + "/reschedule"
	day := func(offset int) string { return monday.AddDate(0, 0, offset).Format("2006-01-02") }

	t.Run("moves one visit and keeps the draft state", func(t *testing.T) {
		out := e.expect(t, 200, "PUT", path, office, map[string]any{"date": day(3), "startTime": "10:00", "endTime": "11:30"})
		if w := stringsOf(t, out, "warnings"); len(w) != 0 {
			t.Fatalf("warnings: %v", w)
		}
		slot := scheduleSlot(t, e, office, monday, assignmentID)
		if slot["weekday"] != 4.0 || slot["startTime"] != "10:00" || slot["endTime"] != "11:30" || slot["publishState"] != "draft" {
			t.Fatalf("slot after move: %v", slot)
		}
		if slot["visitId"] != visitID {
			t.Fatalf("visit replaced: %v", slot["visitId"])
		}
	})

	t.Run("the series itself stays untouched", func(t *testing.T) {
		list := e.expect(t, 200, "GET", "/api/v1/assignments", office, nil)["items"].([]any)
		for _, a := range list {
			if s := a.(map[string]any); s["id"] == assignmentID && (s["weekday"] != 3.0 || s["startTime"] != "08:00") {
				t.Fatalf("series changed: %v", s)
			}
		}
		next := scheduleSlot(t, e, office, monday.AddDate(0, 0, 7), assignmentID)
		if next["weekday"] != 3.0 || next["startTime"] != "08:00" {
			t.Fatalf("following week moved too: %v", next)
		}
	})

	t.Run("a published visit is flagged changed", func(t *testing.T) {
		e.expect(t, 200, "POST", "/api/v1/schedule/publish", office, map[string]any{"weekStart": day(0)})
		e.expect(t, 200, "PUT", path, office, map[string]any{"date": day(4), "startTime": "09:00", "endTime": "10:00"})
		if got := scheduleSlot(t, e, office, monday, assignmentID)["publishState"]; got != "changed" {
			t.Fatalf("publish state: %v", got)
		}
		again := e.expect(t, 200, "POST", "/api/v1/schedule/publish", office, map[string]any{"weekStart": day(0)})
		if again["republished"] != 1.0 {
			t.Fatalf("republish: %v", again)
		}
	})

	t.Run("an overlapping visit of the employee is a hard conflict", func(t *testing.T) {
		e.expect(t, 201, "POST", "/api/v1/assignments", office, assignmentBody(fx, fx.EmployeeID, 2, "14:00", "15:00",
			map[string]any{"validFrom": day(0)}))
		out := e.expect(t, 409, "PUT", path, office, map[string]any{"date": day(1), "startTime": "14:30", "endTime": "15:30"})
		if !anyContains(stringsOf(t, out, "conflicts"), "überschneidet") {
			t.Fatalf("conflicts: %v", out)
		}
		if got := scheduleSlot(t, e, office, monday, assignmentID); got["weekday"] != 5.0 {
			t.Fatalf("refused move changed the visit: %v", got)
		}
	})

	t.Run("an approved absence on the target day is a hard conflict", func(t *testing.T) {
		e.exec(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status)
			VALUES ($1,$2,'vacation',$3,$3,1,'approved')`, fx.ID, fx.EmployeeID, day(5))
		out := e.expect(t, 409, "PUT", path, office, map[string]any{"date": day(5), "startTime": "09:00", "endTime": "10:00"})
		if !anyContains(stringsOf(t, out, "conflicts"), "abwesend") {
			t.Fatalf("conflicts: %v", out)
		}
	})

	t.Run("weekly hours above the contract only warn", func(t *testing.T) {
		out := e.expect(t, 200, "PUT", path, office, map[string]any{"date": day(2), "startTime": "00:00", "endTime": "23:00"})
		if !anyContains(stringsOf(t, out, "warnings"), "Wochenstunden") {
			t.Fatalf("warnings: %v", out)
		}
	})

	t.Run("invalid requests are refused", func(t *testing.T) {
		e.expect(t, 400, "PUT", path, office, map[string]any{"date": day(2), "startTime": "11:00", "endTime": "10:00"})
		e.expect(t, 400, "PUT", path, office, map[string]any{"date": "morgen", "startTime": "10:00", "endTime": "11:00"})
		e.expect(t, 400, "PUT", path, office, map[string]any{"date": day(7), "startTime": "10:00", "endTime": "11:00"})
		e.expect(t, 400, "PUT", "/api/v1/visits/nope/reschedule", office, map[string]any{"date": day(2), "startTime": "10:00", "endTime": "11:00"})
		e.expect(t, 404, "PUT", "/api/v1/visits/00000000-0000-0000-0000-000000000000/reschedule", office,
			map[string]any{"date": day(2), "startTime": "10:00", "endTime": "11:00"})
	})

	t.Run("only planners may move visits", func(t *testing.T) {
		body := map[string]any{"date": day(2), "startTime": "10:00", "endTime": "11:00"}
		e.expect(t, 403, "PUT", path, fx.Tokens["field"], body)
		e.expect(t, 403, "PUT", path, fx.Tokens["client"], body)
	})

	t.Run("a handed over visit keeps its original employee", func(t *testing.T) {
		colleague := e.addEmployee(t, fx.ID, "Team A")
		e.expect(t, 200, "PUT", path, office, map[string]any{"date": day(2), "startTime": "10:00", "endTime": "11:00", "employeeId": colleague})
		slot := scheduleSlot(t, e, office, monday, assignmentID)
		if slot["employeeId"] != colleague || slot["originalEmployeeId"] != fx.EmployeeID {
			t.Fatalf("slot after hand over: %v", slot)
		}
	})
}

// Story: dienstplanung: Vertretung nach Veröffentlichung
func TestSubstitutedVisitIsOnlyVisibleToTheSubstitute(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	monday, assignmentID, visitID := rescheduleFixture(t, e, fx, fx.EmployeeID)
	substitute := e.addEmployee(t, fx.ID, "Team A")
	substituteLogin := e.addLogin(t, fx, "field", "Team A", substitute, "")
	path := "/api/v1/visits/" + visitID

	e.expect(t, 200, "POST", "/api/v1/schedule/publish", office, map[string]any{"weekStart": monday.Format("2006-01-02")})
	e.expect(t, 200, "GET", path, fx.Tokens["field"], nil)
	e.expect(t, 403, "GET", path, substituteLogin, nil)

	e.expect(t, 200, "POST", path+"/substitute", office, map[string]string{"employeeId": substitute})
	e.expect(t, 403, "GET", path, fx.Tokens["field"], nil)
	if got := e.expect(t, 200, "GET", path, substituteLogin, nil); got["publishState"] != "changed" {
		t.Errorf("substitute sees the visit as %v, want changed", got["publishState"])
	}
	if slot := scheduleSlot(t, e, office, monday, assignmentID); slot["publishState"] != "changed" {
		t.Errorf("week slot = %v, want changed", slot)
	}
}

// Story: dienstplanung: Einzelnen Termin verschieben
func TestRescheduleVisitTeamScope(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	lead := fx.Tokens["teamlead"]
	otherTeam := e.addEmployee(t, fx.ID, "Team B")
	monday, _, ownVisit := rescheduleFixture(t, e, fx, fx.EmployeeID)
	_, _, foreignVisit := rescheduleFixture(t, e, fx, otherTeam)
	body := func(extra map[string]any) map[string]any {
		out := map[string]any{"date": monday.AddDate(0, 0, 3).Format("2006-01-02"), "startTime": "10:00", "endTime": "11:00"}
		for k, v := range extra {
			out[k] = v
		}
		return out
	}

	e.expect(t, 200, "PUT", "/api/v1/visits/"+ownVisit+"/reschedule", lead, body(nil))
	e.expect(t, 403, "PUT", "/api/v1/visits/"+foreignVisit+"/reschedule", lead, body(nil))
	e.expect(t, 403, "PUT", "/api/v1/visits/"+ownVisit+"/reschedule", lead, body(map[string]any{"employeeId": otherTeam}))
	e.expect(t, 200, "PUT", "/api/v1/visits/"+foreignVisit+"/reschedule", fx.Tokens["pdl"], body(nil))
}

func TestRescheduleVisitTenantIsolation(t *testing.T) {
	e := newEnv(t)
	fx, foreign := e.newTenant(t), e.newTenant(t)
	_, _, visitID := rescheduleFixture(t, e, fx, fx.EmployeeID)
	day := mondayOf(time.Now()).AddDate(0, 0, 10).Format("2006-01-02")
	e.expect(t, 404, "PUT", "/api/v1/visits/"+visitID+"/reschedule", foreign.Tokens["office"],
		map[string]any{"date": day, "startTime": "10:00", "endTime": "11:00"})
}

// Saving the series again regenerates its missing visits; the day a visit was
// moved away from must not get a second one.
func TestRescheduledVisitIsNotRegenerated(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	monday := mondayOf(time.Now()).AddDate(0, 0, -7)
	e.exec(t, `UPDATE clients SET start_date=$2 WHERE id=$1`, fx.ClientID, monday)
	body := assignmentBody(fx, fx.EmployeeID, 3, "08:00", "09:00", map[string]any{"validFrom": monday.Format("2006-01-02")})
	assignmentID := e.expect(t, 201, "POST", "/api/v1/assignments", office, body)["id"].(string)
	visitID := scheduleSlot(t, e, office, monday, assignmentID)["visitId"].(string)

	e.expect(t, 200, "PUT", "/api/v1/visits/"+visitID+"/reschedule", office,
		map[string]any{"date": monday.AddDate(0, 0, 3).Format("2006-01-02"), "startTime": "10:00", "endTime": "11:00"})
	e.expect(t, 200, "PUT", "/api/v1/assignments/"+assignmentID, office, body)

	if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE assignment_id=$1 AND planned_start::date <= $2`,
		assignmentID, monday.AddDate(0, 0, 6)); got != "1" {
		t.Fatalf("visits in the moved week: %s, want 1", got)
	}
	if slot := scheduleSlot(t, e, office, monday, assignmentID); slot["weekday"] != 4.0 || slot["visitId"] != visitID {
		t.Fatalf("slot after the series was saved again: %v", slot)
	}
}

// Two moves onto the same slot of one employee must not both succeed.
func TestRescheduleVisitSerialisesMovesOntoOneEmployee(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	monday, _, first := rescheduleFixture(t, e, fx, fx.EmployeeID)
	other := e.addEmployee(t, fx.ID, "Team A")
	_, _, second := rescheduleFixture(t, e, fx, other)
	move := map[string]any{
		"date": monday.AddDate(0, 0, 3).Format("2006-01-02"), "startTime": "14:00", "endTime": "15:00",
		"employeeId": fx.EmployeeID,
	}

	codes := make(chan int, 2)
	for _, id := range []string{first, second} {
		go func() {
			code, _ := e.call(t, "PUT", "/api/v1/visits/"+id+"/reschedule", office, move)
			codes <- code
		}()
	}
	if a, b := <-codes, <-codes; a+b != 200+409 {
		t.Fatalf("statuses %d and %d, want one 200 and one 409", a, b)
	}
}
