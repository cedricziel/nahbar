package api

import (
	"testing"
	"time"
)

// Story: mitarbeiterverwaltung: Austrittsdatum erfassen
// Story: mitarbeiterverwaltung: Austritt vor Eintritt
func TestEmployeeExitDateIsValidatedAndCleared(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	path := "/api/v1/employees/" + fx.EmployeeID
	e.exec(t, `UPDATE employees SET start_date='2026-01-01' WHERE id=$1`, fx.EmployeeID)

	out := e.expect(t, 422, "PUT", path, office, map[string]any{"exitDate": "2025-12-31"})
	if fields, _ := out["fields"].(map[string]any); fields["exitDate"] != "before_start" {
		t.Errorf("exit before start: %v", out)
	}
	e.expect(t, 422, "PUT", path, office, map[string]any{"exitDate": "31.12.2026"})

	out = e.expect(t, 200, "PUT", path, office, map[string]any{"exitDate": "2026-12-31"})
	if got, _ := out["exitDate"].(string); got[:10] != "2026-12-31" {
		t.Errorf("exitDate = %v", out["exitDate"])
	}
	// A PUT without the field keeps the exit date; an explicit null clears it.
	if out = e.expect(t, 200, "PUT", path, office, map[string]any{"team": "Team A"}); out["exitDate"] == nil {
		t.Error("exit date lost on an unrelated update")
	}
	if out = e.expect(t, 200, "PUT", path, office, map[string]any{"exitDate": nil}); out["exitDate"] != nil {
		t.Errorf("exit date not cleared: %v", out["exitDate"])
	}
}

// Story: dienstplanung: Einsatz nach dem Austritt
func TestEmployeeExitBlocksPlanningAfterIt(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	day := func(offset int) string { return time.Now().AddDate(0, 0, offset).Format("2006-01-02") }
	exit := day(10)
	e.exec(t, `UPDATE employees SET exit_date=$2 WHERE id=$1`, fx.EmployeeID, exit)
	wantExit := time.Now().AddDate(0, 0, 10).Format("02.01.2006")

	conflict := func(t *testing.T, method, path string, body any, want string) {
		t.Helper()
		out := e.expect(t, 409, method, path, office, body)
		if c := stringsOf(t, out, "conflicts"); !anyContains(c, want) || !anyContains(c, wantExit) {
			t.Fatalf("conflicts %v, want %q with %s", c, want, wantExit)
		}
	}

	t.Run("open-ended series is refused", func(t *testing.T) {
		conflict(t, "POST", "/api/v1/assignments", assignmentBody(fx, fx.EmployeeID, 1, "09:00", "10:00", nil),
			"die Serie muss spätestens an diesem Tag enden")
	})
	t.Run("series ending after the exit is refused", func(t *testing.T) {
		conflict(t, "POST", "/api/v1/assignments",
			assignmentBody(fx, fx.EmployeeID, 1, "09:00", "10:00", map[string]any{"validTo": day(11)}),
			"die Serie muss spätestens an diesem Tag enden")
	})
	t.Run("series starting after the exit is refused", func(t *testing.T) {
		conflict(t, "POST", "/api/v1/assignments",
			assignmentBody(fx, fx.EmployeeID, 1, "09:00", "10:00", map[string]any{"validFrom": day(11), "validTo": day(30)}),
			"nicht mehr einplanbar")
	})
	t.Run("series ending on the exit day is saved", func(t *testing.T) {
		e.expect(t, 201, "POST", "/api/v1/assignments", office,
			assignmentBody(fx, fx.EmployeeID, 2, "09:00", "10:00", map[string]any{"validTo": exit}))
	})
	t.Run("substitution after the exit is refused", func(t *testing.T) {
		other := e.addEmployee(t, fx.ID, "Team A")
		start := time.Now().AddDate(0, 0, 14)
		visit := e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents)
			VALUES ($1,$2,$3,$4,$5,$5::timestamptz + interval '1 hour','planned',3000) RETURNING id::text`,
			fx.ID, fx.ClientID, other, fx.ServiceID, start)
		conflict(t, "POST", "/api/v1/visits/"+visit+"/substitute", map[string]string{"employeeId": fx.EmployeeID},
			"nicht mehr einplanbar")
	})
	t.Run("week view leaves the employee out after the exit", func(t *testing.T) {
		has := func(weekStart string) bool {
			out := e.expect(t, 200, "GET", "/api/v1/schedule?weekStart="+weekStart, office, nil)
			for _, raw := range out["employees"].([]any) {
				if raw.(map[string]any)["id"] == fx.EmployeeID {
					return true
				}
			}
			return false
		}
		if !has(mondayOf(time.Now().AddDate(0, 0, 10)).Format("2006-01-02")) {
			t.Error("employee missing in the week of the exit")
		}
		if has(mondayOf(time.Now().AddDate(0, 0, 17)).Format("2006-01-02")) {
			t.Error("employee still listed in the week after the exit")
		}
	})
}

// Story: auslastungsplanung: Monat nach dem Austritt
func TestUtilizationAndDashboardEndWithTheExitMonth(t *testing.T) {
	e := newEnv(t)
	fx := e.newUtilizationTenant(t)
	// Erika leaves on Friday, 12 February 2027: 10 of the month's 20 working days.
	e.exec(t, `UPDATE employees SET exit_date='2027-02-12' WHERE id=$1`, fx.EmployeeID)
	pdl := fx.Tokens["pdl"]

	feb := utilizationItems(t, e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-02", pdl, nil))
	assertNumber(t, "exit-month target", feb["Erika Muster"]["targetHours"], 43.3)

	mar := utilizationItems(t, e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-03", pdl, nil))
	if _, ok := mar["Erika Muster"]; ok {
		t.Error("employee listed in the month after the exit")
	}
	if got := dashboardNumber(t, e.expect(t, 200, "GET", "/api/v1/dashboard?month=2027-02", pdl, nil), "activeEmployees"); got != 2 {
		t.Errorf("February activeEmployees = %v, want 2", got)
	}
	// Bernd works 43.3 h of his 86.6 h March target; Erika's target would drag the average to 25 %.
	e.addCompletedVisit(t, fx.tenantFx, fx.teamBEmployee, "2027-03-02 08:00+01", 2598)
	marDash := e.expect(t, 200, "GET", "/api/v1/dashboard?month=2027-03", pdl, nil)
	if got := dashboardNumber(t, marDash, "activeEmployees"); got != 1 {
		t.Errorf("March activeEmployees = %v, want 1", got)
	}
	if got := dashboardNumber(t, marDash, "averageUtilization"); got != 50 {
		t.Errorf("March averageUtilization = %v, want 50 without the leaver's target", got)
	}
}

// Story: auslastungsplanung: Soll-Stunden in der Mitarbeiterliste
func TestEmployeeListProratesTargetLikeUtilization(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	pdl := fx.Tokens["pdl"]
	month := time.Now().Format("2006-01")
	// Leaves on the 15th after a two-day approved vacation in this month.
	e.exec(t, `UPDATE employees SET start_date='2020-01-01', exit_date=$2::date WHERE id=$1`, fx.EmployeeID, month+"-15")
	e.exec(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status)
		VALUES ($1,$2,'vacation',$3::date,$3::date + 1,2,'approved')`, fx.ID, fx.EmployeeID, month+"-08")
	e.addCompletedVisit(t, fx, fx.EmployeeID, month+"-02 08:00+01", 6*60)

	util := utilizationItems(t, e.expect(t, 200, "GET", "/api/v1/utilization?month="+month, pdl, nil))["Erika Muster"]
	var listed map[string]any
	for _, raw := range e.expect(t, 200, "GET", "/api/v1/employees", pdl, nil)["items"].([]any) {
		if item := raw.(map[string]any); item["id"] == fx.EmployeeID {
			listed = item
		}
	}
	assertNumber(t, "employee targetHours", listed["targetHours"], util["targetHours"].(float64))
	assertNumber(t, "employee utilization", listed["utilization"], util["utilization"].(float64))
	if listed["targetHours"] == listed["weeklyHours"].(float64)*defaultTargetFactor {
		t.Error("employee target still uses the full month")
	}
}

// Story: auslastungsplanung: Filteroptionen ohne ausgeschiedene Mitarbeitende
func TestFilterOptionsLeaveOutTeamsOfLeavers(t *testing.T) {
	e := newEnv(t)
	fx := e.newUtilizationTenant(t)
	pdl := fx.Tokens["pdl"]
	e.exec(t, `UPDATE employees SET exit_date='2027-02-20', location='Bonn' WHERE id=$1`, fx.teamBEmployee)

	for _, path := range []string{"/api/v1/utilization", "/api/v1/dashboard"} {
		feb := e.expect(t, 200, "GET", path+"?month=2027-02", pdl, nil)
		if !anyContains(stringsOf(t, feb, "teams"), "Team B") || !anyContains(stringsOf(t, feb, "locations"), "Bonn") {
			t.Errorf("%s February options lack the leaver's team or location: %v %v", path, feb["teams"], feb["locations"])
		}
		mar := e.expect(t, 200, "GET", path+"?month=2027-03", pdl, nil)
		if anyContains(stringsOf(t, mar, "teams"), "Team B") || anyContains(stringsOf(t, mar, "locations"), "Bonn") {
			t.Errorf("%s March options still list the leaver's team or location: %v %v", path, mar["teams"], mar["locations"])
		}
	}
}
