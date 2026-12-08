package api

import (
	"strings"
	"testing"
)

// Story: kundenverwaltung: Gültigkeit der Abtretung
func TestAssignmentValidityIsStoredAndChecked(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	path := "/api/v1/clients/" + fx.ClientID

	out := e.expect(t, 422, "PUT", path, office, map[string]any{
		"assignmentValidFrom": "2026-04-01", "assignmentValidUntil": "2026-03-31"})
	if out["fields"].(map[string]any)["assignmentValidUntil"] != "out_of_range" {
		t.Errorf("until before from: %v", out)
	}
	e.expect(t, 422, "PUT", path, office, map[string]any{"assignmentValidFrom": "01.04.2026"})

	out = e.expect(t, 200, "PUT", path, office, map[string]any{"assignmentValidFrom": "2026-04-01", "assignmentValidUntil": nil})
	if got, _ := out["assignmentValidFrom"].(string); !strings.HasPrefix(got, "2026-04-01") || out["assignmentValidUntil"] != nil {
		t.Fatalf("stored validity: from %v, until %v", out["assignmentValidFrom"], out["assignmentValidUntil"])
	}
}

// Story: kundenverwaltung: Rechnung außerhalb der Abtretung
func TestPayerInvoiceOutsideTheAssignmentNeedsConfirmation(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	draft := func(client string) string {
		e.addVisit(t, fx, client, "completed", march, 60)
		return e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(client))["id"].(string)
	}
	issue := func(id string, want int, body any) map[string]any {
		return e.expect(t, want, "POST", "/api/v1/invoices/"+id+"/issue", office, body)
	}

	id := draft(fx.ClientID)
	e.exec(t, `UPDATE clients SET assignment_valid_from='2026-03-10' WHERE id=$1`, fx.ClientID)
	out := issue(id, 409, nil)
	if out["reason"] != "assignment_not_covered" || out["validFrom"] != "2026-03-10" ||
		!strings.Contains(out["error"].(string), "Abtretungserklärung gilt nur ab 10.03.2026") {
		t.Fatalf("assignment starting late: %v", out)
	}
	e.exec(t, `UPDATE clients SET assignment_valid_from='2026-01-01', assignment_valid_until='2026-03-15' WHERE id=$1`, fx.ClientID)
	if out := issue(id, 409, nil); out["validUntil"] != "2026-03-15" {
		t.Errorf("expired assignment: %v", out)
	}
	e.exec(t, `UPDATE clients SET assignment_valid_until='2026-12-31' WHERE id=$1`, fx.ClientID)
	issue(id, 200, nil)

	other := e.addClient(t, fx)
	e.exec(t, `UPDATE clients SET assignment_valid_from='2026-03-10' WHERE id=$1`, other)
	if out := issue(draft(other), 200, map[string]any{"confirmAssignment": true}); out["status"] != "issued" {
		t.Fatalf("confirmed issue: %v", out)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action='issue'
		AND after ? 'assignmentOverride'`, fx.ID); got != "1" {
		t.Errorf("%s audited assignment overrides, want 1", got)
	}
	if got := e.scalar(t, `SELECT concat_ws(' ', after->'assignmentOverride'->>'validFrom', after->'assignmentOverride'->>'periodStart',
		after->'assignmentOverride'->>'periodEnd') FROM audit_log WHERE tenant_id=$1 AND action='issue' AND after ? 'assignmentOverride'`, fx.ID); got != "2026-03-10 2026-03-01 2026-03-31" {
		t.Errorf("audited override carries %q, want the validity and the invoice period", got)
	}
}
