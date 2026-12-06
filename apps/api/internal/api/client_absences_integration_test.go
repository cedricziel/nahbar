package api

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func inDays(n int) string { return time.Now().In(serviceLocation).AddDate(0, 0, n).Format(dayLayout) }

// germanDay is a date as the notices name it: "15.12.".
func germanDay(n int) string { return time.Now().In(serviceLocation).AddDate(0, 0, n).Format("02.01.") }

type absenceFixture struct {
	fx     tenantFx
	client string
	other  string
}

func (e *itEnv) absenceFixture(t *testing.T) absenceFixture {
	fx := e.newTenant(t)
	return absenceFixture{fx: fx, client: fx.ClientID, other: e.addClient(t, fx)}
}

func (e *itEnv) absenceVisitState(t *testing.T, id string) string {
	return e.scalar(t, `SELECT status || '/' || status_reason || '/' || cancelled_by || '/' || short_notice::text FROM visits WHERE id=$1`, id)
}

func TestClientAbsenceSuspendsTheVisitsInBetween(t *testing.T) {
	e := newEnv(t)
	a := e.absenceFixture(t)
	fx, office := a.fx, a.fx.Tokens["office"]
	visit := func(client string, offset int, published bool) string {
		return e.addVisitOn(t, fx, client, fx.EmployeeID, offset, published)
	}
	suspendedA := []string{visit(a.client, 3, true), visit(a.client, 4, true), visit(a.client, 5, true), visit(a.client, 6, false)}
	today, beyond, other := visit(a.client, 0, true), visit(a.client, 20, true), visit(a.other, 4, true)

	got := e.expect(t, 201, "POST", "/api/v1/clients/"+a.client+"/absences", office,
		map[string]any{"startDate": inDays(0), "endDate": inDays(10), "reason": "krankenhaus"})

	if got["suspendedCount"] != 4.0 {
		t.Fatalf("answer: %v, want four suspended visits", got)
	}
	absence := got["absence"].(map[string]any)
	if absence["startDate"] != inDays(0) || absence["endDate"] != inDays(10) || absence["reason"] != "krankenhaus" {
		t.Fatalf("absence: %v", absence)
	}
	for _, id := range suspendedA {
		if state := e.absenceVisitState(t, id); state != "cancelled/Kunde abwesend/absence/false" {
			t.Fatalf("suspended visit: %s", state)
		}
	}
	for name, id := range map[string]string{"today": today, "beyond the absence": beyond, "another client": other} {
		if state := e.absenceVisitState(t, id); !strings.HasPrefix(state, "planned/") {
			t.Fatalf("visit %s: %s, want it planned", name, state)
		}
	}
	undecided, _ := got["undecidedVisits"].([]any)
	if len(undecided) != 1 || undecided[0].(map[string]any)["id"] != today {
		t.Fatalf("undecided visits: %v, want today's visit", got["undecidedVisits"])
	}
	if n, _ := previewMinutes(t, e, fx, time.Now().AddDate(0, 0, 4)); n != 0 {
		t.Fatalf("a suspended visit is billable: %v", n)
	}
	listed := e.expect(t, 200, "GET", "/api/v1/clients/"+a.client+"/absences", office, nil)["items"].([]any)
	if len(listed) != 1 || listed[0].(map[string]any)["id"] != absence["id"] {
		t.Fatalf("listed absences: %v", listed)
	}
}

func TestClientAbsenceNotifiesTheCarerOnceWithoutTheReason(t *testing.T) {
	e := newEnv(t)
	a := e.absenceFixture(t)
	fx, office := a.fx, a.fx.Tokens["office"]
	for i, published := range []bool{true, true, true, false} {
		e.addVisitOn(t, fx, a.client, fx.EmployeeID, 3+i, published)
	}

	e.expect(t, 201, "POST", "/api/v1/clients/"+a.client+"/absences", office,
		map[string]any{"startDate": inDays(1), "endDate": inDays(10), "reason": "krankenhaus"})

	items, unread := notices(t, e, fx.Tokens["field"])
	if len(items) != 1 || unread != 1 {
		t.Fatalf("notices: %v", items)
	}
	n := items[0].(map[string]any)
	want := fmt.Sprintf("Karl Kunde ist vom %s bis %s abwesend, 3 Einsätze entfallen", germanDay(1), germanDay(10))
	if n["text"] != want || n["kind"] != "visits_suspended" || strings.Contains(fmt.Sprint(n), "rankenhaus") {
		t.Fatalf("notice: %v, want %q", n, want)
	}
}

func TestClientAbsenceOfDraftsNotifiesNobody(t *testing.T) {
	e := newEnv(t)
	a := e.absenceFixture(t)
	fx := a.fx
	e.addVisitOn(t, fx, a.client, fx.EmployeeID, 3, false)

	got := e.expect(t, 201, "POST", "/api/v1/clients/"+a.client+"/absences", fx.Tokens["office"],
		map[string]any{"startDate": inDays(1), "endDate": inDays(10), "reason": "urlaub"})

	if got["suspendedCount"] != 1.0 {
		t.Fatalf("answer: %v", got)
	}
	if items, _ := notices(t, e, fx.Tokens["field"]); len(items) != 0 {
		t.Fatalf("notices: %v, want none for a draft", items)
	}
}

func TestClientAbsenceRefusals(t *testing.T) {
	e := newEnv(t)
	a := e.absenceFixture(t)
	fx, office := a.fx, a.fx.Tokens["office"]
	path := "/api/v1/clients/" + a.client + "/absences"
	body := func(start, end int, reason string) map[string]any {
		return map[string]any{"startDate": inDays(start), "endDate": inDays(end), "reason": reason}
	}
	field := func(out map[string]any, name string) any { return out["fields"].(map[string]any)[name] }

	t.Run("an end before the start", func(t *testing.T) {
		out := e.expect(t, 422, "POST", path, office, body(5, 1, "urlaub"))
		if field(out, "endDate") == nil || out["message"] == nil {
			t.Fatalf("answer: %v, want an error at the end", out)
		}
	})
	t.Run("an end in the past", func(t *testing.T) {
		if out := e.expect(t, 422, "POST", path, office, body(-5, -1, "urlaub")); field(out, "endDate") == nil {
			t.Fatalf("answer: %v, want an error at the end", out)
		}
	})
	t.Run("a start in the past is fine", func(t *testing.T) {
		e.expect(t, 201, "POST", path, office, body(-2, 1, "krankenhaus"))
	})
	t.Run("overlap names the existing absence", func(t *testing.T) {
		out := e.expect(t, 409, "POST", path, office, body(0, 8, "urlaub"))
		if message, _ := out["message"].(string); !strings.Contains(message, germanDay(-2)) || !strings.Contains(message, germanDay(1)) {
			t.Fatalf("answer: %v, want the existing absence named", out)
		}
	})
	t.Run("an unknown reason", func(t *testing.T) {
		if out := e.expect(t, 422, "POST", path, office, body(30, 31, "wellness")); field(out, "reason") == nil {
			t.Fatalf("answer: %v", out)
		}
	})
	t.Run("an unknown client", func(t *testing.T) {
		e.expect(t, 404, "POST", "/api/v1/clients/"+fx.ID+"/absences", office, body(30, 31, "urlaub"))
		e.expect(t, 404, "GET", "/api/v1/clients/"+fx.ID+"/absences", office, nil)
	})
	t.Run("roles without the right to plan", func(t *testing.T) {
		for _, role := range []string{"field", "client"} {
			e.expect(t, 403, "POST", path, fx.Tokens[role], body(30, 31, "urlaub"))
			e.expect(t, 403, "GET", path, fx.Tokens[role], nil)
		}
	})
	t.Run("a team lead may not suspend the visits of another team", func(t *testing.T) {
		foreign := e.addEmployee(t, fx.ID, "Team B")
		e.addVisitOn(t, fx, a.other, foreign, 40, true)
		other := "/api/v1/clients/" + a.other + "/absences"
		e.expect(t, 403, "POST", other, fx.Tokens["teamlead"], body(35, 45, "urlaub"))
		if state := e.scalar(t, `SELECT status FROM visits WHERE client_id=$1`, a.other); state != "planned" {
			t.Fatalf("visit after the refusal: %s", state)
		}
		e.expect(t, 201, "POST", path, fx.Tokens["teamlead"], body(50, 52, "urlaub"))
	})
}

func TestASeriesRunningIntoAnAbsenceCreatesSuspendedVisits(t *testing.T) {
	e := newEnv(t)
	a := e.absenceFixture(t)
	fx, office := a.fx, a.fx.Tokens["office"]
	e.expect(t, 201, "POST", "/api/v1/clients/"+a.client+"/absences", office,
		map[string]any{"startDate": inDays(2), "endDate": inDays(12), "reason": "reha"})
	inside, outside := time.Now().In(serviceLocation).AddDate(0, 0, 5), time.Now().In(serviceLocation).AddDate(0, 0, 20)

	plan := func(day time.Time) string {
		d := day.Format(dayLayout)
		e.expect(t, 201, "POST", "/api/v1/assignments", office, map[string]any{
			"clientId": a.client, "employeeId": fx.EmployeeID, "serviceTypeId": fx.ServiceID,
			"weekday": isoWeekday(day), "startTime": "10:00", "endTime": "11:00",
			"validFrom": d, "validTo": d, "active": true})
		return e.scalar(t, `SELECT id::text FROM visits WHERE client_id=$1 AND (planned_start AT TIME ZONE 'Europe/Berlin')::date=$2::date`, a.client, d)
	}
	if state := e.absenceVisitState(t, plan(inside)); state != "cancelled/Kunde abwesend/absence/false" {
		t.Fatalf("visit inside the absence: %s", state)
	}
	if state := e.absenceVisitState(t, plan(outside)); !strings.HasPrefix(state, "planned/") {
		t.Fatalf("visit after the absence: %s", state)
	}
}
