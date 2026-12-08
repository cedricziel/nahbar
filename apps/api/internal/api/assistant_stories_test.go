package api

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// chatRules asks the rule-based assistant, which answers when no model is configured.
func (e *itEnv) chatRules(t *testing.T, token, message string) map[string]any {
	t.Helper()
	return e.expect(t, 200, "POST", "/api/v1/assistant/chat", token, map[string]string{"message": message})
}

func firstToolCall(t *testing.T, out map[string]any) map[string]any {
	t.Helper()
	calls, _ := out["toolCalls"].([]any)
	if len(calls) == 0 {
		t.Fatalf("no tool call in %v", out)
	}
	return calls[0].(map[string]any)
}

// confirmViaModel has the model propose a write and confirms it as the same user.
func (e *itEnv) confirmViaModel(t *testing.T, token, tool, args string) map[string]any {
	t.Helper()
	call := e.withLLM(newFakeLLM(t, toolCallReply([2]string{tool, args}), textReply("Bitte bestätigen.")))
	code, out := call(t, "POST", "/api/v1/assistant/chat", token, map[string]string{"message": "Mach das"})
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

// Story: assistent: Feldkraft fragt nach Budgets
func TestAssistantRefusesBudgetsToFieldStaffAndNamesTheirTools(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)

	out := e.chatRules(t, fx.Tokens["field"], "Zeige die Budget-Warnungen")

	call := firstToolCall(t, out)
	if call["name"] != "budget_warnings" || call["error"] == nil || call["result"] != nil {
		t.Fatalf("budget_warnings ran for a field user: %v", call)
	}
	reply := out["reply"].(string)
	_, list, found := strings.Cut(reply, "Verfügbar sind: ")
	if !found {
		t.Fatalf("the refusal does not name the available tools: %s", reply)
	}
	got := strings.Split(strings.TrimSuffix(list, "."), ", ")
	slices.Sort(got)
	if !slices.Equal(got, fieldToolNames) {
		t.Fatalf("named tools %v, want %v", got, fieldToolNames)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action='assistant.tool'`, fx.ID); n != "0" {
		t.Fatalf("a refused call was audited as executed (%s rows)", n)
	}
}

// Story: assistent: Büro fragt nach Budgets
func TestAssistantShowsBudgetWarningsToOffice(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	// 27 h at 30 EUR, not billed yet: 81 % of the 1000 EUR accrued since the client started this month.
	e.exec(t, `UPDATE clients SET start_date=date_trunc('month', CURRENT_DATE) WHERE id=$1`, fx.ClientID)
	e.addCompletedVisit(t, fx.tenantFx, fx.EmployeeID, time.Now().Format("2006-01-02")+" 06:00+00", 27*60)

	out := e.chatRules(t, fx.Tokens["office"], "Zeige die Budget-Warnungen")

	call := firstToolCall(t, out)
	if call["name"] != "budget_warnings" || call["error"] != nil {
		t.Fatalf("budget_warnings did not run: %v", call)
	}
	warnings := call["result"].(map[string]any)["warnings"].([]any)
	if len(warnings) != 1 || warnings[0].(map[string]any)["name"] != "Karl Kunde" {
		t.Fatalf("warnings: %v", warnings)
	}
	if !strings.Contains(out["reply"].(string), "Karl Kunde") {
		t.Fatalf("the reply does not show the affected client: %v", out["reply"])
	}
}

// Story: assistent: Feldkraft fragt nach heutigen Einsätzen
func TestAssistantListsOnlyTheOwnVisitsOfFieldStaff(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)

	out := e.chatRules(t, fx.Tokens["field"], "Welche Einsätze habe ich heute?")

	call := firstToolCall(t, out)
	if call["name"] != "list_today_visits" || call["error"] != nil {
		t.Fatalf("tool call: %v", call)
	}
	visits := call["result"].(map[string]any)["visits"].([]any)
	if len(visits) != 1 || visits[0].(map[string]any)["employee"] != teamAName {
		t.Fatalf("a field user sees %v, want only the own visit of %s", visits, teamAName)
	}
	if strings.Contains(out["reply"].(string), "10:00") {
		t.Fatalf("the reply mentions the visit of %s: %v", teamBName, out["reply"])
	}
}

// Story: assistent: Fremder Mandant
func TestAssistantDoesNotReachDataOfAnotherTenant(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTeamScopeTenant(t), e.newTeamScopeTenant(t)
	e.exec(t, `UPDATE clients SET last_name='Fremdtraeger' WHERE id=$1`, b.ClientID)
	e.addInvoice(t, b.tenantFx, b.EmployeeID, "issued", 7700)
	office := a.Tokens["office"]

	for _, message := range []string{"Zeige alle Kunden", "Zeige offene Rechnungen", "Welche Einsätze sind heute?", "Zeige Urlaubsanträge"} {
		raw, _ := json.Marshal(e.chatRules(t, office, message))
		if strings.Contains(string(raw), "Fremdtraeger") || strings.Contains(string(raw), b.absenceA) || strings.Contains(string(raw), b.EmployeeID) {
			t.Fatalf("%q returned data of the other tenant: %s", message, raw)
		}
	}
	if out := e.mcpJSON(t, office, "list_open_invoices", nil); out["invoices"] != nil && len(out["invoices"].([]any)) != 0 {
		t.Fatalf("tenant A sees the invoice of tenant B: %v", out)
	}
	if text, isErr := e.mcpTool(t, office, "approve_absence", map[string]any{"absenceId": b.absenceA}); !isErr {
		t.Fatalf("tenant A approved an absence of tenant B: %s", text)
	}
	if got := e.scalar(t, `SELECT status FROM absences WHERE id=$1`, b.absenceA); got != "requested" {
		t.Fatalf("the absence of tenant B is %s", got)
	}
}

// Story: assistent: Aufruf protokollieren
func TestAssistantAuditsAnApprovalWithUserToolAndRecord(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	user := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office'`, fx.ID)

	out := e.chatRules(t, fx.Tokens["office"], "Genehmige den Urlaub von "+teamAName)

	if call := firstToolCall(t, out); call["name"] != "approve_absence" || call["error"] != nil {
		t.Fatalf("tool call: %v", call)
	}
	row := e.scalar(t, `SELECT user_id::text || '|' || role || '|' || (before->>'tool') || '|' || (after->>'id')
		FROM audit_log WHERE tenant_id=$1 AND action='assistant.tool' AND before->>'tool'='approve_absence'`, fx.ID)
	if want := user + "|buero|approve_absence|" + fx.absenceA; row != want {
		t.Fatalf("audit entry %q, want %q", row, want)
	}
}

// Story: assistent: Unbekanntes Tool
func TestUnknownToolIsAnErrorAndRunsNothing(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	office := fx.Tokens["office"]
	executed := func() string {
		return e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action='assistant.tool'`, fx.ID)
	}

	if text, isErr := e.mcpTool(t, office, "approve_everything", map[string]any{"absenceId": fx.absenceA}); !isErr || !strings.Contains(text, "unknown tool") {
		t.Fatalf("MCP: err=%v %s", isErr, text)
	}
	call := e.withLLM(newFakeLLM(t, toolCallReply([2]string{"approve_everything", fmt.Sprintf(`{"absenceId":%q}`, fx.absenceA)}), textReply("Das gibt es nicht.")))
	_, out := call(t, "POST", "/api/v1/assistant/chat", office, map[string]string{"message": "Genehmige alles"})
	if c := out["toolCalls"].([]any)[0].(map[string]any); c["error"] == nil || c["result"] != nil || len(out["pendingActions"].([]any)) != 0 {
		t.Fatalf("assistant: %v", out)
	}
	if executed() != "0" || e.absenceRow(t, fx.absenceA) != "requested||false|false" {
		t.Fatalf("an unknown tool changed something (%s executions, absence %s)", executed(), e.absenceRow(t, fx.absenceA))
	}
}

// Story: assistent: Tool mit Schema aufrufen
func TestToolsRefuseAMissingRequiredArgumentWithAReadableMessage(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	checked := 0
	for _, tool := range allTools() {
		required, _ := tool.InputSchema["required"].([]string)
		if len(required) == 0 || !tool.Allowed(grantsOf(legacyCaller("office"))) {
			continue
		}
		checked++
		text, isErr := e.mcpTool(t, fx.Tokens["office"], tool.Name, map[string]any{})
		if !isErr || strings.TrimSpace(text) == "" {
			t.Errorf("%s without %v: err=%v %q", tool.Name, required, isErr, text)
			continue
		}
	}
	if checked == 0 {
		t.Fatal("no tool declares a required argument")
	}
}

// Story: assistent: Kunde fragt nach eigenen Rechnungen
func TestClientQuestionsRunTheClientToolsOnOwnData(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.addClient(t, fx)
	invoice := func(clientID, number string) string {
		return e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, number, period_start, period_end, status, subtotal_cents, total_cents)
			VALUES ($1,$2,$3,'2030-03-01','2030-03-31','issued',5000,5000) RETURNING id::text`, fx.ID, clientID, number)
	}
	own := invoice(fx.ClientID, "R-1")
	invoice(other, "R-2")
	ownVisit := e.addVisitOn(t, fx, fx.ClientID, fx.EmployeeID, 1, true)
	e.addVisitOn(t, fx, other, fx.EmployeeID, 1, true)

	ask := func(message, tool string) map[string]any {
		t.Helper()
		call := e.withLLM(newFakeLLM(t, toolCallReply([2]string{tool, "{}"}), textReply("Hier sind deine Daten.")))
		code, out := call(t, "POST", "/api/v1/assistant/chat", fx.Tokens["client"], map[string]string{"message": message})
		if code != 200 {
			t.Fatalf("chat: %d %v", code, out)
		}
		c := firstToolCall(t, out)
		if c["name"] != tool || c["error"] != nil {
			t.Fatalf("%s: %v", message, c)
		}
		return c["result"].(map[string]any)
	}
	if got := ids(t, ask("Wo sind meine Rechnungen?", "list_my_invoices"), "invoices"); !sameSet(got, own) {
		t.Fatalf("invoices %v, want only %s", got, own)
	}
	if got := ids(t, ask("Wann kommt der nächste Einsatz?", "list_my_visits"), "visits"); !sameSet(got, ownVisit) {
		t.Fatalf("visits %v, want only %s", got, ownVisit)
	}
}

// Story: assistent: Kunde fragt nach eigenen Rechnungen
func TestClientQuestionsRouteToTheClientToolsWithoutAModel(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.addClient(t, fx)
	invoice := func(clientID, number string) string {
		return e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, number, period_start, period_end, status, subtotal_cents, total_cents)
			VALUES ($1,$2,$3,'2030-03-01','2030-03-31','issued',5000,5000) RETURNING id::text`, fx.ID, clientID, number)
	}
	own := invoice(fx.ClientID, "R-1")
	invoice(other, "R-2")
	ownVisit := e.addVisitOn(t, fx, fx.ClientID, fx.EmployeeID, 1, true)
	e.addVisitOn(t, fx, other, fx.EmployeeID, 1, true)

	for _, tc := range []struct{ message, tool, key, want string }{
		{"Wo sind meine Rechnungen?", "list_my_invoices", "invoices", own},
		{"Wann kommt der nächste Einsatz?", "list_my_visits", "visits", ownVisit},
	} {
		call := firstToolCall(t, e.chatRules(t, fx.Tokens["client"], tc.message))
		if call["name"] != tc.tool || call["error"] != nil {
			t.Fatalf("%s: %v", tc.message, call)
		}
		if got := ids(t, call["result"].(map[string]any), tc.key); !sameSet(got, tc.want) {
			t.Fatalf("%s: %v, want only %s", tc.message, got, tc.want)
		}
	}
}

// Story: assistent: Feldkraft bleibt bei den eigenen Daten
func TestFieldStaffCannotChangeForeignAbsencesOrStatementsThroughTheAssistant(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	field := fx.Tokens["field"]
	foreignDraft := e.addStatement(t, fx.ID, fx.teamBEmployee, "draft")
	ownDraft := e.addStatement(t, fx.ID, fx.EmployeeID, "draft")
	ownAbsence := e.addAbsence(t, fx.ID, fx.EmployeeID, "approved", "2030-09-02", "2030-09-03", 2)
	foreignBefore := e.statementRow(t, foreignDraft)

	for name, c := range map[string]struct{ tool, args string }{
		"cancel_absence":          {"cancel_absence", fmt.Sprintf(`{"absenceId":%q}`, fx.absenceB)},
		"submit_travel_statement": {"submit_travel_statement", fmt.Sprintf(`{"statementId":%q}`, foreignDraft)},
	} {
		if call := e.confirmViaModel(t, field, c.tool, c.args); call["error"] == nil {
			t.Fatalf("%s: confirming changed a foreign record: %v", name, call)
		}
	}
	if e.absenceRow(t, fx.absenceB) != "requested||false|false" || e.statementRow(t, foreignDraft) != foreignBefore {
		t.Fatalf("foreign data changed: %s / %s", e.absenceRow(t, fx.absenceB), e.statementRow(t, foreignDraft))
	}

	for name, c := range map[string]struct{ tool, args string }{
		"request_absence":         {"request_absence", `{"type":"vacation","from":"2031-05-05","to":"2031-05-06"}`},
		"cancel_absence":          {"cancel_absence", fmt.Sprintf(`{"absenceId":%q}`, ownAbsence)},
		"submit_travel_statement": {"submit_travel_statement", fmt.Sprintf(`{"statementId":%q}`, ownDraft)},
	} {
		if call := e.confirmViaModel(t, field, c.tool, c.args); call["error"] != nil {
			t.Fatalf("%s: field staff could not handle their own record: %v", name, call)
		}
	}
	if !strings.HasPrefix(e.absenceRow(t, ownAbsence), "cancelled|") || !strings.HasPrefix(e.statementRow(t, ownDraft), "submitted|") {
		t.Fatalf("own records unchanged: %s / %s", e.absenceRow(t, ownAbsence), e.statementRow(t, ownDraft))
	}
}

// Story: assistent: Mehrdeutiger Urlaubsantrag
func TestAssistantAsksWhichAbsenceIsMeantAndApprovesNone(t *testing.T) {
	e := newEnv(t)
	fx := e.newAmbiguityTenant(t)

	out := e.chatRules(t, fx.Tokens["office"], "Genehmige den Urlaub von Erika")

	call := firstToolCall(t, out)
	if call["name"] != "approve_absence" || call["error"] == nil {
		t.Fatalf("tool call: %v", call)
	}
	reply := out["reply"].(string)
	for _, candidate := range []string{fx.EmployeeID, fx.otherEmployee} {
		if !strings.Contains(reply, candidate) {
			t.Fatalf("the reply does not offer candidate %s: %s", candidate, reply)
		}
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM absences WHERE tenant_id=$1 AND status='approved'`, fx.ID); n != "0" {
		t.Fatalf("%s absences were approved", n)
	}
}

// Story: assistent: Mehrdeutiger Name im Schreib-Tool
func TestAbsenceAndStatementWriteToolsListCandidatesForAnAmbiguousName(t *testing.T) {
	e := newEnv(t)
	fx := e.newAmbiguityTenant(t)
	e.addStatement(t, fx.ID, fx.EmployeeID, "draft")
	e.addStatement(t, fx.ID, fx.otherEmployee, "draft")
	office := fx.Tokens["office"]

	for _, c := range []struct {
		tool string
		args map[string]any
	}{
		{"reject_absence", map[string]any{"employeeName": "Erika"}},
		{"cancel_absence", map[string]any{"employeeName": "Erika"}},
		{"request_absence", map[string]any{"employeeName": "Erika", "type": "other", "from": "2031-03-03", "to": "2031-03-03"}},
		{"reject_travel_statement", map[string]any{"employeeName": "Erika", "reason": "Belege"}},
		{"submit_travel_statement", map[string]any{"employeeName": "Erika"}},
	} {
		text, isErr := e.mcpTool(t, office, c.tool, c.args)
		if !isErr || !strings.Contains(text, fx.EmployeeID) || !strings.Contains(text, fx.otherEmployee) {
			t.Errorf("%s: err=%v, candidates missing: %s", c.tool, isErr, text)
		}
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM absences WHERE tenant_id=$1 AND status IN ('rejected','cancelled')`, fx.ID); n != "0" {
		t.Fatalf("%s absences changed", n)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM travel_statements WHERE tenant_id=$1 AND status='draft'`, fx.ID); n != "2" {
		t.Fatalf("%s of 2 draft statements are left", n)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM travel_statements WHERE tenant_id=$1 AND status='rejected'`, fx.ID); n != "0" {
		t.Fatalf("%s statements were rejected", n)
	}
}

// Story: assistent: Rechnung wird nur vorgemerkt
func TestIssuingAnInvoiceThroughTheModelNeedsTheUsersConfirmation(t *testing.T) {
	e := newEnv(t)
	fx := e.newVisitToolsTenant(t)
	invoice := e.draftInvoiceFor(t, fx.tenantFx, fx.ClientID)
	args := fmt.Sprintf(`{"invoiceId":%q}`, invoice)

	call := e.withLLM(newFakeLLM(t, toolCallReply([2]string{"issue_invoice", args}), textReply("Bitte bestätigen.")))
	code, out := call(t, "POST", "/api/v1/assistant/chat", fx.Tokens["office"], map[string]string{"message": "Stelle die Rechnung aus"})
	pending, _ := out["pendingActions"].([]any)
	if code != 200 || len(pending) != 1 || pending[0].(map[string]any)["tool"] != "issue_invoice" {
		t.Fatalf("chat: %d %v", code, out)
	}
	if got := e.invoiceStatus(t, invoice); got != "draft" {
		t.Fatalf("the invoice is %s before the user confirmed", got)
	}

	code, confirmed := call(t, "POST", "/api/v1/assistant/confirm", fx.Tokens["office"], map[string]string{"id": pending[0].(map[string]any)["id"].(string)})
	if code != 200 || confirmed["toolCall"].(map[string]any)["error"] != nil || e.invoiceStatus(t, invoice) != "issued" {
		t.Fatalf("confirm: %d %v, invoice %s", code, confirmed, e.invoiceStatus(t, invoice))
	}
}

// Story: assistent: Modell nicht erreichbar nach ausgeführtem Tool
func TestAssistantReportsExecutedToolsAndDoesNotRetryWhenTheModelFailsAfterwards(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	fake := newFakeLLM(t, toolCallReply([2]string{"whoami", "{}"}), cannedReply{500, "down"})
	call := e.withLLM(fake)

	code, out := call(t, "POST", "/api/v1/assistant/chat", fx.Tokens["office"], map[string]string{"message": "Genehmige den Urlaub von " + teamAName})

	if code != 200 || out["mode"] != "llm" {
		t.Fatalf("chat: %d %v (the rule-based router must not answer after a tool ran)", code, out)
	}
	calls := out["toolCalls"].([]any)
	if len(calls) != 1 || calls[0].(map[string]any)["name"] != "whoami" {
		t.Fatalf("the executed tool is not reported: %v", calls)
	}
	if !strings.Contains(out["reply"].(string), "ausgeführten Aktionen") {
		t.Fatalf("reply: %v", out["reply"])
	}
	if len(fake.requests) != 2 {
		t.Fatalf("the model was asked %d times, want no second attempt", len(fake.requests))
	}
	if e.absenceRow(t, fx.absenceA) != "requested||false|false" {
		t.Fatal("the router ran the approval after the model failed")
	}
}
