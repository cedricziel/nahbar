package api

import (
	"testing"
	"time"
)

// Story: mitarbeiterverwaltung: Mitarbeiter deaktivieren
func TestDeactivatedEmployeeStaysInHistoryButLeavesStaffing(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	leaver := fx.EmployeeID
	weekOf := func(at time.Time) string { return mondayOf(at).Format("2006-01-02") }

	// A completed visit of a series last week, and a planned visit of a colleague in two weeks.
	past := time.Now().AddDate(0, 0, -7)
	pastStart := time.Date(past.Year(), past.Month(), past.Day(), 9, 0, 0, 0, time.Local)
	series := e.scalar(t, `INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time, valid_from)
		VALUES ($1,$2,$3,$4,$5,'09:00','10:00',$6) RETURNING id::text`,
		fx.ID, fx.ClientID, leaver, fx.ServiceID, int(pastStart.Weekday()+6)%7+1, pastStart.AddDate(0, 0, -30))
	done := e.addVisit(t, fx, fx.ClientID, "completed", pastStart, 60)
	e.exec(t, `UPDATE visits SET assignment_id=$2 WHERE id=$1`, done, series)
	other := e.addEmployee(t, fx.ID, "Team A")
	future := time.Now().AddDate(0, 0, 14)
	planned := e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents)
		VALUES ($1,$2,$3,$4,$5,$5::timestamptz + interval '1 hour','planned',3000) RETURNING id::text`,
		fx.ID, fx.ClientID, other, fx.ServiceID, time.Date(future.Year(), future.Month(), future.Day(), 9, 0, 0, 0, time.Local))

	suggested := func() bool {
		for _, raw := range e.expect(t, 200, "GET", "/api/v1/visits/"+planned+"/substitute-suggestions", office, nil)["items"].([]any) {
			if raw.(map[string]any)["employeeId"] == leaver {
				return true
			}
		}
		return false
	}
	// scheduled reports whether the week lists the employee as a row and the visit under them.
	scheduled := func(week string) (row, visit bool) {
		out := e.expect(t, 200, "GET", "/api/v1/schedule?weekStart="+week, office, nil)
		for _, raw := range out["employees"].([]any) {
			row = row || raw.(map[string]any)["id"] == leaver
		}
		for _, raw := range out["assignments"].([]any) {
			a := raw.(map[string]any)
			visit = visit || (a["visitId"] == done && a["employeeId"] == leaver)
		}
		return row, visit
	}
	if row, visit := scheduled(weekOf(pastStart)); !row || !visit {
		t.Fatalf("fixture: the active employee should show with the completed visit (row %v, visit %v)", row, visit)
	}
	if !suggested() {
		t.Fatal("fixture: the active employee should be offered as a substitute")
	}

	e.expect(t, 200, "PUT", "/api/v1/employees/"+leaver, office, map[string]any{"active": false})

	// History: the employee, the completed visit and the week of that visit stay visible.
	if got := e.expect(t, 200, "GET", "/api/v1/employees/"+leaver, office, nil); got["active"] != false || got["id"] != leaver {
		t.Errorf("employee after deactivation = %v, want it kept and inactive", got)
	}
	listed := false
	for _, raw := range e.expect(t, 200, "GET", "/api/v1/employees?active=all", office, nil)["items"].([]any) {
		listed = listed || raw.(map[string]any)["id"] == leaver
	}
	if !listed {
		t.Error("the employee list with active=all lacks the deactivated employee")
	}
	visible := false
	for _, raw := range e.expect(t, 200, "GET", "/api/v1/visits?date="+pastStart.Format("2006-01-02"), office, nil)["items"].([]any) {
		if v := raw.(map[string]any); v["id"] == done {
			visible = v["employeeName"] == "Erika Muster" && v["status"] == "completed"
		}
	}
	if !visible {
		t.Error("the completed visit lost its employee or its status in the history")
	}
	if row, visit := scheduled(weekOf(pastStart)); !row || !visit {
		t.Errorf("the past week's schedule shows row %v and visit %v, want the deactivated employee with the visit they completed", row, visit)
	}

	// Staffing: no longer offered, shown or assignable.
	if suggested() {
		t.Error("the deactivated employee is still suggested as a substitute")
	}
	if row, _ := scheduled(weekOf(future)); row {
		t.Error("the deactivated employee is still listed in a future week")
	}
	e.expect(t, 409, "POST", "/api/v1/visits/"+planned+"/substitute", office, map[string]string{"employeeId": leaver})
}
