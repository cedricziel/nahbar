package api

import (
	"testing"
)

// The reach of a scope follows the login's link: team scopes include the
// holder's own records, own scopes of an unlinked login include none.

// addLogin creates a login with the given link and returns its token.
func (e *itEnv) addLogin(t *testing.T, fx tenantFx, role, team, employeeID, clientID string) string {
	t.Helper()
	email := role + "-" + employeeID + clientID + "@" + fx.Slug + ".test"
	e.exec(t, `INSERT INTO users (tenant_id, email, password_hash, name, role, team, employee_id, client_id)
		VALUES ($1,$2,$3,$4,$5,$6,NULLIF($7,'')::uuid,NULLIF($8,'')::uuid)`,
		fx.ID, email, e.hash, role, role, team, employeeID, clientID)
	return e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})["token"].(string)
}

func (e *itEnv) listedIDs(t *testing.T, token, path string) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, it := range e.expect(t, 200, "GET", path, token, nil)["items"].([]any) {
		out[it.(map[string]any)["id"].(string)] = true
	}
	return out
}

func TestTeamLeadReachesOwnRecordsOutsideTheTeam(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	self := e.addEmployee(t, fx.ID, "Team C")
	selfVisit := e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents, published_at)
		VALUES ($1,$2,$3,$4,(CURRENT_DATE + '11:00'::time)::timestamptz,(CURRENT_DATE + '12:00'::time)::timestamptz,'planned',3000,now())
		RETURNING id::text`, fx.ID, fx.ClientID, self, fx.ServiceID)
	selfAbsence := e.scalar(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days)
		VALUES ($1,$2,'vacation','2030-06-10','2030-06-10',1) RETURNING id::text`, fx.ID, self)
	selfStatement := e.scalar(t, `INSERT INTO travel_statements (tenant_id, employee_id, period_start, period_end, total_cents, status)
		VALUES ($1,$2,'2030-05-01','2030-05-31',900,'submitted') RETURNING id::text`, fx.ID, self)
	e.exec(t, `INSERT INTO trips (tenant_id, employee_id, trip_date, distance_km, amount_cents) VALUES ($1,$2,CURRENT_DATE,5,150)`, fx.ID, self)
	lead := e.addLogin(t, fx.tenantFx, "teamlead", "Team A", self, "")
	visitA := e.scalar(t, `SELECT id::text FROM visits WHERE tenant_id=$1 AND employee_id=$2`, fx.ID, fx.EmployeeID)
	visitB := e.scalar(t, `SELECT id::text FROM visits WHERE tenant_id=$1 AND employee_id=$2`, fx.ID, fx.teamBEmployee)

	sees := func(path string, want ...string) {
		t.Helper()
		got := e.listedIDs(t, lead, path)
		if len(got) != len(want) {
			t.Fatalf("GET %s: got %v, want %v", path, got, want)
		}
		for _, id := range want {
			if !got[id] {
				t.Fatalf("GET %s: got %v, want %v", path, got, want)
			}
		}
	}

	t.Run("lists", func(t *testing.T) {
		sees("/api/v1/visits", visitA, visitB, selfVisit)
		sees("/api/v1/absences", fx.absenceA, fx.absenceB, selfAbsence)
		sees("/api/v1/travel-statements", fx.statementA, selfStatement)
		if got := e.expect(t, 200, "GET", "/api/v1/trips", lead, nil)["total"]; got != float64(2) {
			t.Fatalf("trips = %v, want 2 (own team and own)", got)
		}
	})

	t.Run("by id", func(t *testing.T) {
		e.expect(t, 200, "GET", "/api/v1/visits/"+selfVisit, lead, nil)
		e.expect(t, 200, "GET", "/api/v1/visits/"+visitB, lead, nil)
		e.expect(t, 200, "GET", "/api/v1/utilization/"+self, lead, nil)
		e.expect(t, 200, "GET", "/api/v1/utilization/"+fx.teamBEmployee, lead, nil)
		e.expect(t, 200, "GET", "/api/v1/absences/balance?employeeId="+self, lead, nil)
		e.expect(t, 200, "GET", "/api/v1/absences/balance?employeeId="+fx.teamBEmployee, lead, nil)
		e.expect(t, 200, "POST", "/api/v1/travel-statements/"+selfStatement+"/approve", lead, nil)
		e.expect(t, 403, "POST", "/api/v1/travel-statements/"+fx.statementB+"/approve", lead, nil)
		e.expect(t, 200, "POST", "/api/v1/visits/"+selfVisit+"/checkin", lead, nil)
		e.expect(t, 404, "POST", "/api/v1/visits/"+visitB+"/checkin", lead, nil)
	})

	t.Run("dashboard", func(t *testing.T) {
		out := e.expect(t, 200, "GET", "/api/v1/dashboard", lead, nil)
		if dashboardNumber(t, out, "activeEmployees") != 3 || dashboardNumber(t, out, "todayVisits") != 3 || dashboardNumber(t, out, "pendingAbsences") != 3 {
			t.Fatalf("dashboard: %v", out)
		}
	})

	t.Run("tools", func(t *testing.T) {
		visits := e.mcpJSON(t, lead, "list_visits", nil)["visits"].([]any)
		if len(visits) != 3 {
			t.Fatalf("list_visits: %v, want the visits of every team", visits)
		}
		e.mcpJSON(t, lead, "approve_absence", map[string]any{"absenceId": selfAbsence})
		if text, isErr := e.mcpTool(t, lead, "approve_absence", map[string]any{"absenceId": fx.absenceB}); !isErr {
			t.Fatalf("approved another team's absence: %s", text)
		}
	})
}

func TestUnlinkedLoginsReachNothingFromOwnScopes(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	visit := e.scalar(t, `SELECT id::text FROM visits WHERE tenant_id=$1 AND employee_id=$2`, fx.ID, fx.EmployeeID)
	e.addInvoice(t, fx.tenantFx, fx.EmployeeID, "issued", 5000)
	field := e.addLogin(t, fx.tenantFx, "field", "", "", "")
	client := e.addLogin(t, fx.tenantFx, "client", "", "", "")

	empty := func(token, path string) {
		t.Helper()
		if got := e.listedIDs(t, token, path); len(got) != 0 {
			t.Fatalf("GET %s: %v, want nothing", path, got)
		}
	}

	t.Run("field without an employee", func(t *testing.T) {
		for _, path := range []string{"/api/v1/visits", "/api/v1/absences", "/api/v1/trips", "/api/v1/travel-statements"} {
			empty(field, path)
		}
		out := e.expect(t, 200, "GET", "/api/v1/dashboard", field, nil)
		for _, key := range []string{"activeClients", "activeEmployees", "todayVisits", "pendingAbsences", "plannedHours", "absentToday"} {
			if got := dashboardNumber(t, out, key); got != 0 {
				t.Fatalf("dashboard %s = %v, want 0: %v", key, got, out)
			}
		}
		if teams, _ := out["teams"].([]any); len(teams) != 0 {
			t.Fatalf("dashboard teams: %v", teams)
		}
		e.expect(t, 403, "GET", "/api/v1/visits/"+visit, field, nil)
		e.expect(t, 403, "GET", "/api/v1/employees/"+fx.EmployeeID, field, nil)
	})

	t.Run("field without an employee over a tool", func(t *testing.T) {
		for tool, key := range map[string]string{"list_visits": "visits", "list_absences": "absences", "list_travel_statements": "statements"} {
			if got := e.mcpJSON(t, field, tool, nil)[key].([]any); len(got) != 0 {
				t.Fatalf("%s: %v, want nothing", tool, got)
			}
		}
		for tool, args := range map[string]map[string]any{
			"cancel_absence":          {"absenceId": fx.absenceB},
			"submit_travel_statement": {"statementId": fx.statementB},
			"absence_balance":         {"employeeId": fx.teamBEmployee},
			"request_absence":         {"type": "vacation", "from": "2030-07-01", "to": "2030-07-02"},
		} {
			if text, isErr := e.mcpTool(t, field, tool, args); !isErr {
				t.Fatalf("%s worked for a login without an employee: %s", tool, text)
			}
		}
		if got := e.scalar(t, `SELECT status FROM absences WHERE id=$1`, fx.absenceB); got != "requested" {
			t.Fatalf("absence of Team B is %s", got)
		}
	})

	t.Run("client without a client", func(t *testing.T) {
		empty(client, "/api/v1/clients")
		empty(client, "/api/v1/visits")
		empty(client, "/api/v1/invoices")
		e.expect(t, 403, "GET", "/api/v1/clients/"+fx.ClientID, client, nil)
		e.expect(t, 403, "GET", "/api/v1/visits/"+visit, client, nil)
		e.expect(t, 403, "GET", "/api/v1/clients/"+fx.ClientID+"/budget-account", client, nil)
		e.expect(t, 404, "GET", "/api/v1/invoices/"+e.scalar(t, `SELECT id::text FROM invoices WHERE tenant_id=$1`, fx.ID), client, nil)
	})
}
