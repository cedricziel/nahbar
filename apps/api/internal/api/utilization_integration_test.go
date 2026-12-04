package api

import (
	"math"
	"matthias/api/internal/config"
	"testing"
)

// addCompletedVisit inserts a completed visit of the given duration for employee.
func (e *itEnv) addCompletedVisit(t *testing.T, fx tenantFx, employee, start string, minutes int) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end,
			actual_start, actual_end, status, price_cents)
		VALUES ($1,$2,$3,$4,$5::timestamptz,$5::timestamptz + make_interval(mins => $6),
			$5::timestamptz,$5::timestamptz + make_interval(mins => $6),'completed',3000)
		RETURNING id::text`, fx.ID, fx.ClientID, employee, fx.ServiceID, start, minutes)
}

// utilizationFx is a Team A part-timer with a full month and a Team B
// part-timer who starts in the middle of February 2027.
func (e *itEnv) newUtilizationTenant(t *testing.T) teamScopeFx {
	t.Helper()
	fx := e.newTeamScopeTenant(t)
	e.exec(t, `UPDATE employees SET start_date='2020-01-01' WHERE id=$1`, fx.EmployeeID)
	e.exec(t, `UPDATE employees SET start_date='2027-02-15' WHERE id=$1`, fx.teamBEmployee)
	e.addCompletedVisit(t, fx.tenantFx, fx.EmployeeID, "2027-02-02 08:00+01", 52*60)
	e.addCompletedVisit(t, fx.tenantFx, fx.teamBEmployee, "2027-02-16 08:00+01", 50*60)
	return fx
}

func utilizationItems(t *testing.T, out map[string]any) map[string]map[string]any {
	t.Helper()
	items := map[string]map[string]any{}
	for _, raw := range out["items"].([]any) {
		item := raw.(map[string]any)
		items[item["name"].(string)] = item
	}
	return items
}

func assertNumber(t *testing.T, what string, got any, want float64) {
	t.Helper()
	if v, ok := got.(float64); !ok || math.Abs(v-want) > 0.001 {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func TestUtilizationProratesTargetHours(t *testing.T) {
	e := newEnv(t)
	fx := e.newUtilizationTenant(t)

	out := e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-02", fx.Tokens["pdl"], nil)
	items := utilizationItems(t, out)
	full, joined := items["Erika Muster"], items["Bernd Teamb"]

	// 20 h/week x 4.33 for the full month; a start on 15 February leaves 10 of 20 working days.
	assertNumber(t, "full-month target", full["targetHours"], 86.6)
	assertNumber(t, "full-month utilization", full["utilization"], 60.0)
	if full["status"] != "unterausgelastet" {
		t.Errorf("52 h of 86.6 h is %v, want unterausgelastet", full["status"])
	}
	assertNumber(t, "pro-rated target", joined["targetHours"], 43.3)
	assertNumber(t, "pro-rated utilization", joined["utilization"], 115.5)
	if joined["status"] != "ueberausgelastet" {
		t.Errorf("50 h of 43.3 h is %v, want ueberausgelastet", joined["status"])
	}
	assertNumber(t, "variance", joined["variance"], 6.7)
	assertNumber(t, "total target", out["totalTarget"], 129.9)
}

func TestUtilizationIsClosedToFieldStaffAndClients(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	for _, role := range []string{"field", "client"} {
		e.expect(t, 403, "GET", "/api/v1/utilization", fx.Tokens[role], nil)
	}
	for _, role := range []string{"office", "pdl", "teamlead"} {
		e.expect(t, 200, "GET", "/api/v1/utilization", fx.Tokens[role], nil)
	}
}

func TestTargetHoursFollowTheConfiguredFactorEverywhere(t *testing.T) {
	e := newEnvWith(t, func(c *config.Config) { c.TargetHoursFactor = 4.0 })
	fx := e.newTenant(t)
	e.exec(t, `UPDATE employees SET weekly_hours=25, start_date='2020-01-01' WHERE id=$1`, fx.EmployeeID)

	list := e.expect(t, 200, "GET", "/api/v1/employees", fx.Tokens["pdl"], nil)
	assertNumber(t, "employee list target", list["items"].([]any)[0].(map[string]any)["targetHours"], 100)
	detail := e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID, fx.Tokens["pdl"], nil)
	assertNumber(t, "employee detail target", detail["targetHours"], 100)

	out := e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-02", fx.Tokens["pdl"], nil)
	assertNumber(t, "utilization target", out["items"].([]any)[0].(map[string]any)["targetHours"], 100)
}

func TestTotalTargetKeepsTwoDecimals(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE employees SET weekly_hours=25, start_date='2020-01-01' WHERE id=$1`, fx.EmployeeID)

	out := e.expect(t, 200, "GET", "/api/v1/utilization?month=2027-02", fx.Tokens["pdl"], nil)
	assertNumber(t, "item target", out["items"].([]any)[0].(map[string]any)["targetHours"], 108.25)
	assertNumber(t, "total target", out["totalTarget"], 108.25)
}
