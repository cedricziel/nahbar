package api

import (
	"testing"
	"time"
)

// pendingOf is what the client's budget counts for completed, unbilled visits.
func (e *itEnv) pendingOf(t *testing.T, fx tenantFx) float64 {
	t.Helper()
	budget := e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"], nil)["budget"].(map[string]any)
	return budget["pendingCents"].(float64)
}

// Story: anfahrtspauschale: Pauschale verbraucht das Budget
func TestAddonConsumesTheBudgetWhenIssuing(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2026-03-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	e.withAddon(t, fx, e.addFlatService(t, fx, "AP", 500))
	for _, day := range []int{3, 10, 17, 24} {
		e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 3, day, 9, 0, 0, 0, time.UTC), 60)
	}
	invoice := e.billMarch(t, fx)
	if invoice["totalCents"] != 14000.0 {
		t.Fatalf("invoice = %v, want 120,00 € of care and 20,00 € of add-on", invoice)
	}

	refused := e.expect(t, 409, "POST", "/api/v1/invoices/"+invoice["id"].(string)+"/issue", fx.Tokens["office"], nil)

	if refused["reason"] != "budget_exceeded" || refused["totalCents"] != 14000.0 || refused["budgetCents"] != 13100.0 {
		t.Fatalf("answer = %v, want an overrun of 9,00 € over the 131,00 € of March", refused)
	}
	split := e.expect(t, 200, "POST", "/api/v1/invoices/"+invoice["id"].(string)+"/issue", fx.Tokens["office"], map[string]any{"splitBudget": true})
	private := e.expect(t, 200, "GET", "/api/v1/invoices/"+split["splitInvoiceId"].(string), fx.Tokens["office"], nil)
	if private["totalCents"] != 900.0 {
		t.Fatalf("private invoice = %v, want the 9,00 € the budget does not cover", private)
	}
}

// Story: anfahrtspauschale: Pauschale verbraucht das Budget
func TestAddonCountsInTheServiceMonthOfItsVisit(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2026-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	e.withAddon(t, fx, e.addFlatService(t, fx, "AP", 500))
	e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 2, 3, 9, 0, 0, 0, time.UTC), 60)
	e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 3, 3, 9, 0, 0, 0, time.UTC), 120)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", fx.Tokens["office"],
		map[string]string{"clientId": fx.ClientID, "periodStart": "2026-02-01", "periodEnd": "2026-03-31"})["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", fx.Tokens["office"], map[string]any{"overrideBudget": true, "overrideReason": "Test"})

	account := e.budgetAccount(t, fx, fx.ClientID, 2026)

	if feb, mar := month(account, 1), month(account, 2); feb["billedCents"] != 3500.0 || mar["billedCents"] != 6500.0 {
		t.Fatalf("billed in February %v and March %v, want 35,00 € and 65,00 €: each month with its own add-on", feb, mar)
	}
}

// Story: anfahrtspauschale: Pauschale verbraucht das Budget
func TestUnbilledVisitsCountTheirFutureAddon(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.withAddon(t, fx, e.addFlatService(t, fx, "AP", 500))
	e.addVisit(t, fx, fx.ClientID, "completed", yesterdayAt(10, 0), 60)
	if got := e.pendingOf(t, fx); got != 3500 {
		t.Fatalf("pending = %v cents, want the hour and the add-on: 35,00 €", got)
	}
	e.addPair(t, fx, fx.ClientID, yesterdayAt(14, 0), 60)
	if got := e.pendingOf(t, fx); got != 3500+7000 {
		t.Fatalf("pending = %v cents, want 70,00 € more for two carers and an add-on each", got)
	}
}

// A visit of a flat service uses its price, not minutes times a price.
func TestFlatVisitCountsItsPriceInTheBudget(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	flat := e.addFlatService(t, fx, "AP", 500)
	visit := e.addVisit(t, fx, fx.ClientID, "completed", yesterdayAt(10, 0), 45)
	e.exec(t, `UPDATE visits SET service_type_id=$2, price_cents=500 WHERE id=$1`, visit, flat)

	if got := e.pendingOf(t, fx); got != 500 {
		t.Fatalf("pending = %v cents, want the flat 5,00 € whatever the 45 minutes", got)
	}
}
