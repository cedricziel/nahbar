package api

import (
	"slices"
	"testing"
)

// Story: dienstplanung: Serien nach Kunde oder Mitarbeiter filtern
func TestAssignmentListFiltersByClientAndEmployee(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	otherClient := e.addClient(t, fx)
	otherEmployee := e.addEmployee(t, fx.ID, "Team A")
	first := e.addAssignment(t, fx, fx.EmployeeID, "08:00", "09:00")
	second := e.scalar(t, `INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time, valid_from)
		VALUES ($1,$2,$3,$4,3,'10:00','11:00','2030-01-01') RETURNING id::text`, fx.ID, otherClient, otherEmployee, fx.ServiceID)

	ids := func(query string) []string {
		out := e.expect(t, 200, "GET", "/api/v1/assignments"+query, office, nil)
		var got []string
		for _, it := range out["items"].([]any) {
			got = append(got, it.(map[string]any)["id"].(string))
		}
		return got
	}
	only := func(query, want string) {
		t.Helper()
		if got := ids(query); len(got) != 1 || got[0] != want {
			t.Errorf("GET /assignments%s = %v, want only %s", query, got, want)
		}
	}
	if got := ids(""); len(got) != 2 {
		t.Fatalf("unfiltered list has %d series, want 2", len(got))
	}
	only("?clientId="+fx.ClientID, first)
	only("?clientId="+otherClient, second)
	only("?employeeId="+otherEmployee, second)
	only("?clientId="+fx.ClientID+"&employeeId="+fx.EmployeeID, first)
	if got := ids("?clientId=" + fx.ClientID + "&employeeId=" + otherEmployee); len(got) != 0 {
		t.Errorf("client and employee of different series returned %v, want none", got)
	}
	if got := ids("?clientId=00000000-0000-0000-0000-000000000000"); len(got) != 0 {
		t.Errorf("unknown client returned %v, want none", got)
	}

	for _, bad := range []string{"?clientId=nicht-eine-uuid", "?employeeId=42", "?clientId=", "?kunde=" + fx.ClientID} {
		e.expect(t, 400, "GET", "/api/v1/assignments"+bad, office, nil)
	}
}

// Story: dienstplanung: Serien nach Kunde oder Mitarbeiter filtern
func TestAssignmentListFilterShowsAllTeamsToTeamLeads(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	own := e.addAssignment(t, fx.tenantFx, fx.EmployeeID, "08:00", "09:00")
	foreign := e.addAssignment(t, fx.tenantFx, fx.teamBEmployee, "10:00", "11:00")

	out := e.expect(t, 200, "GET", "/api/v1/assignments?clientId="+fx.ClientID, fx.Tokens["teamlead"], nil)
	if got := idsOf(t, out, "items", "id"); len(got) != 2 || !slices.Contains(got, own) || !slices.Contains(got, foreign) {
		t.Errorf("team lead sees %v, want the series of both teams %s and %s", got, own, foreign)
	}
	out = e.expect(t, 200, "GET", "/api/v1/assignments?employeeId="+fx.teamBEmployee, fx.Tokens["teamlead"], nil)
	if got := idsOf(t, out, "items", "id"); len(got) != 1 || got[0] != foreign {
		t.Errorf("team lead filtering a foreign employee sees %v, want %s", got, foreign)
	}
	e.expect(t, 403, "GET", "/api/v1/assignments?employeeId="+fx.teamBEmployee, fx.Tokens["field"], nil)
}
