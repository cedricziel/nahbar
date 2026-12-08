package api

import (
	"strings"
	"testing"
	"time"
)

// Story: budgetueberschreitung: Rechnung über zwei Monate
func TestSplitCoversEachServiceMonthOfAMultiMonthInvoice(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2026-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	// Another provider used 81,00 € of January's 131,00 €, so 50,00 € are left there.
	e.expect(t, 201, "POST", "/api/v1/clients/"+fx.ClientID+"/budget-adjustments", office, map[string]any{
		"kind": "external_use", "fund": "entlastung", "date": "2026-01-10", "amountCents": 8100})
	for _, day := range []time.Time{time.Date(2026, 1, 12, 9, 0, 0, 0, time.UTC), time.Date(2026, 2, 12, 9, 0, 0, 0, time.UTC)} {
		visit := e.addVisit(t, fx, fx.ClientID, "completed", day, 60)
		e.exec(t, `UPDATE visits SET price_cents=10000 WHERE id=$1`, visit)
	}
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office,
		map[string]string{"clientId": fx.ClientID, "periodStart": "2026-01-01", "periodEnd": "2026-02-28"})["id"].(string)
	issue := "/api/v1/invoices/" + id + "/issue"

	refused := e.expect(t, 409, "POST", issue, office, nil)
	if refused["reason"] != "budget_exceeded" || refused["totalCents"] != 20000.0 || refused["budgetCents"] != 10000.0 {
		t.Fatalf("the refusal must name the covered amount: %v", refused)
	}
	payer := e.expect(t, 200, "POST", issue, office, map[string]any{"splitBudget": true})
	if payer["totalCents"] != 10000.0 || payer["splitInvoiceId"] == nil {
		t.Fatalf("payer invoice = %v", payer)
	}
	account := e.budgetAccount(t, fx, fx.ClientID, 2026)
	for i := range 2 {
		if m := month(account, i); m["uncoveredCents"] != 0.0 {
			t.Fatalf("month %d is not fully covered after the split: %v", i+1, m)
		}
	}
	if !strings.HasPrefix(payer["splitInvoiceNumber"].(string), "RE-") {
		t.Fatalf("private invoice number = %v", payer["splitInvoiceNumber"])
	}
}
