package api

import (
	"testing"
)

// absencesOf reads the absence list as token and returns the entries by
// "<employee id>/<startDate>" to their status.
func (e *itEnv) absencesOf(t *testing.T, token string) map[string]string {
	t.Helper()
	out := e.expect(t, 200, "GET", "/api/v1/absences", token, nil)
	got := map[string]string{}
	for _, item := range out["items"].([]any) {
		a := item.(map[string]any)
		got[a["employeeId"].(string)+"/"+a["startDate"].(string)] = a["status"].(string)
	}
	return got
}

// The year planner draws a whole year from the absence list: an absence over
// the turn of the year must come with both dates, rejected requests must
// carry their status so the planner can leave them out, and each role must
// receive what the month calendar of the same person shows.
//
// Story: urlaub-jahresplaner: Urlaub über den Jahreswechsel
// Story: urlaub-jahresplaner: Abgelehnter Antrag fehlt
// Story: urlaub-jahresplaner: Betreuungskraft sieht nur sich
func TestAbsenceListServesTheYearPlanner(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	petra := fx.EmployeeID
	sandra := e.addEmployee(t, fx.ID, "Team B")
	add := func(employeeID, kind, start, end, status string) {
		e.exec(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status)
			VALUES ($1,$2,$3,$4,$5,5,$6)`, fx.ID, employeeID, kind, start, end, status)
	}
	add(petra, "vacation", "2026-12-28", "2027-01-08", "approved")
	add(sandra, "vacation", "2027-08-09", "2027-08-20", "rejected")
	add(sandra, "vacation", "2027-03-01", "2027-03-05", "requested")

	office := e.absencesOf(t, fx.Tokens["office"])
	if len(office) != 3 || office[petra+"/2026-12-28"] != "approved" ||
		office[sandra+"/2027-08-09"] != "rejected" || office[sandra+"/2027-03-01"] != "requested" {
		t.Fatalf("office reads %v, want the vacation over the turn of the year, the rejected and the open request", office)
	}

	// Absences are read in every team by the team lead, so the planner filters
	// by team itself.
	if lead := e.absencesOf(t, fx.Tokens["teamlead"]); len(lead) != 3 {
		t.Fatalf("team lead of Team A reads %v, want the absences of both teams", lead)
	}

	// The carer reads only the own absences.
	if own := e.absencesOf(t, fx.Tokens["field"]); len(own) != 1 || own[petra+"/2026-12-28"] != "approved" {
		t.Fatalf("carer reads %v, want only the own vacation", own)
	}
}
