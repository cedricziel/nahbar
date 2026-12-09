package api

import (
	"fmt"
	"testing"
)

// The REST endpoints let team leads read every team and change only their own,
// the same rule the tools apply (see tools_team_scope_test.go and
// team_insight_test.go).

func (e *itEnv) addAssignment(t *testing.T, fx tenantFx, employee, start, end string) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time, valid_from)
		VALUES ($1,$2,$3,$4,3,$5,$6,'2030-01-01') RETURNING id::text`, fx.ID, fx.ClientID, employee, fx.ServiceID, start, end)
}

func (fx tenantFx) assignmentBody(employee, start, end string) map[string]any {
	return map[string]any{
		"clientId": fx.ClientID, "employeeId": employee, "serviceTypeId": fx.ServiceID,
		"weekday": 3, "startTime": start, "endTime": end, "validFrom": "2030-01-01", "active": true,
	}
}

// Story: mandanten-und-zugriff: Teamleitung plant für ein anderes Team
func TestAssignmentsAreTeamScopedForTeamLeads(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	lead := fx.Tokens["teamlead"]

	t.Run("create", func(t *testing.T) {
		e.expect(t, 403, "POST", "/api/v1/assignments", lead, fx.assignmentBody(fx.teamBEmployee, "08:00", "09:00"))
		e.expect(t, 201, "POST", "/api/v1/assignments", lead, fx.assignmentBody(fx.EmployeeID, "08:00", "09:00"))
		e.expect(t, 201, "POST", "/api/v1/assignments", fx.Tokens["office"], fx.assignmentBody(fx.teamBEmployee, "10:00", "11:00"))
		e.expect(t, 201, "POST", "/api/v1/assignments", fx.Tokens["pdl"], fx.assignmentBody(fx.teamBEmployee, "11:00", "12:00"))
	})

	t.Run("update", func(t *testing.T) {
		own := e.addAssignment(t, fx.tenantFx, fx.EmployeeID, "12:00", "13:00")
		foreign := e.addAssignment(t, fx.tenantFx, fx.teamBEmployee, "12:00", "13:00")
		e.expect(t, 403, "PUT", "/api/v1/assignments/"+foreign, lead, fx.assignmentBody(fx.teamBEmployee, "12:30", "13:30"))
		e.expect(t, 403, "PUT", "/api/v1/assignments/"+own, lead, fx.assignmentBody(fx.teamBEmployee, "14:00", "15:00"))
		e.expect(t, 200, "PUT", "/api/v1/assignments/"+own, lead, fx.assignmentBody(fx.EmployeeID, "12:30", "13:30"))
		e.expect(t, 200, "PUT", "/api/v1/assignments/"+foreign, fx.Tokens["office"], fx.assignmentBody(fx.teamBEmployee, "12:30", "13:30"))
		e.expect(t, 200, "PUT", "/api/v1/assignments/"+own, fx.Tokens["pdl"], fx.assignmentBody(fx.teamBEmployee, "16:00", "17:00"))
	})

	t.Run("delete", func(t *testing.T) {
		own := e.addAssignment(t, fx.tenantFx, fx.EmployeeID, "18:00", "19:00")
		foreign := e.addAssignment(t, fx.tenantFx, fx.teamBEmployee, "18:00", "19:00")
		e.expect(t, 403, "DELETE", "/api/v1/assignments/"+foreign, lead, nil)
		e.expect(t, 204, "DELETE", "/api/v1/assignments/"+own, lead, nil)
		e.expect(t, 204, "DELETE", "/api/v1/assignments/"+foreign, fx.Tokens["office"], nil)
	})
}

// Story: mandanten-und-zugriff: Teamleitung ruft Einsätze eines anderen Teams ab
func TestTeamLeadsReadVisitsOfAllTeamsButActOnlyInTheirTeam(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	lead := fx.Tokens["teamlead"]
	visitOf := func(employee string) string {
		return e.scalar(t, `SELECT id::text FROM visits WHERE tenant_id=$1 AND employee_id=$2`, fx.ID, employee)
	}
	ownVisit, foreignVisit := visitOf(fx.EmployeeID), visitOf(fx.teamBEmployee)

	ids := func(token, query string) map[string]bool {
		out := map[string]bool{}
		for _, it := range e.expect(t, 200, "GET", "/api/v1/visits"+query, token, nil)["items"].([]any) {
			out[it.(map[string]any)["id"].(string)] = true
		}
		return out
	}

	t.Run("list", func(t *testing.T) {
		if got := ids(lead, ""); len(got) != 2 || !got[ownVisit] || !got[foreignVisit] {
			t.Fatalf("team lead sees %v, want %s and %s", got, ownVisit, foreignVisit)
		}
		if got := ids(lead, "?employeeId="+fx.teamBEmployee); len(got) != 1 || !got[foreignVisit] {
			t.Fatalf("team lead filtered to a foreign employee sees %v, want %s", got, foreignVisit)
		}
		for _, role := range []string{"office", "pdl"} {
			if got := ids(fx.Tokens[role], ""); len(got) != 2 {
				t.Fatalf("%s sees %v, want both visits", role, got)
			}
		}
	})

	t.Run("detail", func(t *testing.T) {
		e.expect(t, 200, "GET", "/api/v1/visits/"+ownVisit, lead, nil)
		e.expect(t, 200, "GET", "/api/v1/visits/"+foreignVisit, lead, nil)
		e.expect(t, 200, "GET", "/api/v1/visits/"+foreignVisit, fx.Tokens["office"], nil)
	})

	t.Run("check-in and check-out", func(t *testing.T) {
		e.expect(t, 404, "POST", "/api/v1/visits/"+foreignVisit+"/checkin", lead, nil)
		e.expect(t, 404, "POST", "/api/v1/visits/"+foreignVisit+"/checkout", lead, nil)
		if got := e.scalar(t, `SELECT status FROM visits WHERE id=$1`, foreignVisit); got != "planned" {
			t.Fatalf("team lead changed another team's visit to %s", got)
		}
		e.expect(t, 200, "POST", "/api/v1/visits/"+ownVisit+"/checkin", lead, nil)
		e.expect(t, 200, "POST", "/api/v1/visits/"+foreignVisit+"/checkin", fx.Tokens["office"], nil)
	})
}

// Story: mandanten-und-zugriff: Teamleitung ohne Team öffnet das Dashboard
func TestDashboardShowsAllTeamsToTeamLeads(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	number := func(out map[string]any, key string) float64 {
		v, ok := out[key].(float64)
		if !ok {
			t.Fatalf("dashboard has no %s: %v", key, out)
		}
		return v
	}

	t.Run("team lead sees every team, or one by filter", func(t *testing.T) {
		out := e.expect(t, 200, "GET", "/api/v1/dashboard", fx.Tokens["teamlead"], nil)
		if number(out, "activeEmployees") != 2 || number(out, "todayVisits") != 2 || number(out, "pendingAbsences") != 2 {
			t.Fatalf("dashboard of all teams: %v", out)
		}
		out = e.expect(t, 200, "GET", "/api/v1/dashboard?team=Team+A", fx.Tokens["teamlead"], nil)
		if number(out, "activeEmployees") != 1 || number(out, "todayVisits") != 1 || number(out, "pendingAbsences") != 1 {
			t.Fatalf("team A dashboard: %v", out)
		}
	})

	t.Run("office sees everything", func(t *testing.T) {
		out := e.expect(t, 200, "GET", "/api/v1/dashboard", fx.Tokens["office"], nil)
		if number(out, "activeEmployees") != 2 || number(out, "todayVisits") != 2 || number(out, "pendingAbsences") != 2 {
			t.Fatalf("office dashboard: %v", out)
		}
	})

	t.Run("team lead without a team sees the numbers of all teams", func(t *testing.T) {
		email := "noteam@" + fx.Slug + ".test"
		e.exec(t, `INSERT INTO users (tenant_id, email, password_hash, name, role, team) VALUES ($1,$2,$3,'Ohne Team','teamlead','')`,
			fx.ID, email, e.hash)
		token := e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})["token"].(string)
		out := e.expect(t, 200, "GET", "/api/v1/dashboard", token, nil)
		if number(out, "activeEmployees") != 2 || number(out, "todayVisits") != 2 || number(out, "pendingAbsences") != 2 {
			t.Fatalf("dashboard of a team lead without a team: %v", out)
		}
	})
}

// Story: dienstplanung: Vertretung aus einem anderen Team
func TestSubstitutionTargetMustBeInTheTeamLeadsTeam(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	sameTeam := e.addEmployee(t, fx.ID, "Team A")
	visit := e.scalar(t, `SELECT id::text FROM visits WHERE tenant_id=$1 AND employee_id=$2`, fx.ID, fx.EmployeeID)
	path := fmt.Sprintf("/api/v1/visits/%s/substitute", visit)

	e.expect(t, 403, "POST", path, fx.Tokens["teamlead"], map[string]any{"employeeId": fx.teamBEmployee})
	e.expect(t, 200, "POST", path, fx.Tokens["teamlead"], map[string]any{"employeeId": sameTeam})
	e.expect(t, 200, "POST", path, fx.Tokens["office"], map[string]any{"employeeId": fx.teamBEmployee})
	e.expect(t, 200, "POST", path, fx.Tokens["pdl"], map[string]any{"employeeId": sameTeam})
}

func TestSubmittingATravelStatementIsTeamScopedForTeamLeads(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	draft := func(employee string) string {
		return e.scalar(t, `INSERT INTO travel_statements (tenant_id, employee_id, period_start, period_end, total_cents, status)
			VALUES ($1,$2,'2030-04-01','2030-04-30',0,'draft') RETURNING id::text`, fx.ID, employee)
	}
	other, own := draft(fx.teamBEmployee), draft(fx.EmployeeID)

	e.expect(t, 403, "POST", "/api/v1/travel-statements/"+other+"/submit", fx.Tokens["teamlead"], nil)
	if status := e.scalar(t, `SELECT status FROM travel_statements WHERE id=$1`, other); status != "draft" {
		t.Fatalf("statement of Team B is %s after a team lead's attempt", status)
	}
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+own+"/submit", fx.Tokens["teamlead"], nil)
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+other+"/submit", fx.Tokens["office"], nil)
}
