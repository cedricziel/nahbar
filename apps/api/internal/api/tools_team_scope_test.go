package api

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// teamScopeFx extends a tenant (team lead and field user belong to "Team A")
// with a second employee in "Team B" and open work for both employees.
type teamScopeFx struct {
	tenantFx
	teamBEmployee          string
	absenceA, absenceB     string
	statementA, statementB string
}

const (
	teamAName = "Erika Muster"
	teamBName = "Bernd Teamb"
)

func (e *itEnv) newTeamScopeTenant(t *testing.T) teamScopeFx {
	t.Helper()
	fx := teamScopeFx{tenantFx: e.newTenant(t)}
	fx.teamBEmployee = e.scalar(t, `INSERT INTO employees (tenant_id, first_name, last_name, employment_type, weekly_hours, team)
		VALUES ($1,'Bernd','Teamb','part_time',20,'Team B') RETURNING id::text`, fx.ID)
	absence := func(employee string) string {
		return e.scalar(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days)
			VALUES ($1,$2,'vacation','2030-06-10','2030-06-10',1) RETURNING id::text`, fx.ID, employee)
	}
	statement := func(employee string) string {
		return e.scalar(t, `INSERT INTO travel_statements (tenant_id, employee_id, period_start, period_end, total_cents, status)
			VALUES ($1,$2,'2030-05-01','2030-05-31',1500,'submitted') RETURNING id::text`, fx.ID, employee)
	}
	fx.absenceA, fx.absenceB = absence(fx.EmployeeID), absence(fx.teamBEmployee)
	fx.statementA, fx.statementB = statement(fx.EmployeeID), statement(fx.teamBEmployee)
	trip := func(employee string, km float64) {
		e.exec(t, `INSERT INTO trips (tenant_id, employee_id, trip_date, distance_km, amount_cents)
			VALUES ($1,$2,CURRENT_DATE,$3,$4)`, fx.ID, employee, km, int(km*30))
	}
	trip(fx.EmployeeID, 10)
	trip(fx.teamBEmployee, 20)
	visit := func(employee, start string) {
		e.exec(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents, published_at)
			VALUES ($1,$2,$3,$4,(CURRENT_DATE + $5::time)::timestamptz,(CURRENT_DATE + $5::time + interval '1 hour')::timestamptz,'planned',3000,now())`,
			fx.ID, fx.ClientID, employee, fx.ServiceID, start)
	}
	visit(fx.EmployeeID, "09:00")
	visit(fx.teamBEmployee, "10:00")
	return fx
}

// mcpTool calls a tool through POST /mcp and returns the text content.
func (e *itEnv) mcpTool(t *testing.T, token, name string, args map[string]any) (string, bool) {
	t.Helper()
	result := e.mcpCall(t, token, name, args)
	return result["content"].([]any)[0].(map[string]any)["text"].(string), result["isError"] == true
}

// mcpCall returns the whole tools/call result so a test can look at every field.
func (e *itEnv) mcpCall(t *testing.T, token, name string, args map[string]any) map[string]any {
	t.Helper()
	body := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": name, "arguments": args}}
	out := e.expect(t, 200, "POST", "/mcp", token, body)
	result, ok := out["result"].(map[string]any)
	if !ok {
		t.Fatalf("mcp %s: no result: %v", name, out)
	}
	return result
}

func (e *itEnv) mcpJSON(t *testing.T, token, name string, args map[string]any) map[string]any {
	t.Helper()
	text, isErr := e.mcpTool(t, token, name, args)
	if isErr {
		t.Fatalf("mcp %s failed: %s", name, text)
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatalf("mcp %s: %v: %s", name, err, text)
	}
	return out
}

func TestToolsEnforceTeamScopeForTeamLeads(t *testing.T) {
	e := newEnv(t)

	absenceStatus := func(id string) string { return e.scalar(t, `SELECT status FROM absences WHERE id=$1`, id) }
	statementStatus := func(id string) string { return e.scalar(t, `SELECT status FROM travel_statements WHERE id=$1`, id) }

	// Story: assistent: Teamleitung genehmigt Urlaub eines anderen Teams
	t.Run("approve_absence over MCP", func(t *testing.T) {
		fx := e.newTeamScopeTenant(t)
		lead := fx.Tokens["teamlead"]

		for name, args := range map[string]map[string]any{
			"by name": {"employeeName": teamBName},
			"by id":   {"absenceId": fx.absenceB},
		} {
			if text, isErr := e.mcpTool(t, lead, "approve_absence", args); !isErr {
				t.Fatalf("team lead approved another team's absence %s: %s", name, text)
			}
			if got := absenceStatus(fx.absenceB); got != "requested" {
				t.Fatalf("absence of Team B is %q after a team lead's attempt %s", got, name)
			}
		}
		// A name that matches employees of both teams must resolve inside the team only.
		e.exec(t, `UPDATE employees SET first_name='Erika', last_name='Muster' WHERE id=$1`, fx.teamBEmployee)
		e.mcpJSON(t, lead, "approve_absence", map[string]any{"employeeName": "Erika Muster"})
		if absenceStatus(fx.absenceA) != "approved" || absenceStatus(fx.absenceB) != "requested" {
			t.Fatalf("ambiguous name hit the wrong team: A=%s B=%s", absenceStatus(fx.absenceA), absenceStatus(fx.absenceB))
		}
	})

	// Story: assistent: Teamleitung genehmigt Urlaub eines anderen Teams
	t.Run("approve_absence by the own team, office and pdl", func(t *testing.T) {
		fx := e.newTeamScopeTenant(t)
		e.mcpJSON(t, fx.Tokens["teamlead"], "approve_absence", map[string]any{"absenceId": fx.absenceA})
		if absenceStatus(fx.absenceA) != "approved" {
			t.Fatal("team lead could not approve an absence of the own team")
		}
		e.mcpJSON(t, fx.Tokens["office"], "approve_absence", map[string]any{"absenceId": fx.absenceB})
		if absenceStatus(fx.absenceB) != "approved" {
			t.Fatal("office could not approve an absence of another team")
		}
		other := e.newTeamScopeTenant(t)
		e.mcpJSON(t, other.Tokens["pdl"], "approve_absence", map[string]any{"employeeName": teamBName})
		if absenceStatus(other.absenceB) != "approved" {
			t.Fatal("pdl could not approve an absence of another team")
		}
	})

	t.Run("approve_travel_statement over MCP", func(t *testing.T) {
		fx := e.newTeamScopeTenant(t)
		lead := fx.Tokens["teamlead"]
		if text, isErr := e.mcpTool(t, lead, "approve_travel_statement", map[string]any{"employeeName": teamBName}); !isErr {
			t.Fatalf("team lead approved another team's statement: %s", text)
		}
		if statementStatus(fx.statementB) != "submitted" {
			t.Fatal("statement of Team B changed")
		}
		e.mcpJSON(t, lead, "approve_travel_statement", map[string]any{"employeeName": teamAName})
		if statementStatus(fx.statementA) != "approved" {
			t.Fatal("team lead could not approve a statement of the own team")
		}
		e.mcpJSON(t, fx.Tokens["office"], "approve_travel_statement", map[string]any{"employeeName": teamBName})
		if statementStatus(fx.statementB) != "approved" {
			t.Fatal("office could not approve a statement of another team")
		}
	})

	// Story: assistent: Teamleitung genehmigt Urlaub eines anderen Teams
	t.Run("confirming an assistant action is scoped too", func(t *testing.T) {
		fx := e.newTeamScopeTenant(t)
		confirm := func(token, tool, args string) map[string]any {
			t.Helper()
			fake := newFakeLLM(t, toolCallReply([2]string{tool, args}), textReply("Bitte bestätigen."))
			call := e.withLLM(fake)
			code, out := call(t, "POST", "/api/v1/assistant/chat", token, map[string]string{"message": "Genehmige"})
			pending, _ := out["pendingActions"].([]any)
			if code != 200 || len(pending) != 1 {
				t.Fatalf("chat: %d %v", code, out)
			}
			code, res := call(t, "POST", "/api/v1/assistant/confirm", token, map[string]string{"id": pending[0].(map[string]any)["id"].(string)})
			if code != 200 {
				t.Fatalf("confirm: %d %v", code, res)
			}
			return res["toolCall"].(map[string]any)
		}
		lead := fx.Tokens["teamlead"]
		if call := confirm(lead, "approve_absence", fmt.Sprintf(`{"absenceId":%q}`, fx.absenceB)); call["error"] == nil {
			t.Fatalf("team lead confirmed another team's absence: %v", call)
		}
		if call := confirm(lead, "approve_travel_statement", fmt.Sprintf(`{"employeeName":%q}`, teamBName)); call["error"] == nil {
			t.Fatalf("team lead confirmed another team's statement: %v", call)
		}
		if absenceStatus(fx.absenceB) != "requested" || statementStatus(fx.statementB) != "submitted" {
			t.Fatal("a confirmed action changed another team's data")
		}
		if call := confirm(lead, "approve_absence", fmt.Sprintf(`{"absenceId":%q}`, fx.absenceA)); call["error"] != nil {
			t.Fatalf("team lead could not confirm an own-team absence: %v", call)
		}
		if call := confirm(fx.Tokens["office"], "approve_absence", fmt.Sprintf(`{"absenceId":%q}`, fx.absenceB)); call["error"] != nil {
			t.Fatalf("office could not confirm: %v", call)
		}
		if absenceStatus(fx.absenceA) != "approved" || absenceStatus(fx.absenceB) != "approved" {
			t.Fatal("permitted confirmations did not run")
		}
	})

	t.Run("the rule based assistant is scoped too", func(t *testing.T) {
		fx := e.newTeamScopeTenant(t)
		e.expect(t, 200, "POST", "/api/v1/assistant/chat", fx.Tokens["teamlead"], map[string]string{"message": "Genehmige den Urlaub von " + teamBName})
		if absenceStatus(fx.absenceB) != "requested" {
			t.Fatal("rule based assistant approved another team's absence")
		}
	})

	t.Run("list_pending_absences", func(t *testing.T) {
		fx := e.newTeamScopeTenant(t)
		count := func(token string) int {
			return int(e.mcpJSON(t, token, "list_pending_absences", nil)["count"].(float64))
		}
		if got := count(fx.Tokens["teamlead"]); got != 1 {
			t.Fatalf("team lead sees %d pending absences, want 1", got)
		}
		if got := count(fx.Tokens["office"]); got != 2 {
			t.Fatalf("office sees %d pending absences, want 2", got)
		}
	})

	t.Run("list_trips", func(t *testing.T) {
		fx := e.newTeamScopeTenant(t)
		lead := e.mcpJSON(t, fx.Tokens["teamlead"], "list_trips", nil)
		office := e.mcpJSON(t, fx.Tokens["office"], "list_trips", nil)
		if lead["count"].(float64) != 1 || lead["kilometers"].(float64) != 10 {
			t.Fatalf("team lead trips: %v", lead)
		}
		if office["count"].(float64) != 2 || office["kilometers"].(float64) != 30 {
			t.Fatalf("office trips: %v", office)
		}
	})

	t.Run("dashboard_summary", func(t *testing.T) {
		fx := e.newTeamScopeTenant(t)
		lead := e.mcpJSON(t, fx.Tokens["teamlead"], "dashboard_summary", nil)
		office := e.mcpJSON(t, fx.Tokens["office"], "dashboard_summary", nil)
		if lead["activeEmployees"].(float64) != 2 || lead["pendingAbsences"].(float64) != 2 {
			t.Fatalf("team lead dashboard, which counts every team: %v", lead)
		}
		if office["activeEmployees"].(float64) != 2 || office["pendingAbsences"].(float64) != 2 {
			t.Fatalf("office dashboard: %v", office)
		}
		for _, key := range []string{"openInvoices", "openInvoiceCents"} {
			if _, leaked := lead[key]; leaked {
				t.Fatalf("team lead dashboard exposes %s: %v", key, lead)
			}
			if _, ok := office[key]; !ok {
				t.Fatalf("office dashboard lacks %s: %v", key, office)
			}
		}
		// Business-wide numbers stay visible, as on GET /dashboard.
		if lead["activeClients"] != office["activeClients"] {
			t.Fatalf("clients differ: %v vs %v", lead["activeClients"], office["activeClients"])
		}
	})

	t.Run("list_today_visits", func(t *testing.T) {
		fx := e.newTeamScopeTenant(t)
		visits := func(token string) []any {
			return e.mcpJSON(t, token, "list_today_visits", nil)["visits"].([]any)
		}
		if got := visits(fx.Tokens["teamlead"]); len(got) != 1 || got[0].(map[string]any)["employee"] != teamAName {
			t.Fatalf("team lead visits: %v", got)
		}
		if got := visits(fx.Tokens["office"]); len(got) != 2 {
			t.Fatalf("office visits: %v", got)
		}
		if got := visits(fx.Tokens["field"]); len(got) != 1 || got[0].(map[string]any)["employee"] != teamAName {
			t.Fatalf("field visits: %v", got)
		}
		if _, isErr := e.mcpTool(t, fx.Tokens["client"], "list_today_visits", nil); !isErr {
			t.Fatal("client can list visits")
		}
	})

	t.Run("a field user without employee link sees no visits", func(t *testing.T) {
		fx := e.newTeamScopeTenant(t)
		email := "unlinked@" + fx.Slug + ".test"
		e.exec(t, `INSERT INTO users (tenant_id, email, password_hash, name, role, team) VALUES ($1,$2,$3,'unlinked','field','Team A')`, fx.ID, email, e.hash)
		out := e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})
		if got := e.mcpJSON(t, out["token"].(string), "list_today_visits", nil)["visits"].([]any); len(got) != 0 {
			t.Fatalf("unlinked field user got visits: %v", got)
		}
	})

	t.Run("plan_visit", func(t *testing.T) {
		fx := e.newTeamScopeTenant(t)
		plan := func(token, employee string) (string, bool) {
			return e.mcpTool(t, token, "plan_visit", map[string]any{
				"clientName": "Kunde", "employeeName": employee, "weekday": 3, "startTime": "08:00", "endTime": "09:00"})
		}
		assignments := func(employee string) string {
			return e.scalar(t, `SELECT count(*)::text FROM assignments WHERE employee_id=$1`, employee)
		}
		if text, isErr := plan(fx.Tokens["teamlead"], teamBName); !isErr {
			t.Fatalf("team lead planned a visit for another team: %s", text)
		}
		if assignments(fx.teamBEmployee) != "0" {
			t.Fatal("assignment for Team B was created")
		}
		if text, isErr := plan(fx.Tokens["teamlead"], teamAName); isErr {
			t.Fatalf("team lead could not plan for the own team: %s", text)
		}
		if text, isErr := plan(fx.Tokens["office"], teamBName); isErr {
			t.Fatalf("office could not plan for another team: %s", text)
		}
		if assignments(fx.EmployeeID) != "1" || assignments(fx.teamBEmployee) != "1" {
			t.Fatal("permitted plans did not run")
		}
		e.exec(t, `UPDATE employees SET exit_date=CURRENT_DATE + 30 WHERE id=$1`, fx.EmployeeID)
		if text, isErr := plan(fx.Tokens["office"], teamAName); !isErr || !strings.Contains(text, "scheidet am") {
			t.Fatalf("open-ended series planned for a leaving employee: %s", text)
		}
	})

	t.Run("field and client keep their tools", func(t *testing.T) {
		fx := e.newTeamScopeTenant(t)
		for _, tool := range []string{"approve_absence", "approve_travel_statement", "plan_visit", "list_trips", "dashboard_summary"} {
			for _, role := range []string{"field", "client"} {
				text, isErr := e.mcpTool(t, fx.Tokens[role], tool, map[string]any{"employeeName": teamAName})
				if !isErr || !strings.Contains(text, "not available") {
					t.Fatalf("%s may call %s: %s", role, tool, text)
				}
			}
		}
		e.mcpJSON(t, fx.Tokens["field"], "whoami", nil)
		e.mcpJSON(t, fx.Tokens["client"], "whoami", nil)
	})
}
