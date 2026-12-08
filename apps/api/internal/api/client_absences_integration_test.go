package api

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/db"
	"matthias/api/internal/zone"
)

func inDays(n int) string { return time.Now().AddDate(0, 0, n).Format(dayLayout) }

// germanDay is a date as the notices name it: "15.12.".
func germanDay(n int) string { return time.Now().AddDate(0, 0, n).Format("02.01.") }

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

// Story: kundenabwesenheiten: Einsatz am Erfassungstag
func TestAVisitOfTodayStaysPlannedAndCanBeCancelledByHand(t *testing.T) {
	e := newEnv(t)
	a := e.absenceFixture(t)
	fx, office := a.fx, a.fx.Tokens["office"]
	today := e.addVisitOn(t, fx, a.client, fx.EmployeeID, 0, true)

	got := e.expect(t, 201, "POST", "/api/v1/clients/"+a.client+"/absences", office,
		map[string]any{"startDate": inDays(0), "endDate": inDays(5), "reason": "krankenhaus"})

	if state := e.absenceVisitState(t, today); !strings.HasPrefix(state, "planned/") {
		t.Fatalf("visit of today: %s, want it still planned", state)
	}
	undecided, _ := got["undecidedVisits"].([]any)
	if len(undecided) != 1 || undecided[0].(map[string]any)["id"] != today {
		t.Fatalf("undecided visits: %v, want today's visit", got["undecidedVisits"])
	}
	// Entered before the visit ends, whatever the time of day the test runs at.
	now := time.Now()
	startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	e.expect(t, 200, "POST", "/api/v1/visits/"+today+"/cancel", office, cancelBody("client", "Krankenhaus", startOfToday))
	if state := e.absenceVisitState(t, today); !strings.HasPrefix(state, "cancelled/Krankenhaus/client/") {
		t.Fatalf("visit of today after the cancellation: %s", state)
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

// Story: kundenabwesenheiten: Ausgesetzter Entwurf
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

	// Story: kundenabwesenheiten: Ende vor Beginn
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
	// Story: kundenabwesenheiten: Überschneidung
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

// absenceWithVisits captures an absence from day 2 to day 10 over published
// visits on the given days, and returns the visits by day.
func (e *itEnv) absenceWithVisits(t *testing.T, a absenceFixture, days ...int) (absence string, visits map[int]string) {
	t.Helper()
	visits = map[int]string{}
	for _, day := range days {
		visits[day] = e.addVisitOn(t, a.fx, a.client, a.fx.EmployeeID, day, true)
	}
	got := e.expect(t, 201, "POST", "/api/v1/clients/"+a.client+"/absences", a.fx.Tokens["office"],
		map[string]any{"startDate": inDays(2), "endDate": inDays(10), "reason": "krankenhaus"})
	return got["absence"].(map[string]any)["id"].(string), visits
}

func (a absenceFixture) path(absence string) string {
	return "/api/v1/clients/" + a.client + "/absences/" + absence
}

// Story: kundenabwesenheiten: Frau Meier ist früher zurück
func TestShorteningAnAbsencePlansOnlyItsOwnVisitsAgainAndTellsTheCarerOnce(t *testing.T) {
	e := newEnv(t)
	a := e.absenceFixture(t)
	office := a.fx.Tokens["office"]
	earlier := e.addVisitOn(t, a.fx, a.client, a.fx.EmployeeID, 8, true)
	e.exec(t, `UPDATE visits SET status='cancelled', status_reason='Kein Personal', cancelled_by='service', cancelled_at=now() WHERE id=$1`, earlier)
	absence, visits := e.absenceWithVisits(t, a, 3, 4, 5, 6, 7)

	got := e.expect(t, 200, "PUT", a.path(absence), office,
		map[string]any{"startDate": inDays(2), "endDate": inDays(4), "reason": "krankenhaus"})

	if got["reinstatedCount"] != 3.0 || got["suspendedCount"] != 0.0 || got["absence"].(map[string]any)["endDate"] != inDays(4) {
		t.Fatalf("answer: %v, want three visits planned again", got)
	}
	for _, day := range []int{5, 6, 7} {
		if state := e.absenceVisitState(t, visits[day]); state != "planned///false" {
			t.Fatalf("visit on day %d: %s, want it planned again", day, state)
		}
		if reviewed := e.scalar(t, `SELECT (reviewed_at IS NULL)::text FROM visits WHERE id=$1`, visits[day]); reviewed != "true" {
			t.Fatalf("visit on day %d is still marked as reviewed", day)
		}
	}
	for _, day := range []int{3, 4} {
		if state := e.absenceVisitState(t, visits[day]); state != "cancelled/Kunde abwesend/absence/false" {
			t.Fatalf("visit on day %d: %s, want it still suspended", day, state)
		}
	}
	if state := e.absenceVisitState(t, earlier); state != "cancelled/Kein Personal/service/false" {
		t.Fatalf("visit cancelled before the absence: %s, want it still cancelled", state)
	}
	items, _ := notices(t, e, a.fx.Tokens["field"])
	if len(items) != 2 {
		t.Fatalf("notices: %v, want the suspension and one for the three visits planned again", items)
	}
	resumed := items[0].(map[string]any)
	if resumed["kind"] != "visits_resumed" || resumed["text"] != "Karl Kunde: 3 Einsätze finden wieder statt" {
		t.Fatalf("notice: %v", resumed)
	}
}

// Story: kundenabwesenheiten: Abwesenheit aufheben
func TestLiftingAnAbsencePlansItsVisitsAgain(t *testing.T) {
	e := newEnv(t)
	a := e.absenceFixture(t)
	office := a.fx.Tokens["office"]
	earlier := e.addVisitOn(t, a.fx, a.client, a.fx.EmployeeID, 8, true)
	e.exec(t, `UPDATE visits SET status='cancelled', status_reason='Arzttermin', cancelled_by='client', cancelled_at=now() WHERE id=$1`, earlier)
	absence, visits := e.absenceWithVisits(t, a, 3, 4)

	got := e.expect(t, 200, "DELETE", a.path(absence), office, nil)

	if got["reinstatedCount"] != 2.0 {
		t.Fatalf("answer: %v, want two visits planned again", got)
	}
	for _, id := range visits {
		if state := e.absenceVisitState(t, id); state != "planned///false" {
			t.Fatalf("visit after lifting: %s", state)
		}
		if at := e.scalar(t, `SELECT (cancelled_at IS NULL)::text FROM visits WHERE id=$1`, id); at != "true" {
			t.Fatalf("visit after lifting still carries the time of its cancellation")
		}
	}
	if state := e.absenceVisitState(t, earlier); !strings.HasPrefix(state, "cancelled/Arzttermin/client/") {
		t.Fatalf("visit cancelled before the absence: %s, want it still cancelled", state)
	}
	if listed := e.expect(t, 200, "GET", "/api/v1/clients/"+a.client+"/absences", office, nil)["items"].([]any); len(listed) != 0 {
		t.Fatalf("absences after lifting: %v", listed)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action='delete' AND entity='client_absence' AND entity_id=$2`,
		a.fx.ID, absence); n != "1" {
		t.Fatalf("%s audit entries for lifting the absence, want 1", n)
	}
	e.expect(t, 404, "DELETE", a.path(absence), office, nil)
}

// Story: kundenabwesenheiten: Begonnener Einsatz und freigegebener Monat
func TestPlanningAVisitAgainSkipsOneThatBeganOrLiesInAReleasedMonth(t *testing.T) {
	e := newEnv(t)
	a := e.absenceFixture(t)
	absence, visits := e.absenceWithVisits(t, a, 3, 4, 40)
	e.expect(t, 200, "PUT", a.path(absence), a.fx.Tokens["office"],
		map[string]any{"startDate": inDays(2), "endDate": inDays(45), "reason": "krankenhaus"})
	e.exec(t, `UPDATE visits SET planned_start=now() - interval '2 hours', planned_end=now() - interval '1 hour' WHERE id=$1`, visits[4])
	e.exec(t, `INSERT INTO care_proofs (tenant_id, client_id, month, locked_at)
		SELECT tenant_id, client_id, date_trunc('month', planned_start AT TIME ZONE $2)::date, now() FROM visits WHERE id=$1`, visits[40], zone.Name())

	got := e.expect(t, 200, "DELETE", a.path(absence), a.fx.Tokens["office"], nil)

	if got["reinstatedCount"] != 1.0 {
		t.Fatalf("answer: %v, want only the visit ahead in an open month planned again", got)
	}
	for day, want := range map[int]string{3: "planned", 4: "cancelled", 40: "cancelled"} {
		if state := e.absenceVisitState(t, visits[day]); !strings.HasPrefix(state, want+"/") {
			t.Fatalf("visit on day %d: %s, want %s", day, state, want)
		}
	}
}

// Story: kundenabwesenheiten: Abwesenheit verlängern
func TestExtendingAnAbsenceSuspendsTheVisitsItNowCovers(t *testing.T) {
	e := newEnv(t)
	a := e.absenceFixture(t)
	office := a.fx.Tokens["office"]
	absence, visits := e.absenceWithVisits(t, a, 3, 12)

	got := e.expect(t, 200, "PUT", a.path(absence), office,
		map[string]any{"startDate": inDays(2), "endDate": inDays(14), "reason": "reha"})

	if got["suspendedCount"] != 1.0 || got["reinstatedCount"] != 0.0 || got["absence"].(map[string]any)["reason"] != "reha" {
		t.Fatalf("answer: %v, want the visit on day 12 suspended", got)
	}
	if state := e.absenceVisitState(t, visits[12]); state != "cancelled/Kunde abwesend/absence/false" {
		t.Fatalf("visit on day 12: %s", state)
	}
	items, _ := notices(t, e, a.fx.Tokens["field"])
	want := fmt.Sprintf("Karl Kunde ist vom %s bis %s abwesend, 1 Einsatz entfällt", germanDay(2), germanDay(14))
	if len(items) != 2 || items[0].(map[string]any)["text"] != want {
		t.Fatalf("notices: %v, want a second one saying %q", items, want)
	}
}

func TestChangingAnAbsenceRefusesWhatCreatingRefuses(t *testing.T) {
	e := newEnv(t)
	a := e.absenceFixture(t)
	fx, office := a.fx, a.fx.Tokens["office"]
	first, _ := e.absenceWithVisits(t, a)
	second := e.expect(t, 201, "POST", "/api/v1/clients/"+a.client+"/absences", office,
		map[string]any{"startDate": inDays(20), "endDate": inDays(25), "reason": "urlaub"})["absence"].(map[string]any)["id"].(string)

	e.expect(t, 200, "PUT", a.path(first), office, map[string]any{"startDate": inDays(2), "endDate": inDays(10), "reason": "reha"})
	e.expect(t, 409, "PUT", a.path(second), office, map[string]any{"startDate": inDays(9), "endDate": inDays(25), "reason": "urlaub"})
	e.expect(t, 422, "PUT", a.path(second), office, map[string]any{"startDate": inDays(20), "endDate": inDays(19), "reason": "urlaub"})
	e.expect(t, 404, "PUT", a.path(fx.ID), office, map[string]any{"startDate": inDays(20), "endDate": inDays(25), "reason": "urlaub"})
	other := e.newTenant(t)
	foreign := e.expect(t, 201, "POST", "/api/v1/clients/"+other.ClientID+"/absences", other.Tokens["office"],
		map[string]any{"startDate": inDays(2), "endDate": inDays(3), "reason": "urlaub"})["absence"].(map[string]any)["id"].(string)
	e.expect(t, 404, "PUT", a.path(foreign), office, map[string]any{"startDate": inDays(2), "endDate": inDays(3), "reason": "urlaub"})
	e.expect(t, 404, "DELETE", a.path(foreign), office, nil)
	for _, role := range []string{"field", "client"} {
		e.expect(t, 403, "PUT", a.path(first), fx.Tokens[role], map[string]any{"startDate": inDays(2), "endDate": inDays(3), "reason": "urlaub"})
		e.expect(t, 403, "DELETE", a.path(first), fx.Tokens[role], nil)
	}
}

// Story: kundenabwesenheiten: Zu lange Abwesenheit
func TestAnAbsenceLastsSixMonthsAtMost(t *testing.T) {
	e := newEnv(t)
	a := e.absenceFixture(t)
	office := a.fx.Tokens["office"]
	path := "/api/v1/clients/" + a.client + "/absences"
	visit := e.addVisitOn(t, a.fx, a.client, a.fx.EmployeeID, 5, true)

	long := e.expect(t, 422, "POST", path, office, map[string]any{"startDate": inDays(1), "endDate": inDays(1 + 190), "reason": "urlaub"})
	if state := e.absenceVisitState(t, visit); !strings.HasPrefix(state, "planned/") {
		t.Fatalf("visit after the refused absence: %s, want nothing suspended", state)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM client_absences WHERE client_id=$1`, a.client); n != "0" {
		t.Fatalf("%s absences stored after the refusal", n)
	}

	if message, _ := long["message"].(string); !strings.Contains(message, "6 Monate") || long["fields"].(map[string]any)["endDate"] != "too_long" {
		t.Fatalf("answer: %v, want the German limit named at the end", long)
	}
	e.expect(t, 201, "POST", path, office, map[string]any{"startDate": inDays(1), "endDate": inDays(1 + 150), "reason": "urlaub"})
	id := e.scalar(t, `SELECT id::text FROM client_absences WHERE client_id=$1`, a.client)
	e.expect(t, 422, "PUT", a.path(id), office, map[string]any{"startDate": inDays(1), "endDate": inDays(1 + 190), "reason": "urlaub"})
}

// Story: kundenabwesenheiten: Ausgesetzter Einsatz blockiert die Monatsfreigabe nicht
func TestSuspendedVisitsDoNotKeepAMonthFromBeingReleased(t *testing.T) {
	e := newEnv(t)
	a := e.absenceFixture(t)
	absence, visits := e.absenceWithVisits(t, a, 3)
	month := careMonth()
	e.exec(t, `UPDATE visits SET planned_start=$2, planned_end=$2::timestamptz + interval '1 hour' WHERE id=$1`, visits[3], month.AddDate(0, 0, 9).Add(10*time.Hour))
	_ = absence

	overview := e.expect(t, 200, "GET", "/api/v1/care-proofs/overview?month="+monthKey(month), a.fx.Tokens["teamlead"], nil)

	if open := overview["openVisits"].([]any); len(open) != 0 || overview["releasable"] != true {
		t.Fatalf("overview: %v, want the suspended visit not to be open", overview)
	}
}

// captureHeld records an absence in a transaction of its own and holds it open,
// as the capture of an absence does until it commits. It returns the commit.
func (e *itEnv) captureHeld(t *testing.T, fx tenantFx, client string, start, end string) (commit func()) {
	t.Helper()
	ctx := context.Background()
	tx, err := e.app.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(ctx) })
	if err := db.WithActor(ctx, tx, db.Actor{TenantID: fx.ID, Channel: "app"}); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `SELECT 1 FROM clients WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, fx.ID, client); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO client_absences (tenant_id, client_id, start_date, end_date, reason)
		VALUES ($1,$2,$3,$4,'urlaub')`, fx.ID, client, start, end); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := tx.Commit(ctx); err != nil {
			t.Error(err)
		}
	}
}

// Story: kundenabwesenheiten: Serie wartet auf eine Abwesenheit, die gerade erfasst wird
func TestARunOfASeriesWaitsForAnAbsenceBeingCapturedAndSuspendsItsVisit(t *testing.T) {
	e := newEnv(t)
	a := e.absenceFixture(t)
	office := a.fx.Tokens["office"]
	first, second := time.Now().AddDate(0, 0, 5), time.Now().AddDate(0, 0, 6)
	series := func(day time.Time) map[string]any {
		return map[string]any{
			"clientId": a.client, "employeeId": a.fx.EmployeeID, "serviceTypeId": a.fx.ServiceID,
			"weekday": isoWeekday(day), "startTime": "10:00", "endTime": "11:00",
			"validFrom": day.Format(dayLayout), "validTo": day.Format(dayLayout), "active": true}
	}
	id := e.expect(t, 201, "POST", "/api/v1/assignments", office, series(first))["id"].(string)
	commit := e.captureHeld(t, a.fx, a.client, inDays(3), inDays(8))
	answered := make(chan int, 1)

	go func() {
		status, _ := e.call(t, "PUT", "/api/v1/assignments/"+id, office, series(second))
		answered <- status
	}()

	select {
	case <-answered:
		t.Fatal("the series ran while an absence was being captured for the client")
	case <-time.After(500 * time.Millisecond):
	}
	commit()
	select {
	case status := <-answered:
		if status != 200 {
			t.Fatalf("series after the absence was committed: status %d", status)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the series did not run after the absence was committed")
	}
	state := e.scalar(t, `SELECT status || '/' || cancelled_by FROM visits
		WHERE client_id=$1 AND (planned_start AT TIME ZONE $3)::date=$2::date`, a.client, second.Format(dayLayout), zone.Name())
	if state != "cancelled/absence" {
		t.Fatalf("visit of the series: %s, want it suspended by the absence it waited for", state)
	}
}

func TestASeriesRunningIntoAnAbsenceCreatesSuspendedVisits(t *testing.T) {
	e := newEnv(t)
	a := e.absenceFixture(t)
	fx, office := a.fx, a.fx.Tokens["office"]
	e.expect(t, 201, "POST", "/api/v1/clients/"+a.client+"/absences", office,
		map[string]any{"startDate": inDays(2), "endDate": inDays(12), "reason": "reha"})
	inside, outside := time.Now().AddDate(0, 0, 5), time.Now().AddDate(0, 0, 20)

	plan := func(day time.Time) string {
		d := day.Format(dayLayout)
		e.expect(t, 201, "POST", "/api/v1/assignments", office, map[string]any{
			"clientId": a.client, "employeeId": fx.EmployeeID, "serviceTypeId": fx.ServiceID,
			"weekday": isoWeekday(day), "startTime": "10:00", "endTime": "11:00",
			"validFrom": d, "validTo": d, "active": true})
		return e.scalar(t, `SELECT id::text FROM visits WHERE client_id=$1 AND (planned_start AT TIME ZONE $3)::date=$2::date`, a.client, d, zone.Name())
	}
	if state := e.absenceVisitState(t, plan(inside)); state != "cancelled/Kunde abwesend/absence/false" {
		t.Fatalf("visit inside the absence: %s", state)
	}
	if state := e.absenceVisitState(t, plan(outside)); !strings.HasPrefix(state, "planned/") {
		t.Fatalf("visit after the absence: %s", state)
	}
}
