package api

import (
	"strings"
	"testing"
	"time"
)

// overBudgetDraft creates a March draft over 300,00 € for a client whose
// account holds 131,00 € in March.
func (e *itEnv) overBudgetDraft(t *testing.T, fx tenantFx) string {
	t.Helper()
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2026-03-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	v := e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 3, 5, 9, 0, 0, 0, time.UTC), 60)
	e.exec(t, `UPDATE visits SET price_cents=30000 WHERE id=$1`, v)
	return e.expect(t, 201, "POST", "/api/v1/invoices/generate", fx.Tokens["office"], generateMarch(fx.ClientID))["id"].(string)
}

// Story: budgetueberschreitung: Überschreitung aufteilen
func TestSplitIssuesTheCoveredPartToThePayer(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overBudgetDraft(t, fx)

	payer := e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, map[string]any{"splitBudget": true})
	if payer["status"] != "issued" || payer["totalCents"] != 13100.0 || payer["splitInvoiceId"] == nil {
		t.Fatalf("payer invoice = %v", payer)
	}
	lines := payer["lines"].([]any)
	if last := lines[len(lines)-1].(map[string]any); last["amountCents"] != -16900.0 || !strings.Contains(last["description"].(string), "privat") {
		t.Fatalf("payer invoice lines = %v", lines)
	}

	private := e.expect(t, 200, "GET", "/api/v1/invoices/"+payer["splitInvoiceId"].(string), office, nil)
	if private["status"] != "issued" || private["payerId"] != "" || private["totalCents"] != 16900.0 ||
		private["splitFromInvoiceId"] != id || !strings.HasPrefix(private["number"].(string), "RE-") {
		t.Fatalf("private invoice = %v", private)
	}
	documentOf(t, private, "invoice")
	// The payer invoice is frozen after the split, with the line that moves the rest to the client.
	if text := e.pdfText(t, "/api/v1/invoices/"+id+"/pdf", office); !strings.Contains(text, "-169,00") {
		t.Errorf("frozen payer invoice lacks the split line:\n%s", text)
	}
	if private["number"] != payer["splitInvoiceNumber"] {
		t.Fatalf("payer invoice names %v, private invoice is %v", payer["splitInvoiceNumber"], private["number"])
	}
	if mar := month(e.budgetAccount(t, fx, fx.ClientID, 2026), 2); mar["billedCents"] != 13100.0 || mar["uncoveredCents"] != 0.0 {
		t.Fatalf("march = %v", mar)
	}
	after := e.scalar(t, `SELECT after::text FROM audit_log WHERE tenant_id=$1 AND entity_id=$2 AND action='issue'`, fx.ID, id)
	for _, want := range []string{`"budgetSplit"`, `"privateCents": 16900`, private["number"].(string)} {
		if !strings.Contains(after, want) {
			t.Errorf("audit entry %s lacks %s", after, want)
		}
	}
}

// Story: budgetueberschreitung: Nichts gedeckt
// Story: budgetueberschreitung: Aufteilung und Freigabe zugleich
func TestSplitRefusals(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overBudgetDraft(t, fx)
	issue := "/api/v1/invoices/" + id + "/issue"

	both := map[string]any{"splitBudget": true, "overrideBudget": true, "overrideReason": "Test"}
	if out := e.expect(t, 400, "POST", issue, office, both); out["message"] == nil {
		t.Fatalf("no German message: %v", out)
	}
	e.exec(t, `UPDATE clients SET budget_cents=0 WHERE id=$1`, fx.ClientID)
	if out := e.expect(t, 409, "POST", issue, office, map[string]any{"splitBudget": true}); out["message"] == nil {
		t.Fatalf("no German message: %v", out)
	}
	if status := e.scalar(t, `SELECT status FROM invoices WHERE id=$1`, id); status != "draft" {
		t.Fatalf("a refused split changed the draft: %s", status)
	}
}

func TestSplitWithoutOverrunIssuesUnchanged(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	id := e.overBudgetDraft(t, fx)
	e.exec(t, `UPDATE clients SET budget_cents=50000 WHERE id=$1`, fx.ClientID)
	inv := e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", fx.Tokens["office"], map[string]any{"splitBudget": true})
	if inv["totalCents"] != 30000.0 || inv["splitInvoiceId"] != nil {
		t.Fatalf("invoice = %v", inv)
	}
}
