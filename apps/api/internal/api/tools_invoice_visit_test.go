package api

import (
	"strings"
	"testing"
	"time"
)

// draftInvoiceFor bills one signed March visit of the client and returns the draft.
func (e *itEnv) draftInvoiceFor(t *testing.T, fx tenantFx, clientID string) string {
	t.Helper()
	e.setBankDetails(t, fx.ID)
	e.addVisit(t, fx, clientID, "completed", march, 60)
	return e.expect(t, 201, "POST", "/api/v1/invoices/generate", fx.Tokens["office"], generateMarch(clientID))["id"].(string)
}

func (e *itEnv) addNamedEmployee(t *testing.T, tenantID, first, last, team string) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO employees (tenant_id, first_name, last_name, employment_type, weekly_hours, team)
		VALUES ($1,$2,$3,'part_time',20,$4) RETURNING id::text`, tenantID, first, last, team)
}

// auditAfter is the after image of the audit entry an action wrote for an entity.
func (e *itEnv) auditAfter(t *testing.T, tenantID, action, entityID string) string {
	t.Helper()
	return e.scalar(t, `SELECT COALESCE(after::text,'') FROM audit_log WHERE tenant_id=$1 AND action=$2 AND entity_id::text=$3
		ORDER BY created_at DESC LIMIT 1`, tenantID, action, entityID)
}

func (e *itEnv) invoiceStatus(t *testing.T, id string) string {
	t.Helper()
	return e.scalar(t, `SELECT status FROM invoices WHERE id=$1`, id)
}

func TestIssueInvoiceTool(t *testing.T) {
	e := newEnv(t)

	t.Run("issues a draft like the REST action and audits it", func(t *testing.T) {
		fx := e.newTenant(t)
		id := e.draftInvoiceFor(t, fx, fx.ClientID)
		out := e.mcpJSON(t, fx.Tokens["office"], "issue_invoice", map[string]any{"invoiceId": id})
		if out["status"] != "issued" || out["number"] == "" || out["id"] != id {
			t.Fatalf("result: %v", out)
		}
		if e.invoiceStatus(t, id) != "issued" {
			t.Fatal("draft was not issued")
		}
		after := e.auditAfter(t, fx.ID, "issue", id)
		if !strings.Contains(after, `"status": "issued"`) || !strings.Contains(after, out["number"].(string)) {
			t.Fatalf("issue audit: %s", after)
		}
		if text, isErr := e.mcpTool(t, fx.Tokens["office"], "issue_invoice", map[string]any{"invoiceId": id}); !isErr {
			t.Fatalf("issuing an issued invoice: %s", text)
		}
		if got := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action='issue'`, fx.ID); got != "1" {
			t.Fatalf("%s issue audit entries after a refused repetition", got)
		}
	})

	t.Run("pdl may issue, teamlead field and client may not", func(t *testing.T) {
		fx := e.newTenant(t)
		id := e.draftInvoiceFor(t, fx, fx.ClientID)
		for _, role := range []string{"teamlead", "field", "client"} {
			if text, isErr := e.mcpTool(t, fx.Tokens[role], "issue_invoice", map[string]any{"invoiceId": id}); !isErr {
				t.Fatalf("%s issued an invoice: %s", role, text)
			}
		}
		if e.invoiceStatus(t, id) != "draft" {
			t.Fatal("a forbidden role changed the invoice")
		}
		e.mcpJSON(t, fx.Tokens["pdl"], "issue_invoice", map[string]any{"invoiceId": id})
		if e.invoiceStatus(t, id) != "issued" {
			t.Fatal("pdl could not issue")
		}
	})

	t.Run("needs a valid invoice id of the own tenant", func(t *testing.T) {
		fx, other := e.newTenant(t), e.newTenant(t)
		foreign := e.draftInvoiceFor(t, other, other.ClientID)
		for name, args := range map[string]map[string]any{"missing": {}, "malformed": {"invoiceId": "1"}, "foreign tenant": {"invoiceId": foreign}} {
			if text, isErr := e.mcpTool(t, fx.Tokens["office"], "issue_invoice", args); !isErr {
				t.Fatalf("%s: %s", name, text)
			}
		}
		if e.invoiceStatus(t, foreign) != "draft" {
			t.Fatal("issued an invoice of another tenant")
		}
	})

	t.Run("refuses what the invoice cannot carry", func(t *testing.T) {
		fx := e.newTenant(t)
		id := e.draftInvoiceFor(t, fx, fx.ClientID)
		e.exec(t, `UPDATE tenants SET iban='' WHERE id=$1`, fx.ID)
		text, isErr := e.mcpTool(t, fx.Tokens["office"], "issue_invoice", map[string]any{"invoiceId": id})
		if !isErr || !strings.Contains(text, "Bankverbindung") || e.invoiceStatus(t, id) != "draft" {
			t.Fatalf("missing bank details: err=%v %s", isErr, text)
		}
	})

	t.Run("an assignment that does not cover the period needs confirmAssignment", func(t *testing.T) {
		fx := e.newTenant(t)
		id := e.draftInvoiceFor(t, fx, fx.ClientID)
		e.exec(t, `UPDATE clients SET assignment_valid_from='2026-03-10' WHERE id=$1`, fx.ClientID)
		text, isErr := e.mcpTool(t, fx.Tokens["office"], "issue_invoice", map[string]any{"invoiceId": id})
		if !isErr || !strings.Contains(text, "Abtretungserklärung gilt nur ab 10.03.2026") || !strings.Contains(text, "confirmAssignment") {
			t.Fatalf("unconfirmed: err=%v %s", isErr, text)
		}
		if e.invoiceStatus(t, id) != "draft" {
			t.Fatal("issued without the confirmation")
		}
		e.mcpJSON(t, fx.Tokens["office"], "issue_invoice", map[string]any{"invoiceId": id, "confirmAssignment": true})
		if after := e.auditAfter(t, fx.ID, "issue", id); !strings.Contains(after, "assignmentOverride") {
			t.Fatalf("the override is not audited: %s", after)
		}
	})

	t.Run("unsigned visits need confirmUnsigned", func(t *testing.T) {
		fx := e.newTenant(t)
		id := e.draftInvoiceFor(t, fx, fx.ClientID)
		e.exec(t, `UPDATE visits SET signature_data='' WHERE invoice_id=$1`, id)
		text, isErr := e.mcpTool(t, fx.Tokens["office"], "issue_invoice", map[string]any{"invoiceId": id})
		if !isErr || !strings.Contains(text, "ohne Unterschrift") || !strings.Contains(text, "confirmUnsigned") {
			t.Fatalf("unconfirmed: err=%v %s", isErr, text)
		}
		e.mcpJSON(t, fx.Tokens["office"], "issue_invoice", map[string]any{"invoiceId": id, "confirmUnsigned": true})
		if after := e.auditAfter(t, fx.ID, "issue", id); !strings.Contains(after, "unsignedVisits") {
			t.Fatalf("unsigned visits are not audited: %s", after)
		}
	})

	t.Run("exceeding the budget needs overrideBudget and a reason", func(t *testing.T) {
		fx := e.newTenant(t)
		id := e.draftInvoiceFor(t, fx, fx.ClientID)
		e.exec(t, `UPDATE clients SET budget_cents=1000, start_date='2026-03-01' WHERE id=$1`, fx.ClientID)
		text, isErr := e.mcpTool(t, fx.Tokens["office"], "issue_invoice", map[string]any{"invoiceId": id})
		if !isErr || !strings.Contains(text, "verfügbare Budget") || !strings.Contains(text, "overrideBudget") {
			t.Fatalf("over budget: err=%v %s", isErr, text)
		}
		if _, isErr := e.mcpTool(t, fx.Tokens["office"], "issue_invoice", map[string]any{"invoiceId": id, "overrideBudget": true}); !isErr {
			t.Fatal("an override without a reason issued the invoice")
		}
		e.mcpJSON(t, fx.Tokens["office"], "issue_invoice", map[string]any{"invoiceId": id, "overrideBudget": true, "overrideReason": "Einmalige Absprache"})
		if after := e.auditAfter(t, fx.ID, "issue", id); !strings.Contains(after, "Einmalige Absprache") {
			t.Fatalf("budget override is not audited: %s", after)
		}
	})
}

func TestMarkInvoicePaidTool(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	id := e.draftInvoiceFor(t, fx, fx.ClientID)
	office := fx.Tokens["office"]

	if text, isErr := e.mcpTool(t, office, "mark_invoice_paid", map[string]any{"invoiceId": id}); !isErr {
		t.Fatalf("a draft was marked paid: %s", text)
	}
	e.mcpJSON(t, office, "issue_invoice", map[string]any{"invoiceId": id})

	for _, role := range []string{"teamlead", "field", "client"} {
		if text, isErr := e.mcpTool(t, fx.Tokens[role], "mark_invoice_paid", map[string]any{"invoiceId": id}); !isErr {
			t.Fatalf("%s marked an invoice paid: %s", role, text)
		}
	}
	if e.invoiceStatus(t, id) != "issued" {
		t.Fatal("a forbidden role changed the invoice")
	}

	out := e.mcpJSON(t, fx.Tokens["pdl"], "mark_invoice_paid", map[string]any{"invoiceId": id, "paidOn": "2026-04-20"})
	if out["status"] != "paid" || !strings.HasPrefix(out["paidAt"].(string), "2026-04-20") {
		t.Fatalf("result: %v", out)
	}
	if got := e.scalar(t, `SELECT paid_at::date::text FROM invoices WHERE id=$1`, id); got != "2026-04-20" {
		t.Fatalf("paid_at %s", got)
	}
	if after := e.auditAfter(t, fx.ID, "pay", id); !strings.Contains(after, `"status": "paid"`) {
		t.Fatalf("pay audit: %s", after)
	}

	again := e.mcpJSON(t, office, "mark_invoice_paid", map[string]any{"invoiceId": id})
	if again["status"] != "paid" || !strings.HasPrefix(again["paidAt"].(string), "2026-04-20") {
		t.Fatalf("a repeated call changed the payment date: %v", again)
	}
	if text, isErr := e.mcpTool(t, office, "mark_invoice_paid", map[string]any{"invoiceId": id, "paidOn": "20.04.2026"}); !isErr {
		t.Fatalf("a malformed date was accepted: %s", text)
	}
}

func TestListDraftInvoicesTool(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	draft := e.draftInvoiceFor(t, fx, fx.ClientID)
	issued := e.draftInvoiceFor(t, fx, e.addClient(t, fx))
	e.expect(t, 200, "POST", "/api/v1/invoices/"+issued+"/issue", fx.Tokens["office"], nil)

	out := e.mcpJSON(t, fx.Tokens["office"], "list_draft_invoices", map[string]any{})
	invoices := out["invoices"].([]any)
	if out["count"] != 1.0 || len(invoices) != 1 {
		t.Fatalf("drafts: %v", out)
	}
	row := invoices[0].(map[string]any)
	if row["id"] != draft || row["client"] != "Karl Kunde" || row["amountCents"] != 3000.0 || row["periodStart"] != "2026-03-01" {
		t.Fatalf("draft row: %v", row)
	}
	for _, role := range []string{"teamlead", "field", "client"} {
		if _, isErr := e.mcpTool(t, fx.Tokens[role], "list_draft_invoices", map[string]any{}); !isErr {
			t.Fatalf("%s listed draft invoices", role)
		}
	}
}

// visitToolsFx is a team-scope tenant with one planned Wednesday visit of each
// team in next week; the Team A visit sits on fx.EmployeeID.
type visitToolsFx struct {
	teamScopeFx
	monday         time.Time
	visitA, visitB string
}

func (e *itEnv) newVisitToolsTenant(t *testing.T) visitToolsFx {
	t.Helper()
	fx := visitToolsFx{teamScopeFx: e.newTeamScopeTenant(t)}
	fx.monday, _, fx.visitA = rescheduleFixture(t, e, fx.tenantFx, fx.EmployeeID)
	_, _, fx.visitB = rescheduleFixture(t, e, fx.tenantFx, fx.teamBEmployee)
	return fx
}

func (fx visitToolsFx) day(offset int) string {
	return fx.monday.AddDate(0, 0, offset).Format("2006-01-02")
}

func (e *itEnv) visitState(t *testing.T, id string) string {
	t.Helper()
	return e.scalar(t, `SELECT employee_id::text || ' ' || to_char(planned_start,'YYYY-MM-DD HH24:MI') || ' ' || status FROM visits WHERE id=$1`, id)
}

func TestRescheduleVisitTool(t *testing.T) {
	e := newEnv(t)

	t.Run("moves the visit like the REST action and audits it", func(t *testing.T) {
		fx := e.newVisitToolsTenant(t)
		before := e.visitState(t, fx.visitA)
		out := e.mcpJSON(t, fx.Tokens["office"], "reschedule_visit", map[string]any{
			"visitId": fx.visitA, "date": fx.day(3), "startTime": "10:00", "endTime": "11:30"})
		if out["visit"].(map[string]any)["id"] != fx.visitA {
			t.Fatalf("result: %v", out)
		}
		if got, want := e.visitState(t, fx.visitA), fx.EmployeeID+" "+fx.day(3)+" 10:00 planned"; got != want {
			t.Fatalf("visit %q after the move, was %q, want %q", got, before, want)
		}

		// The REST action on the other team's visit leaves the same trace.
		e.expect(t, 200, "PUT", "/api/v1/visits/"+fx.visitB+"/reschedule", fx.Tokens["office"],
			map[string]any{"date": fx.day(3), "startTime": "10:00", "endTime": "11:30"})
		toolAudit := e.auditAfter(t, fx.ID, "reschedule", fx.visitA)
		restAudit := strings.ReplaceAll(e.auditAfter(t, fx.ID, "reschedule", fx.visitB), fx.teamBEmployee, fx.EmployeeID)
		if toolAudit == "" || toolAudit != restAudit {
			t.Fatalf("tool audit %s, REST audit %s", toolAudit, restAudit)
		}
	})

	t.Run("a published visit is flagged changed", func(t *testing.T) {
		fx := e.newVisitToolsTenant(t)
		e.expect(t, 200, "POST", "/api/v1/schedule/publish", fx.Tokens["office"], map[string]any{"weekStart": fx.day(0)})
		e.mcpJSON(t, fx.Tokens["pdl"], "reschedule_visit", map[string]any{"visitId": fx.visitA, "date": fx.day(4), "startTime": "09:00", "endTime": "10:00"})
		if got := e.scalar(t, `SELECT changed::text FROM visits WHERE id=$1`, fx.visitA); got != "true" {
			t.Fatalf("changed = %s", got)
		}
	})

	t.Run("a team lead reaches the own team only", func(t *testing.T) {
		fx := e.newVisitToolsTenant(t)
		lead := fx.Tokens["teamlead"]
		args := func(id string) map[string]any {
			return map[string]any{"visitId": id, "date": fx.day(3), "startTime": "10:00", "endTime": "11:00"}
		}
		before := e.visitState(t, fx.visitB)
		if text, isErr := e.mcpTool(t, lead, "reschedule_visit", args(fx.visitB)); !isErr {
			t.Fatalf("team lead moved a visit of Team B: %s", text)
		}
		if e.visitState(t, fx.visitB) != before {
			t.Fatal("the visit of Team B changed")
		}
		e.mcpJSON(t, lead, "reschedule_visit", args(fx.visitA))
		if !strings.Contains(e.visitState(t, fx.visitA), fx.day(3)+" 10:00") {
			t.Fatal("team lead could not move a visit of the own team")
		}
	})

	t.Run("field and client users may not", func(t *testing.T) {
		fx := e.newVisitToolsTenant(t)
		for _, role := range []string{"field", "client"} {
			args := map[string]any{"visitId": fx.visitA, "date": fx.day(3), "startTime": "10:00", "endTime": "11:00"}
			if text, isErr := e.mcpTool(t, fx.Tokens[role], "reschedule_visit", args); !isErr {
				t.Fatalf("%s moved a visit: %s", role, text)
			}
		}
	})

	t.Run("refuses invalid moves", func(t *testing.T) {
		fx := e.newVisitToolsTenant(t)
		office := fx.Tokens["office"]
		before := e.visitState(t, fx.visitA)
		for name, args := range map[string]map[string]any{
			"other week":       {"visitId": fx.visitA, "date": fx.day(9), "startTime": "10:00", "endTime": "11:00"},
			"end before start": {"visitId": fx.visitA, "date": fx.day(3), "startTime": "11:00", "endTime": "10:00"},
			"no times":         {"visitId": fx.visitA, "date": fx.day(3)},
			"unknown visit":    {"visitId": "00000000-0000-0000-0000-000000000000", "date": fx.day(3), "startTime": "10:00", "endTime": "11:00"},
		} {
			if text, isErr := e.mcpTool(t, office, "reschedule_visit", args); !isErr {
				t.Errorf("%s: %s", name, text)
			}
		}
		e.exec(t, `UPDATE visits SET status='completed' WHERE id=$1`, fx.visitA)
		if text, isErr := e.mcpTool(t, office, "reschedule_visit", map[string]any{"visitId": fx.visitA, "date": fx.day(3), "startTime": "10:00", "endTime": "11:00"}); !isErr {
			t.Errorf("a completed visit moved: %s", text)
		}
		e.exec(t, `UPDATE visits SET status='planned' WHERE id=$1`, fx.visitA)
		if e.visitState(t, fx.visitA) != before {
			t.Fatal("a refused move changed the visit")
		}
	})

	t.Run("an overlapping visit of the employee is a hard conflict, a soft one comes back as warning", func(t *testing.T) {
		fx := e.newVisitToolsTenant(t)
		e.exec(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents)
			VALUES ($1,$2,$3,$4,$5::date + time '10:00',$5::date + time '11:00','planned',3000)`,
			fx.ID, fx.ClientID, fx.EmployeeID, fx.ServiceID, fx.day(3))
		text, isErr := e.mcpTool(t, fx.Tokens["office"], "reschedule_visit", map[string]any{"visitId": fx.visitA, "date": fx.day(3), "startTime": "10:30", "endTime": "11:30"})
		if !isErr || !strings.Contains(text, "überschneidet sich") {
			t.Fatalf("overlap: err=%v %s", isErr, text)
		}
		e.exec(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status)
			VALUES ($1,$2,'vacation',$3,$3,1,'requested')`, fx.ID, fx.EmployeeID, fx.day(4))
		out := e.mcpJSON(t, fx.Tokens["office"], "reschedule_visit", map[string]any{"visitId": fx.visitA, "date": fx.day(4), "startTime": "09:00", "endTime": "10:00"})
		warnings, _ := out["warnings"].([]any)
		if len(warnings) != 1 || !strings.Contains(warnings[0].(string), "offener Antrag") {
			t.Fatalf("warnings: %v", out["warnings"])
		}
	})
}

func TestSubstituteVisitTool(t *testing.T) {
	e := newEnv(t)

	t.Run("hands the visit over like the REST action and audits it", func(t *testing.T) {
		fx := e.newVisitToolsTenant(t)
		sub := e.addNamedEmployee(t, fx.ID, "Sabine", "Vogt", "Team A")
		out := e.mcpJSON(t, fx.Tokens["office"], "substitute_visit", map[string]any{"visitId": fx.visitA, "employeeId": sub})
		if out["visit"].(map[string]any)["employeeId"] != sub {
			t.Fatalf("result: %v", out)
		}
		if got := e.scalar(t, `SELECT employee_id::text || ' ' || COALESCE(original_employee_id::text,'')  FROM visits WHERE id=$1`, fx.visitA); got != sub+" "+fx.EmployeeID {
			t.Fatalf("visit employee and original: %s", got)
		}

		sub2 := e.addNamedEmployee(t, fx.ID, "Tina", "Vogel", "Team B")
		e.expect(t, 200, "POST", "/api/v1/visits/"+fx.visitB+"/substitute", fx.Tokens["office"], map[string]any{"employeeId": sub2})
		toolAudit := e.auditAfter(t, fx.ID, "substitute", fx.visitA)
		restAudit := strings.ReplaceAll(e.auditAfter(t, fx.ID, "substitute", fx.visitB), sub2, sub)
		if toolAudit == "" || toolAudit != restAudit {
			t.Fatalf("tool audit %s, REST audit %s", toolAudit, restAudit)
		}
	})

	t.Run("a published visit is flagged changed", func(t *testing.T) {
		fx := e.newVisitToolsTenant(t)
		sub := e.addNamedEmployee(t, fx.ID, "Sabine", "Vogt", "Team A")
		e.expect(t, 200, "POST", "/api/v1/schedule/publish", fx.Tokens["office"], map[string]any{"weekStart": fx.day(0)})
		e.mcpJSON(t, fx.Tokens["pdl"], "substitute_visit", map[string]any{"visitId": fx.visitA, "employeeId": sub})
		if got := e.scalar(t, `SELECT changed::text FROM visits WHERE id=$1`, fx.visitA); got != "true" {
			t.Fatalf("changed = %s", got)
		}
	})

	t.Run("finds the substitute by name and lists candidates for an ambiguous one", func(t *testing.T) {
		fx := e.newVisitToolsTenant(t)
		first := e.addNamedEmployee(t, fx.ID, "Sabine", "Vogt", "Team A")
		second := e.addNamedEmployee(t, fx.ID, "Sabine", "Vogel", "Team A")
		text, isErr := e.mcpTool(t, fx.Tokens["office"], "substitute_visit", map[string]any{"visitId": fx.visitA, "employeeName": "Sabine"})
		if !isErr || !strings.Contains(text, first) || !strings.Contains(text, second) || !strings.Contains(text, "employeeId") {
			t.Fatalf("ambiguous name: err=%v %s", isErr, text)
		}
		if !strings.HasPrefix(e.visitState(t, fx.visitA), fx.EmployeeID) {
			t.Fatal("an ambiguous name moved the visit")
		}
		e.mcpJSON(t, fx.Tokens["office"], "substitute_visit", map[string]any{"visitId": fx.visitA, "employeeName": "Sabine Vogt"})
		if !strings.HasPrefix(e.visitState(t, fx.visitA), first) {
			t.Fatal("the named substitute did not take over")
		}
		for name, args := range map[string]map[string]any{
			"no substitute":     {"visitId": fx.visitB},
			"unknown name":      {"visitId": fx.visitB, "employeeName": "Nobody Atall"},
			"the same employee": {"visitId": fx.visitB, "employeeId": fx.teamBEmployee},
			"a malformed visit": {"visitId": "x", "employeeId": first},
		} {
			if text, isErr := e.mcpTool(t, fx.Tokens["office"], "substitute_visit", args); !isErr {
				t.Errorf("%s: %s", name, text)
			}
		}
	})

	t.Run("a team lead stays inside the own team", func(t *testing.T) {
		fx := e.newVisitToolsTenant(t)
		lead := fx.Tokens["teamlead"]
		own := e.addNamedEmployee(t, fx.ID, "Sabine", "Vogt", "Team A")

		before := e.visitState(t, fx.visitB)
		if text, isErr := e.mcpTool(t, lead, "substitute_visit", map[string]any{"visitId": fx.visitB, "employeeId": own}); !isErr {
			t.Fatalf("team lead reassigned a visit of Team B: %s", text)
		}
		if e.visitState(t, fx.visitB) != before {
			t.Fatal("the visit of Team B changed")
		}
		before = e.visitState(t, fx.visitA)
		for name, args := range map[string]map[string]any{
			"substitute of Team B by ID":   {"visitId": fx.visitA, "employeeId": fx.teamBEmployee},
			"substitute of Team B by name": {"visitId": fx.visitA, "employeeName": teamBName},
		} {
			if text, isErr := e.mcpTool(t, lead, "substitute_visit", args); !isErr {
				t.Fatalf("%s: %s", name, text)
			}
		}
		if e.visitState(t, fx.visitA) != before {
			t.Fatal("the visit moved to Team B")
		}
		e.mcpJSON(t, lead, "substitute_visit", map[string]any{"visitId": fx.visitA, "employeeName": "Sabine Vogt"})
		if !strings.HasPrefix(e.visitState(t, fx.visitA), own) {
			t.Fatal("team lead could not substitute inside the own team")
		}
	})

	t.Run("hard conflicts and invalid transitions are errors", func(t *testing.T) {
		fx := e.newVisitToolsTenant(t)
		busy := e.addNamedEmployee(t, fx.ID, "Sabine", "Vogt", "Team A")
		e.exec(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents)
			SELECT tenant_id, client_id, $2, service_type_id, planned_start, planned_end, 'planned', price_cents FROM visits WHERE id=$1`, fx.visitA, busy)
		text, isErr := e.mcpTool(t, fx.Tokens["office"], "substitute_visit", map[string]any{"visitId": fx.visitA, "employeeId": busy})
		if !isErr || !strings.Contains(text, "überschneidet sich") {
			t.Fatalf("overlap: err=%v %s", isErr, text)
		}
		free := e.addNamedEmployee(t, fx.ID, "Tina", "Vogel", "Team A")
		e.exec(t, `UPDATE employees SET active=false WHERE id=$1`, free)
		if text, isErr := e.mcpTool(t, fx.Tokens["office"], "substitute_visit", map[string]any{"visitId": fx.visitA, "employeeId": free}); !isErr {
			t.Fatalf("an inactive substitute took over: %s", text)
		}
		e.exec(t, `UPDATE employees SET active=true WHERE id=$1`, free)
		e.exec(t, `UPDATE visits SET status='cancelled' WHERE id=$1`, fx.visitA)
		if text, isErr := e.mcpTool(t, fx.Tokens["office"], "substitute_visit", map[string]any{"visitId": fx.visitA, "employeeId": free}); !isErr {
			t.Fatalf("a cancelled visit was reassigned: %s", text)
		}
		for _, role := range []string{"field", "client"} {
			if _, isErr := e.mcpTool(t, fx.Tokens[role], "substitute_visit", map[string]any{"visitId": fx.visitB, "employeeId": free}); !isErr {
				t.Errorf("%s reassigned a visit", role)
			}
		}
	})
}

// The assistant's model may only propose these tools; the user confirms them.
func TestInvoiceAndVisitToolsNeedConfirmationInLLMMode(t *testing.T) {
	e := newEnv(t)
	fx := e.newVisitToolsTenant(t)
	invoice := e.draftInvoiceFor(t, fx.tenantFx, fx.ClientID)
	sub := e.addNamedEmployee(t, fx.ID, "Sabine", "Vogt", "Team A")
	e.exec(t, `UPDATE invoices SET status='issued', number='RE-2026-0001', issued_at=now() WHERE id=$1`, invoice)
	paid := e.draftInvoiceFor(t, fx.tenantFx, e.addClient(t, fx.tenantFx))

	proposals := []struct{ tool, args string }{
		{"issue_invoice", `{"invoiceId":"` + paid + `"}`},
		{"mark_invoice_paid", `{"invoiceId":"` + invoice + `"}`},
		{"reschedule_visit", `{"visitId":"` + fx.visitA + `","date":"` + fx.day(3) + `","startTime":"10:00","endTime":"11:00"}`},
		{"substitute_visit", `{"visitId":"` + fx.visitA + `","employeeId":"` + sub + `"}`},
	}
	visitBefore := e.visitState(t, fx.visitA)
	for _, p := range proposals {
		fake := newFakeLLM(t, toolCallReply([2]string{p.tool, p.args}), textReply("Bitte bestätigen."))
		call := e.withLLM(fake)
		code, out := call(t, "POST", "/api/v1/assistant/chat", fx.Tokens["office"], map[string]string{"message": "Mach das"})
		pending, _ := out["pendingActions"].([]any)
		if code != 200 || len(pending) != 1 || pending[0].(map[string]any)["tool"] != p.tool {
			t.Fatalf("%s: %d %v", p.tool, code, out)
		}
	}
	if e.invoiceStatus(t, paid) != "draft" || e.invoiceStatus(t, invoice) != "issued" || e.visitState(t, fx.visitA) != visitBefore {
		t.Fatal("a proposal ran before the user confirmed it")
	}

	fake := newFakeLLM(t, toolCallReply([2]string{"mark_invoice_paid", proposals[1].args}), textReply("Bitte bestätigen."))
	call := e.withLLM(fake)
	_, out := call(t, "POST", "/api/v1/assistant/chat", fx.Tokens["office"], map[string]string{"message": "Rechnung ist bezahlt"})
	id := out["pendingActions"].([]any)[0].(map[string]any)["id"].(string)
	code, confirmed := call(t, "POST", "/api/v1/assistant/confirm", fx.Tokens["office"], map[string]string{"id": id})
	if code != 200 || confirmed["toolCall"].(map[string]any)["error"] != nil || e.invoiceStatus(t, invoice) != "paid" {
		t.Fatalf("confirm: %d %v, invoice %s", code, confirmed, e.invoiceStatus(t, invoice))
	}
	if !strings.Contains(confirmed["reply"].(string), "bezahlt") {
		t.Fatalf("reply: %v", confirmed["reply"])
	}
}

func TestInvoiceAndVisitToolsAreDescribedHonestly(t *testing.T) {
	byName := map[string]Tool{}
	for _, tool := range allTools() {
		byName[tool.Name] = tool
	}
	for _, name := range []string{"issue_invoice", "mark_invoice_paid", "reschedule_visit", "substitute_visit"} {
		tool, ok := byName[name]
		if !ok || !tool.Write || tool.Title == "" {
			t.Errorf("%s: registered=%v write=%v", name, ok, tool.Write)
		}
	}
	if tool := byName["list_draft_invoices"]; tool.Write || !tool.Allowed("office") || tool.Allowed("teamlead") {
		t.Errorf("list_draft_invoices: %+v", tool)
	}
	for name, roles := range map[string][]string{
		"issue_invoice": {"office", "pdl"}, "mark_invoice_paid": {"office", "pdl"},
		"reschedule_visit": {"office", "pdl", "teamlead"}, "substitute_visit": {"office", "pdl", "teamlead"},
	} {
		for _, role := range []string{"office", "pdl", "teamlead", "field", "client"} {
			want := false
			for _, r := range roles {
				want = want || r == role
			}
			if got := byName[name].Allowed(role); got != want {
				t.Errorf("%s for %s: allowed=%v, want %v", name, role, got, want)
			}
		}
	}
}
