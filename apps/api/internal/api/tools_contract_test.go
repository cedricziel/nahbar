package api

import (
	"encoding/json"
	"maps"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestEveryToolHasAGermanTitle(t *testing.T) {
	for _, tool := range allTools() {
		if strings.TrimSpace(tool.Title) == "" {
			t.Errorf("%s: a tool needs a Title for its annotations", tool.Name)
		}
		if tool.Idempotent && !tool.Write {
			t.Errorf("%s: Idempotent is only meaningful for write tools", tool.Name)
		}
	}
}

// Anthropic and OpenAI reject tool schemas with a combinator at the root, and
// MCP clients pass the schema on, so every root must be a plain object.
func TestToolSchemasAreAPlainObjectAtTheRoot(t *testing.T) {
	for _, tool := range allTools() {
		if tool.InputSchema["type"] != "object" {
			t.Errorf("%s: root type is %v, want object", tool.Name, tool.InputSchema["type"])
		}
		for _, keyword := range []string{"anyOf", "oneOf", "allOf", "not", "enum"} {
			if _, has := tool.InputSchema[keyword]; has {
				t.Errorf("%s: root inputSchema must not use %s", tool.Name, keyword)
			}
		}
	}
}

func TestWriteToolsNeedANameOrAnID(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	plan := map[string]any{"weekday": 3, "startTime": "08:00", "endTime": "09:00"}
	for tool, args := range map[string]map[string]any{
		"approve_absence":          {},
		"approve_travel_statement": {},
		"plan_visit":               merge(plan, map[string]any{"employeeName": teamAName}),
	} {
		text, isErr := e.mcpTool(t, fx.Tokens["office"], tool, args)
		if !isErr || !strings.Contains(text, "erforderlich") {
			t.Errorf("%s without a name or ID: err=%v %s", tool, isErr, text)
		}
	}
	if text, isErr := e.mcpTool(t, fx.Tokens["office"], "plan_visit", merge(plan, map[string]any{"clientName": "Kunde"})); !isErr || !strings.Contains(text, "employeeId") {
		t.Errorf("plan_visit without an employee: err=%v %s", isErr, text)
	}
}

func TestStructuredResultAlwaysIsAnObject(t *testing.T) {
	object := map[string]any{"count": 2}
	if got := structuredResult(object); !reflect.DeepEqual(got, object) {
		t.Fatalf("object result: %v", got)
	}
	if got := structuredResult([]string{"a"}); !reflect.DeepEqual(got, map[string]any{"result": []string{"a"}}) {
		t.Fatalf("array result: %v", got)
	}
}

// Story: mcp-schnittstelle: Annotationen eines schreibenden Tools
func TestMCPToolsListCarriesAnnotations(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	out := e.expect(t, 200, "POST", "/mcp", fx.Tokens["office"], map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"})
	tools := out["result"].(map[string]any)["tools"].([]any)
	if len(tools) != len(toolsFor(legacyCaller("office"))) {
		t.Fatalf("office sees %d tools", len(tools))
	}
	want := map[string]map[string]any{
		"list_clients":    {"readOnlyHint": true, "destructiveHint": false, "idempotentHint": true},
		"approve_absence": {"readOnlyHint": false, "destructiveHint": false, "idempotentHint": true},
		"plan_visit":      {"readOnlyHint": false, "destructiveHint": false, "idempotentHint": false},
	}
	for _, raw := range tools {
		tool := raw.(map[string]any)
		name := tool["name"].(string)
		a, ok := tool["annotations"].(map[string]any)
		if !ok || a["title"] == nil || a["title"] == "" || a["openWorldHint"] != false {
			t.Fatalf("%s: incomplete annotations: %v", name, tool["annotations"])
		}
		for hint, value := range want[name] {
			if a[hint] != value {
				t.Errorf("%s: %s = %v, want %v", name, hint, a[hint], value)
			}
		}
	}
}

// Story: mcp-schnittstelle: Ergebnis als Objekt
func TestMCPToolCallReturnsStructuredContent(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	result := e.mcpCall(t, fx.Tokens["office"], "list_clients", nil)
	structured, ok := result["structuredContent"].(map[string]any)
	if !ok {
		t.Fatalf("no structuredContent object: %v", result)
	}
	var fromText map[string]any
	text := result["content"].([]any)[0].(map[string]any)["text"].(string)
	if err := json.Unmarshal([]byte(text), &fromText); err != nil || !reflect.DeepEqual(fromText, structured) {
		t.Fatalf("text %q and structuredContent %v differ (%v)", text, structured, err)
	}
	if structured["count"].(float64) != 1 {
		t.Fatalf("structuredContent: %v", structured)
	}
	if failed := e.mcpCall(t, fx.Tokens["office"], "approve_absence", map[string]any{}); failed["isError"] != true || failed["structuredContent"] != nil {
		t.Fatalf("a tool error carries no structuredContent: %v", failed)
	}
}

func TestReadToolsReturnIDsToFollowUp(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	office := fx.Tokens["office"]
	e.exec(t, `UPDATE clients SET budget_cents=1000, start_date=CURRENT_DATE WHERE id=$1`, fx.ClientID)
	e.addVisit(t, tenantFx{ID: fx.ID, ServiceID: fx.ServiceID, EmployeeID: fx.EmployeeID}, fx.ClientID, "completed", time.Now(), 60)
	e.exec(t, `INSERT INTO invoices (tenant_id, client_id, number, period_start, period_end, status, subtotal_cents, total_cents, issued_at)
		VALUES ($1,$2,'R-1','2030-01-01','2030-01-31','issued',5000,5000,now())`, fx.ID, fx.ClientID)

	first := func(tool, list string) map[string]any {
		t.Helper()
		items := e.mcpJSON(t, office, tool, nil)[list].([]any)
		if len(items) == 0 {
			t.Fatalf("%s returned nothing", tool)
		}
		return items[0].(map[string]any)
	}
	if got := first("list_clients", "clients")["id"]; got != fx.ClientID {
		t.Fatalf("list_clients id %v, want %s", got, fx.ClientID)
	}
	if got := first("budget_warnings", "warnings")["id"]; got != fx.ClientID {
		t.Fatalf("budget_warnings id %v, want %s", got, fx.ClientID)
	}
	if got := first("list_open_invoices", "invoices")["id"]; got == nil || got == "" {
		t.Fatal("list_open_invoices has no id")
	}
	visit := first("list_today_visits", "visits")
	for _, key := range []string{"id", "clientId", "employeeId"} {
		if visit[key] == nil || visit[key] == "" {
			t.Fatalf("list_today_visits lacks %s: %v", key, visit)
		}
	}
	absences := e.mcpJSON(t, office, "list_pending_absences", nil)["absences"].([]any)
	for _, a := range absences {
		if a.(map[string]any)["employeeId"] == nil {
			t.Fatalf("list_pending_absences lacks employeeId: %v", a)
		}
	}
	who := e.mcpJSON(t, fx.Tokens["field"], "whoami", nil)
	if who["employeeId"] != fx.EmployeeID || who["userId"] == "" {
		t.Fatalf("whoami lacks ids: %v", who)
	}
}

// ambiguityFx adds a second record to every name the write tools resolve, so
// "Erika", "Kunde" and "asse" each match two records.
type ambiguityFx struct {
	teamScopeFx
	otherEmployee, otherClient, otherPayer string
	otherAbsence, otherStatement           string
}

func (e *itEnv) newAmbiguityTenant(t *testing.T) ambiguityFx {
	t.Helper()
	fx := ambiguityFx{teamScopeFx: e.newTeamScopeTenant(t)}
	fx.otherEmployee = e.scalar(t, `INSERT INTO employees (tenant_id, first_name, last_name, employment_type, weekly_hours, team)
		VALUES ($1,'Erika','Mustermann','part_time',20,'Team A') RETURNING id::text`, fx.ID)
	fx.otherAbsence = e.scalar(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days)
		VALUES ($1,$2,'vacation','2030-07-01','2030-07-01',1) RETURNING id::text`, fx.ID, fx.otherEmployee)
	fx.otherStatement = e.scalar(t, `INSERT INTO travel_statements (tenant_id, employee_id, period_start, period_end, total_cents, status)
		VALUES ($1,$2,'2030-05-01','2030-05-31',900,'submitted') RETURNING id::text`, fx.ID, fx.otherEmployee)
	fx.otherClient = e.scalar(t, `INSERT INTO clients (tenant_id, first_name, last_name, birth_date, payer_id, budget_cents, insurance_number)
		VALUES ($1,'Karla','Kunde','1941-01-01',$2,100000,'B123456780') RETURNING id::text`, fx.ID, fx.PayerID)
	fx.otherPayer = e.scalar(t, `INSERT INTO payers (tenant_id, name, type) VALUES ($1,'Ersatzkasse','pflegekasse') RETURNING id::text`, fx.ID)
	return fx
}

// Story: mcp-schnittstelle: Mehrdeutiger Name
// Story: assistent: Mehrdeutiger Name im Schreib-Tool
func TestWriteToolsRefuseAnAmbiguousNameAndListTheCandidates(t *testing.T) {
	e := newEnv(t)
	fx := e.newAmbiguityTenant(t)
	office := fx.Tokens["office"]

	refused := func(tool string, args map[string]any, wantIDs ...string) {
		t.Helper()
		text, isErr := e.mcpTool(t, office, tool, args)
		if !isErr {
			t.Fatalf("%s picked one of several matches: %s", tool, text)
		}
		for _, id := range wantIDs {
			if !strings.Contains(text, id) {
				t.Errorf("%s: candidate %s is not listed: %s", tool, id, text)
			}
		}
	}
	refused("approve_absence", map[string]any{"employeeName": "Erika"}, fx.absenceA, fx.otherAbsence, fx.EmployeeID, fx.otherEmployee)
	refused("approve_travel_statement", map[string]any{"employeeName": "Erika"}, fx.statementA, fx.otherStatement)
	plan := map[string]any{"weekday": 3, "startTime": "08:00", "endTime": "09:00"}
	refused("plan_visit", merge(plan, map[string]any{"clientName": "Kunde", "employeeName": teamAName}), fx.ClientID, fx.otherClient)
	refused("plan_visit", merge(plan, map[string]any{"clientId": fx.ClientID, "employeeName": "Erika"}), fx.EmployeeID, fx.otherEmployee)
	refused("create_client", map[string]any{"firstName": "Neu", "lastName": "Kunde", "careLevel": 2, "city": "Bonn", "payerName": "asse"}, fx.PayerID, fx.otherPayer)

	if e.scalar(t, `SELECT count(*)::text FROM absences WHERE tenant_id=$1 AND status='approved'`, fx.ID) != "0" ||
		e.scalar(t, `SELECT count(*)::text FROM travel_statements WHERE tenant_id=$1 AND status='approved'`, fx.ID) != "0" ||
		e.scalar(t, `SELECT count(*)::text FROM assignments WHERE tenant_id=$1`, fx.ID) != "0" ||
		e.scalar(t, `SELECT count(*)::text FROM clients WHERE tenant_id=$1 AND last_name='Kunde' AND first_name='Neu'`, fx.ID) != "0" {
		t.Fatal("an ambiguous call changed data")
	}

	// An exact name still wins over a longer name that contains it.
	e.mcpJSON(t, office, "approve_absence", map[string]any{"employeeName": "Erika Muster"})
	if e.scalar(t, `SELECT status FROM absences WHERE id=$1`, fx.absenceA) != "approved" {
		t.Fatal("exact name did not resolve")
	}
}

func merge(a, b map[string]any) map[string]any {
	out := maps.Clone(a)
	maps.Copy(out, b)
	return out
}

// Story: mcp-schnittstelle: Aufruf per ID
// Story: assistent: Mehrdeutiger Name im Schreib-Tool
func TestWriteToolsAcceptIDs(t *testing.T) {
	e := newEnv(t)
	fx := e.newAmbiguityTenant(t)
	office := fx.Tokens["office"]

	e.mcpJSON(t, office, "approve_absence", map[string]any{"employeeId": fx.otherEmployee})
	if e.scalar(t, `SELECT status FROM absences WHERE id=$1`, fx.otherAbsence) != "approved" {
		t.Fatal("approve_absence by employeeId did not approve")
	}
	e.mcpJSON(t, office, "approve_absence", map[string]any{"absenceId": fx.absenceA})
	if e.scalar(t, `SELECT status FROM absences WHERE id=$1`, fx.absenceA) != "approved" {
		t.Fatal("approve_absence by absenceId did not approve")
	}

	e.mcpJSON(t, office, "approve_travel_statement", map[string]any{"statementId": fx.otherStatement})
	if e.scalar(t, `SELECT status FROM travel_statements WHERE id=$1`, fx.otherStatement) != "approved" {
		t.Fatal("approve_travel_statement by statementId did not approve")
	}
	e.mcpJSON(t, office, "approve_travel_statement", map[string]any{"employeeId": fx.EmployeeID})
	if e.scalar(t, `SELECT status FROM travel_statements WHERE id=$1`, fx.statementA) != "approved" {
		t.Fatal("approve_travel_statement by employeeId did not approve")
	}

	planned := e.mcpJSON(t, office, "plan_visit", map[string]any{
		"clientId": fx.otherClient, "employeeId": fx.otherEmployee, "weekday": 2, "startTime": "08:00", "endTime": "09:00"})
	if planned["clientId"] != fx.otherClient || planned["employeeId"] != fx.otherEmployee {
		t.Fatalf("plan_visit result lacks the resolved ids: %v", planned)
	}
	if e.scalar(t, `SELECT count(*)::text FROM assignments WHERE client_id=$1 AND employee_id=$2`, fx.otherClient, fx.otherEmployee) != "1" {
		t.Fatal("plan_visit by ids created no assignment")
	}

	created := e.mcpJSON(t, office, "create_client", map[string]any{
		"firstName": "Neu", "lastName": "Kunde", "careLevel": 2, "city": "Bonn", "payerId": fx.otherPayer})
	if e.scalar(t, `SELECT payer_id::text FROM clients WHERE id=$1`, created["id"]) != fx.otherPayer {
		t.Fatal("create_client ignored payerId")
	}
	for name, args := range map[string]map[string]any{
		"unknown payer name": {"payerName": "Gibtsnicht"},
		"unknown payer id":   {"payerId": "00000000-0000-0000-0000-000000000000"},
	} {
		if text, isErr := e.mcpTool(t, office, "create_client", merge(map[string]any{
			"firstName": "Zweiter", "lastName": "Kunde", "careLevel": 2, "city": "Bonn"}, args)); !isErr {
			t.Fatalf("create_client with %s succeeded: %s", name, text)
		}
	}
}

// Story: mcp-schnittstelle: Teamleitung und fremde ID
func TestTeamLeadCannotReachAnotherTeamByID(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	lead := fx.Tokens["teamlead"]

	for tool, args := range map[string]map[string]any{
		"approve_absence":          {"employeeId": fx.teamBEmployee},
		"approve_travel_statement": {"employeeId": fx.teamBEmployee},
		"plan_visit": {"clientId": fx.ClientID, "employeeId": fx.teamBEmployee,
			"weekday": 3, "startTime": "08:00", "endTime": "09:00"},
	} {
		if text, isErr := e.mcpTool(t, lead, tool, args); !isErr {
			t.Fatalf("team lead reached Team B through %s: %s", tool, text)
		}
	}
	if text, isErr := e.mcpTool(t, lead, "approve_travel_statement", map[string]any{"statementId": fx.statementB}); !isErr {
		t.Fatalf("team lead approved Team B's statement by id: %s", text)
	}
	if e.scalar(t, `SELECT count(*)::text FROM absences WHERE id=$1 AND status='requested'`, fx.absenceB) != "1" ||
		e.scalar(t, `SELECT status FROM travel_statements WHERE id=$1`, fx.statementB) != "submitted" ||
		e.scalar(t, `SELECT count(*)::text FROM assignments WHERE employee_id=$1`, fx.teamBEmployee) != "0" {
		t.Fatal("Team B changed")
	}
	// A candidate list must not leak Team B either.
	e.exec(t, `UPDATE employees SET first_name='Erika', last_name='Mustermann' WHERE id=$1`, fx.teamBEmployee)
	text, isErr := e.mcpTool(t, lead, "approve_absence", map[string]any{"employeeName": "Erika"})
	if isErr || strings.Contains(text, fx.absenceB) {
		t.Fatalf("team lead's name lookup saw Team B (err=%v): %s", isErr, text)
	}
}
