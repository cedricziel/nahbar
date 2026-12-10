package api

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

// Spec: teamuebergreifende-einsicht. A team lead reads every team and changes
// only their own. The fixture is teamScopeFx: the team lead leads "Team A",
// Erika Muster is in Team A, Bernd Teamb in Team B.

// idsOf collects the string field key of the items of a list response.
func idsOf(t *testing.T, out map[string]any, listKey, field string) []string {
	t.Helper()
	items, ok := out[listKey].([]any)
	if !ok {
		t.Fatalf("response has no list %q: %v", listKey, out)
	}
	ids := make([]string, 0, len(items))
	for _, raw := range items {
		ids = append(ids, raw.(map[string]any)[field].(string))
	}
	return ids
}

func (fx teamScopeFx) visitOf(e *itEnv, t *testing.T, employee string) string {
	t.Helper()
	return e.scalar(t, `SELECT id::text FROM visits WHERE tenant_id=$1 AND employee_id=$2`, fx.ID, employee)
}

// Story: teamuebergreifende-einsicht: Dienstplan eines anderen Teams ansehen
func TestTeamLeadReadsTheScheduleOfAllTeams(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	lead := fx.Tokens["teamlead"]
	own := e.addAssignment(t, fx.tenantFx, fx.EmployeeID, "08:00", "09:00")
	foreign := e.addAssignment(t, fx.tenantFx, fx.teamBEmployee, "10:00", "11:00")

	week := e.expect(t, 200, "GET", "/api/v1/schedule?weekStart=2030-01-07", lead, nil)
	if got := idsOf(t, week, "employees", "id"); !slices.Contains(got, fx.EmployeeID) || !slices.Contains(got, fx.teamBEmployee) {
		t.Fatalf("schedule employees %v, want both teams", got)
	}
	if got := idsOf(t, week, "assignments", "id"); !slices.Contains(got, own) || !slices.Contains(got, foreign) {
		t.Fatalf("schedule assignments %v, want %s and %s", got, own, foreign)
	}
	if got := idsOf(t, e.expect(t, 200, "GET", "/api/v1/assignments", lead, nil), "items", "id"); !slices.Contains(got, foreign) {
		t.Fatalf("assignments %v lack the series of Team B", got)
	}
}

// Story: teamuebergreifende-einsicht: Einsatz eines anderen Teams öffnen
func TestTeamLeadReadsVisitsOfAllTeams(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	lead := fx.Tokens["teamlead"]
	ownVisit, foreignVisit := fx.visitOf(e, t, fx.EmployeeID), fx.visitOf(e, t, fx.teamBEmployee)

	if got := idsOf(t, e.expect(t, 200, "GET", "/api/v1/visits", lead, nil), "items", "id"); len(got) != 2 {
		t.Fatalf("visit list %v, want both teams' visits", got)
	}
	if got := idsOf(t, e.expect(t, 200, "GET", "/api/v1/visits?employeeId="+fx.teamBEmployee, lead, nil), "items", "id"); !slices.Equal(got, []string{foreignVisit}) {
		t.Fatalf("visits of Bernd %v, want %s", got, foreignVisit)
	}
	visit := e.expect(t, 200, "GET", "/api/v1/visits/"+foreignVisit, lead, nil)
	if visit["employeeId"] != fx.teamBEmployee || visit["status"] != "planned" || visit["clientName"] == "" || visit["serviceName"] == "" {
		t.Fatalf("visit of Team B: %v", visit)
	}
	e.expect(t, 200, "GET", "/api/v1/visits/"+ownVisit, lead, nil)

	// The list covers today: start in its first minutes so the test also holds
	// shortly after midnight.
	today := time.Now().In(time.Local)
	dayStart := time.Date(today.Year(), today.Month(), today.Day(), 0, 1, 0, 0, time.Local)
	e.exec(t, `INSERT INTO work_days (tenant_id, employee_id, started_at, ended_at, start_place) VALUES ($1,$2,$3,$3::timestamptz + interval '1 minute','home')`, fx.ID, fx.teamBEmployee, dayStart)
	if got := idsOf(t, e.expect(t, 200, "GET", "/api/v1/work-days", lead, nil), "items", "employeeId"); !slices.Contains(got, fx.teamBEmployee) {
		t.Fatalf("work days %v lack Team B", got)
	}
}

// Story: teamuebergreifende-einsicht: Urlaubskalender aller Teams
func TestTeamLeadReadsAbsencesOfAllTeams(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	lead := fx.Tokens["teamlead"]

	if got := idsOf(t, e.expect(t, 200, "GET", "/api/v1/absences?month=2030-06", lead, nil), "items", "id"); !slices.Contains(got, fx.absenceB) || !slices.Contains(got, fx.absenceA) {
		t.Fatalf("absences %v, want both teams", got)
	}
	balance := e.expect(t, 200, "GET", "/api/v1/absences/balance?employeeId="+fx.teamBEmployee+"&year=2030", lead, nil)
	if balance["employeeId"] != fx.teamBEmployee {
		t.Fatalf("balance of Team B: %v", balance)
	}
	e.expect(t, 200, "GET", "/api/v1/absences/"+fx.absenceB+"/affected-visits", lead, nil)
}

// Story: teamuebergreifende-einsicht: Übersicht und Auslastung eines anderen Teams
func TestTeamLeadReadsDashboardAndUtilizationOfAllTeams(t *testing.T) {
	e := newEnv(t)
	fx := e.newUtilizationTenant(t)
	lead := fx.Tokens["teamlead"]

	dash := e.expect(t, 200, "GET", "/api/v1/dashboard", lead, nil)
	if dash["activeEmployees"] != 2.0 || dash["todayVisits"] != 2.0 || dash["pendingAbsences"] != 2.0 {
		t.Fatalf("dashboard without a team filter: %v", dash)
	}
	teamB := e.expect(t, 200, "GET", "/api/v1/dashboard?team=Team+B", lead, nil)
	if teamB["activeEmployees"] != 1.0 || teamB["todayVisits"] != 1.0 {
		t.Fatalf("dashboard of Team B: %v", teamB)
	}

	items := utilizationItems(t, e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-02&team=Team+B", lead, nil))
	if _, ok := items["Bernd Teamb"]; !ok || len(items) != 1 {
		t.Fatalf("utilization of Team B: %v", items)
	}
	all := e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-02", lead, nil)
	if got := len(utilizationItems(t, all)); got != 2 {
		t.Fatalf("utilization lists %d employees, want both teams", got)
	}
	if teams := all["teams"].([]any); len(teams) != 2 {
		t.Fatalf("team options %v, want Team A and Team B", teams)
	}
	detail := e.expect(t, 200, "GET", "/api/v1/utilization/"+fx.teamBEmployee+"?month=2027-02", lead, nil)
	if detail["name"] != "Bernd Teamb" || len(detail["visits"].([]any)) != 1 {
		t.Fatalf("drilldown of Bernd: %v", detail)
	}
}

// Story: teamuebergreifende-einsicht: Mitarbeitende und Kunden aller Teams
func TestTeamLeadStillSeesEmployeesAndClientsOfAllTeams(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	lead := fx.Tokens["teamlead"]

	if got := idsOf(t, e.expect(t, 200, "GET", "/api/v1/employees", lead, nil), "items", "id"); !slices.Contains(got, fx.teamBEmployee) {
		t.Fatalf("employees %v lack Team B", got)
	}
	e.expect(t, 200, "GET", "/api/v1/employees/"+fx.teamBEmployee, lead, nil)
	if got := idsOf(t, e.expect(t, 200, "GET", "/api/v1/clients", lead, nil), "items", "id"); !slices.Contains(got, fx.ClientID) {
		t.Fatalf("clients %v lack the client", got)
	}
	e.expect(t, 200, "GET", "/api/v1/care-demand/open", lead, nil)
}

// Story: teamuebergreifende-einsicht: Anhänge fremder Einsätze bleiben verborgen
// Story: teamuebergreifende-einsicht: Fahrten bleiben im eigenen Team
func TestTeamLeadDoesNotSeeAttachmentsOrTripsOfOtherTeams(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	lead := fx.Tokens["teamlead"]
	ownVisit, foreignVisit := fx.visitOf(e, t, fx.EmployeeID), fx.visitOf(e, t, fx.teamBEmployee)
	attach := func(visit string) string {
		return e.scalar(t, `INSERT INTO visit_attachments (tenant_id, visit_id, kind, content_type, filename, size_bytes, data)
			VALUES ($1,$2,'photo','image/png','foto.png',3,'\x010203') RETURNING id::text`, fx.ID, visit)
	}
	ownPhoto, foreignPhoto := attach(ownVisit), attach(foreignVisit)

	e.expect(t, 404, "GET", "/api/v1/visits/"+foreignVisit+"/attachments", lead, nil)
	e.expect(t, 404, "GET", "/api/v1/visits/"+foreignVisit+"/attachments/"+foreignPhoto, lead, nil)
	e.expect(t, 200, "GET", "/api/v1/visits/"+ownVisit+"/attachments", lead, nil)
	e.expect(t, 200, "GET", "/api/v1/visits/"+ownVisit+"/attachments/"+ownPhoto, lead, nil)
	if body := e.expect(t, 200, "GET", "/api/v1/visits/"+foreignVisit, lead, nil); body["attachments"] != nil {
		t.Fatalf("the visit of Team B lists attachments: %v", body["attachments"])
	}

	trip := e.scalar(t, `SELECT id::text FROM trips WHERE tenant_id=$1 AND employee_id=$2`, fx.ID, fx.teamBEmployee)
	ownTrip := e.scalar(t, `SELECT id::text FROM trips WHERE tenant_id=$1 AND employee_id=$2`, fx.ID, fx.EmployeeID)
	if got := idsOf(t, e.expect(t, 200, "GET", "/api/v1/trips", lead, nil), "items", "id"); slices.Contains(got, trip) || len(got) != 1 {
		t.Fatalf("trips %v, want only Team A", got)
	}
	e.expect(t, 403, "GET", "/api/v1/trips/"+trip+"/corrections", lead, nil)
	e.expect(t, 200, "GET", "/api/v1/trips/"+ownTrip+"/corrections", lead, nil)
	statements := e.expect(t, 200, "GET", "/api/v1/travel-statements", lead, nil)
	if got := idsOf(t, statements, "items", "id"); slices.Contains(got, fx.statementB) || !slices.Contains(got, fx.statementA) {
		t.Fatalf("travel statements %v, want only Team A", got)
	}
	e.expect(t, 403, "GET", "/api/v1/travel-statements/"+fx.statementB+"/export.csv", lead, nil)
}

// Story: teamuebergreifende-einsicht: Fremde Serie nur lesen
// Story: teamuebergreifende-einsicht: Keine Vertretung in einem anderen Team
// Story: teamuebergreifende-einsicht: Fremden Urlaubsantrag sehen, nicht freigeben
func TestTeamLeadStillChangesOnlyTheirTeamAfterReadingAllTeams(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	lead := fx.Tokens["teamlead"]
	foreignSeries := e.addAssignment(t, fx.tenantFx, fx.teamBEmployee, "10:00", "11:00")
	foreignVisit := fx.visitOf(e, t, fx.teamBEmployee)
	sameTeam := e.addEmployee(t, fx.ID, "Team A")

	// Everything below is readable (see the tests above) yet refused as a change.
	e.expect(t, 403, "PUT", "/api/v1/assignments/"+foreignSeries, lead, fx.assignmentBody(fx.teamBEmployee, "12:00", "13:00"))
	e.expect(t, 403, "DELETE", "/api/v1/assignments/"+foreignSeries, lead, nil)
	e.expect(t, 403, "POST", "/api/v1/assignments/"+foreignSeries+"/split", lead, map[string]any{"from": "2030-02-06"})
	e.expect(t, 403, "POST", "/api/v1/assignments", lead, fx.assignmentBody(fx.teamBEmployee, "14:00", "15:00"))
	if got := e.scalar(t, `SELECT to_char(start_time,'HH24:MI') || '/' || active::text FROM assignments WHERE id=$1`, foreignSeries); got != "10:00/true" {
		t.Fatalf("series of Team B is %s after the team lead's attempts", got)
	}

	e.expect(t, 403, "POST", "/api/v1/visits/"+foreignVisit+"/substitute", lead, map[string]any{"employeeId": sameTeam})
	e.expect(t, 403, "PUT", "/api/v1/visits/"+foreignVisit+"/reschedule", lead, map[string]any{"date": "2030-02-06", "startTime": "12:00", "endTime": "13:00"})
	e.expect(t, 403, "PUT", "/api/v1/visits/"+foreignVisit+"/hint", lead, map[string]any{"hint": "fremd"})
	e.expect(t, 404, "POST", "/api/v1/visits/"+foreignVisit+"/checkin", lead, nil)
	if got := e.scalar(t, `SELECT employee_id::text || '/' || status FROM visits WHERE id=$1`, foreignVisit); got != fx.teamBEmployee+"/planned" {
		t.Fatalf("visit of Team B is %s after the team lead's attempts", got)
	}

	e.expect(t, 403, "POST", "/api/v1/absences/"+fx.absenceB+"/approve", lead, nil)
	e.expect(t, 403, "POST", "/api/v1/absences/"+fx.absenceB+"/reject", lead, map[string]any{"reason": "nein"})
	e.expect(t, 403, "POST", "/api/v1/absences/"+fx.absenceB+"/cancel", lead, nil)
	e.expect(t, 403, "POST", "/api/v1/absences", lead, map[string]any{
		"employeeId": fx.teamBEmployee, "type": "vacation", "startDate": "2030-07-01", "endDate": "2030-07-01"})
	if got := e.scalar(t, `SELECT status FROM absences WHERE id=$1`, fx.absenceB); got != "requested" {
		t.Fatalf("absence of Team B is %s after the team lead's attempts", got)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM absences WHERE employee_id=$1`, fx.teamBEmployee); got != "1" {
		t.Fatalf("Team B has %s absences, want the one it had", got)
	}
}

// Story: assistent: Teamleitung fragt nach einem anderen Team
func TestToolsReadAllTeamsButChangeOnlyTheOwn(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	lead := fx.Tokens["teamlead"]
	foreignVisit := fx.visitOf(e, t, fx.teamBEmployee)
	sameTeam := e.addEmployee(t, fx.ID, "Team A")

	visits := e.mcpJSON(t, lead, "list_visits", nil)["visits"].([]any)
	if len(visits) != 2 {
		t.Fatalf("list_visits shows %d visits, want both teams: %v", len(visits), visits)
	}
	byName := e.mcpJSON(t, lead, "list_visits", map[string]any{"employeeName": teamBName})["visits"].([]any)
	if len(byName) != 1 || byName[0].(map[string]any)["id"] != foreignVisit {
		t.Fatalf("list_visits for Bernd: %v", byName)
	}
	absences := e.mcpJSON(t, lead, "list_absences", map[string]any{"employeeName": teamBName, "from": "2030-06-01", "to": "2030-06-30"})
	if got := absences["absences"].([]any); len(got) != 1 {
		t.Fatalf("list_absences for Bernd: %v", absences)
	}
	if balance := e.mcpJSON(t, lead, "absence_balance", map[string]any{"employeeName": teamBName}); balance["entitlement"] == nil {
		t.Fatalf("absence_balance for Bernd: %v", balance)
	}
	if dash := e.mcpJSON(t, lead, "dashboard_summary", nil); dash["activeEmployees"] != 3.0 || dash["pendingAbsences"] != 2.0 {
		t.Fatalf("dashboard_summary: %v", dash)
	}
	// Trips and travel statements stay in the team.
	if trips := e.mcpJSON(t, lead, "list_trips", nil); trips["count"] != 1.0 {
		t.Fatalf("list_trips: %v", trips)
	}
	statements := e.mcpJSON(t, lead, "list_travel_statements", nil)
	if got := statements["statements"].([]any); len(got) != 1 || got[0].(map[string]any)["id"] != fx.statementA {
		t.Fatalf("list_travel_statements: %v", statements)
	}

	draft := e.scalar(t, `INSERT INTO travel_statements (tenant_id, employee_id, period_start, period_end, total_cents, status)
		VALUES ($1,$2,'2030-04-01','2030-04-30',0,'draft') RETURNING id::text`, fx.ID, fx.teamBEmployee)
	for name, call := range map[string]struct {
		tool string
		args map[string]any
	}{
		"substitute_visit":  {"substitute_visit", map[string]any{"visitId": foreignVisit, "employeeId": sameTeam}},
		"reschedule_visit":  {"reschedule_visit", map[string]any{"visitId": foreignVisit, "date": "2030-02-06", "startTime": "12:00", "endTime": "13:00"}},
		"approve_absence":   {"approve_absence", map[string]any{"absenceId": fx.absenceB}},
		"reject_absence":    {"reject_absence", map[string]any{"absenceId": fx.absenceB, "reason": "nein"}},
		"cancel_absence":    {"cancel_absence", map[string]any{"absenceId": fx.absenceB}},
		"request_absence":   {"request_absence", map[string]any{"employeeName": teamBName, "type": "vacation", "from": "2030-07-01", "to": "2030-07-01"}},
		"plan_visit":        {"plan_visit", map[string]any{"clientName": "Kunde", "employeeName": teamBName, "weekday": 3, "startTime": "08:00", "endTime": "09:00"}},
		"approve_statement": {"approve_travel_statement", map[string]any{"statementId": fx.statementB}},
		"reject_statement":  {"reject_travel_statement", map[string]any{"statementId": fx.statementB, "reason": "nein"}},
		"submit_statement":  {"submit_travel_statement", map[string]any{"statementId": draft}},
	} {
		if text, isErr := e.mcpTool(t, lead, call.tool, call.args); !isErr {
			t.Errorf("%s: team lead changed another team's data: %s", name, text)
		}
	}
	if got := e.scalar(t, `SELECT status FROM travel_statements WHERE id=$1`, draft); got != "draft" {
		t.Fatalf("draft statement of Team B is %s after the tool calls", got)
	}
	if got := e.scalar(t, `SELECT employee_id::text || '/' || status FROM visits WHERE id=$1`, foreignVisit); got != fx.teamBEmployee+"/planned" {
		t.Fatalf("visit of Team B is %s after the tool calls", got)
	}
	if got := e.scalar(t, `SELECT status FROM absences WHERE id=$1`, fx.absenceB); got != "requested" {
		t.Fatalf("absence of Team B is %s after the tool calls", got)
	}
	if got := e.scalar(t, `SELECT status FROM travel_statements WHERE id=$1`, fx.statementB); got != "submitted" {
		t.Fatalf("statement of Team B is %s after the tool calls", got)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM assignments WHERE employee_id=$1`, fx.teamBEmployee); got != "0" {
		t.Fatalf("Team B has %s new series after the tool calls", got)
	}
}

// Story: teamuebergreifende-einsicht: Fremde Serie nur lesen
// Story: teamuebergreifende-einsicht: Keine Vertretung in einem anderen Team
func TestTeamLeadCannotPlanPublishOrCorrectInAnotherTeam(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	lead := fx.Tokens["teamlead"]
	foreignVisit := fx.visitOf(e, t, fx.teamBEmployee)

	// Planning a care series for Team B's carer.
	e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID+"/care-demand", fx.Tokens["office"],
		map[string]any{"visits": 1, "intervalWeeks": 1, "minutes": 60})
	series := map[string]any{"employeeId": fx.teamBEmployee, "serviceTypeId": fx.ServiceID,
		"weekdays": []int{2}, "startTime": "08:00", "validFrom": "2030-03-04"}
	before := e.scalar(t, `SELECT count(*)::text FROM assignments WHERE employee_id=$1`, fx.teamBEmployee)
	e.expect(t, 403, "POST", "/api/v1/clients/"+fx.ClientID+"/care-demand/series", lead, series)
	if got := e.scalar(t, `SELECT count(*)::text FROM assignments WHERE employee_id=$1`, fx.teamBEmployee); got != before {
		t.Fatalf("Team B has %s series, want %s after the refused care series", got, before)
	}

	// Publishing a week touches the own team only.
	week := e.scalar(t, `SELECT to_char(date_trunc('week', planned_start), 'YYYY-MM-DD') FROM visits WHERE id=$1`, foreignVisit)
	e.exec(t, `UPDATE visits SET published_at=NULL WHERE tenant_id=$1`, fx.ID)
	e.expect(t, 200, "POST", "/api/v1/schedule/publish", lead, map[string]any{"weekStart": week})
	if got := e.scalar(t, `SELECT published_at IS NOT NULL FROM visits WHERE id=$1`, foreignVisit); got != "f" {
		t.Fatalf("visit of Team B is published by the team lead of Team A: published_at set = %s", got)
	}
	if got := e.scalar(t, `SELECT published_at IS NOT NULL FROM visits WHERE id=$1`, fx.visitOf(e, t, fx.EmployeeID)); got != "t" {
		t.Fatalf("the team lead's own visit stays unpublished: published_at set = %s", got)
	}

	// Corrections of work days, trips and statements of Team B.
	workDay := e.scalar(t, `INSERT INTO work_days (tenant_id, employee_id, started_at, ended_at, start_place)
		VALUES ($1,$2,now() - interval '3 hours', now() - interval '2 hours', 'home') RETURNING id::text`, fx.ID, fx.teamBEmployee)
	started := e.scalar(t, `SELECT started_at::text FROM work_days WHERE id=$1`, workDay)
	e.expect(t, 403, "PUT", "/api/v1/work-days/"+workDay, lead, map[string]any{"startOrt": "office", "reason": "fremd"})
	if got := e.scalar(t, `SELECT started_at::text || '/' || start_place || '/' || corrected::text FROM work_days WHERE id=$1`, workDay); got != started+"/home/false" {
		t.Fatalf("work day of Team B is %s after the team lead's correction", got)
	}
	trip := e.scalar(t, `SELECT id::text FROM trips WHERE tenant_id=$1 AND employee_id=$2`, fx.ID, fx.teamBEmployee)
	tripBefore := e.scalar(t, `SELECT status || '/' || coalesce(distance_km::text, '') FROM trips WHERE id=$1`, trip)
	e.expect(t, 403, "POST", "/api/v1/trips/"+trip+"/correct", lead, map[string]any{"distanceKm": 1.0, "reason": "fremd"})
	e.expect(t, 403, "POST", "/api/v1/trips/"+trip+"/discard", lead, map[string]any{"reason": "fremd"})
	if got := e.scalar(t, `SELECT status || '/' || coalesce(distance_km::text, '') FROM trips WHERE id=$1`, trip); got != tripBefore {
		t.Fatalf("trip of Team B is %s, was %s before the team lead's attempts", got, tripBefore)
	}
	e.expect(t, 403, "POST", "/api/v1/travel-statements/generate", lead,
		map[string]any{"employeeId": fx.teamBEmployee, "month": "2030-05"})
	e.expect(t, 403, "POST", "/api/v1/travel-statements/"+fx.statementB+"/submit", lead, nil)

	// An upload to a visit of Team B.
	e.exec(t, `UPDATE visits SET status='in_progress', actual_start=planned_start WHERE id=$1`, foreignVisit)
	status, _, _ := e.upload(t, foreignVisit, lead, "team-insight-"+foreignVisit, "foto.jpg", jpegBytes)
	if status != 403 && status != 404 {
		t.Fatalf("upload to a visit of Team B: status %d, want 403 or 404", status)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM visit_attachments WHERE visit_id=$1`, foreignVisit); got != "0" {
		t.Fatalf("visit of Team B has %s attachments after the refused upload", got)
	}
}

// Story: teamuebergreifende-einsicht: Betreuungskraft sieht nur Eigenes
func TestCarersAndClientsSeeNothingNewFromTheTeamLeadChange(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	foreignVisit := fx.visitOf(e, t, fx.teamBEmployee)
	ownVisit := fx.visitOf(e, t, fx.EmployeeID)
	field, client := fx.Tokens["field"], fx.Tokens["client"]

	// A carer sees the own published visits and absences only, never the schedule or a team's numbers.
	if got := idsOf(t, e.expect(t, 200, "GET", "/api/v1/visits", field, nil), "items", "id"); !slices.Equal(got, []string{ownVisit}) {
		t.Fatalf("carer's visits %v, want only %s", got, ownVisit)
	}
	e.expect(t, 403, "GET", "/api/v1/visits/"+foreignVisit, field, nil)
	if got := idsOf(t, e.expect(t, 200, "GET", "/api/v1/absences", field, nil), "items", "id"); !slices.Equal(got, []string{fx.absenceA}) {
		t.Fatalf("carer's absences %v, want only %s", got, fx.absenceA)
	}
	e.expect(t, 403, "GET", "/api/v1/absences/"+fx.absenceB+"/affected-visits", field, nil)
	if balance := e.expect(t, 200, "GET", "/api/v1/absences/balance?employeeId="+fx.teamBEmployee, field, nil); balance["employeeId"] != fx.EmployeeID {
		t.Fatalf("carer asked for Bernd's balance and got %v", balance)
	}
	for _, path := range []string{"/schedule", "/assignments", "/utilization", "/utilization/" + fx.teamBEmployee, "/care-demand/open"} {
		e.expect(t, 403, "GET", "/api/v1/"+path[1:], field, nil)
		e.expect(t, 403, "GET", "/api/v1/"+path[1:], client, nil)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM visits WHERE tenant_id=$1`, fx.ID); got != "2" {
		t.Fatalf("setup has %s visits", got)
	}
	if dash := e.expect(t, 200, "GET", "/api/v1/dashboard", field, nil); dash["todayVisits"] != 1.0 {
		t.Fatalf("carer's dashboard counts more than the own visit: %v", dash)
	}
	for _, path := range []string{"/absences", "/employees"} {
		e.expect(t, 403, "GET", "/api/v1"+path, client, nil)
	}
	if got := idsOf(t, e.expect(t, 200, "GET", "/api/v1/work-days", client, nil), "items", "id"); len(got) != 0 {
		t.Fatalf("client's work days %v, want none", got)
	}
	if got := idsOf(t, e.expect(t, 200, "GET", "/api/v1/visits", client, nil), "items", "id"); len(got) != 2 {
		t.Fatalf("client's visits %v, want the client's own two", got)
	}

	// The tools: carers keep only their own data, clients get no staff tool.
	if got := e.mcpJSON(t, field, "list_visits", nil)["visits"].([]any); len(got) != 1 {
		t.Fatalf("carer's list_visits: %v", got)
	}
	e.mcpJSON(t, field, "list_absences", map[string]any{"from": "2030-06-01", "to": "2030-06-30", "employeeName": teamBName})
	for _, tool := range []string{"list_visits", "list_absences", "absence_balance", "dashboard_summary"} {
		text, isErr := e.mcpTool(t, client, tool, nil)
		if !isErr {
			t.Errorf("a client called %s: %s", tool, text)
		}
	}
	if abs := e.mcpJSON(t, field, "list_absences", map[string]any{"from": "2030-06-01", "to": "2030-06-30"})["absences"].([]any); len(abs) != 1 {
		t.Fatalf("carer's list_absences: %v", abs)
	}
}

// Story: assistent: Teamleitung fragt nach einem anderen Team
func TestAssistantAnswersAboutAnotherTeamButRefusesToChangeIt(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	lead := fx.Tokens["teamlead"]
	foreignVisit := fx.visitOf(e, t, fx.teamBEmployee)
	sameTeam := e.addEmployee(t, fx.ID, "Team A")
	call := e.withLLM(newFakeLLM(t,
		toolCallReply([2]string{"list_visits", fmt.Sprintf(`{"employeeName":%q}`, teamBName)}),
		textReply("Bernd Teamb hat heute einen Einsatz."),
		toolCallReply([2]string{"substitute_visit", fmt.Sprintf(`{"visitId":%q,"employeeId":%q}`, foreignVisit, sameTeam)}),
		textReply("Bitte bestätigen.")))

	code, answer := call(t, "POST", "/api/v1/assistant/chat", lead, map[string]string{"message": "Welche Einsätze hat Bernd heute?"})
	if code != 200 {
		t.Fatalf("question about Team B: status %d: %v", code, answer)
	}
	read := answer["toolCalls"].([]any)[0].(map[string]any)
	visits := read["result"].(map[string]any)["visits"].([]any)
	if read["error"] != nil || len(visits) != 1 || visits[0].(map[string]any)["id"] != foreignVisit {
		t.Fatalf("assistant read for Team B: %v, want Bernd's visit", read)
	}

	code, request := call(t, "POST", "/api/v1/assistant/chat", lead, map[string]string{"message": "Übertrage den Einsatz auf Erika"})
	pending, _ := request["pendingActions"].([]any)
	if code != 200 || len(pending) != 1 {
		t.Fatalf("substitution request: status %d: %v", code, request)
	}
	code, confirmed := call(t, "POST", "/api/v1/assistant/confirm", lead, map[string]string{"id": pending[0].(map[string]any)["id"].(string)})
	if code != 200 || confirmed["toolCall"].(map[string]any)["error"] == nil {
		t.Fatalf("confirming the substitution in another team: status %d: %v, want the tool's refusal", code, confirmed)
	}
	if got := e.scalar(t, `SELECT employee_id::text FROM visits WHERE id=$1`, foreignVisit); got != fx.teamBEmployee {
		t.Fatalf("the visit of Team B went to %s", got)
	}
}
