package api

import (
	"testing"
	"time"
)

// addPair inserts the two rows of one double-staffed visit that ran for the
// given minutes: one for the tenant's employee and one for a colleague.
func (e *itEnv) addPair(t *testing.T, fx tenantFx, clientID string, start time.Time, minutes int) {
	t.Helper()
	colleague := e.addEmployee(t, fx.ID, "Team A")
	first := e.addVisit(t, fx, clientID, "completed", start, minutes)
	second := e.addVisit(t, fx, clientID, "completed", start, minutes)
	e.exec(t, `UPDATE visits SET employee_id=$1 WHERE id=$2`, colleague, second)
	e.exec(t, `UPDATE visits SET staffing_pair_key=gen_random_uuid() WHERE id=$1`, first)
	e.exec(t, `UPDATE visits SET staffing_pair_key=(SELECT staffing_pair_key FROM visits WHERE id=$1) WHERE id=$2`, first, second)
}

// invoiceOf bills the month of day to the payer and issues the invoice.
func (e *itEnv) invoiceOf(t *testing.T, fx tenantFx, clientID string, day time.Time) map[string]any {
	t.Helper()
	first := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", fx.Tokens["office"], map[string]string{
		"clientId": clientID, "periodStart": first.Format(dayLayout), "periodEnd": first.AddDate(0, 1, -1).Format(dayLayout),
	})["id"].(string)
	return e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", fx.Tokens["office"],
		map[string]any{"overrideBudget": true, "overrideReason": "Test"})
}

type wantLine struct {
	description string
	minutes     float64
	amount      float64
}

func wantLines(t *testing.T, invoice map[string]any, total float64, want ...wantLine) {
	t.Helper()
	lines, _ := invoice["lines"].([]any)
	if invoice["totalCents"] != total || len(lines) != len(want) {
		t.Fatalf("invoice = %v, want %d lines worth %v cents", invoice, len(want), total)
	}
	for i, w := range want {
		got := lines[i].(map[string]any)
		if got["description"] != w.description || got["quantityMinutes"] != w.minutes || got["unitPriceCents"] != 3000.0 || got["amountCents"] != w.amount {
			t.Fatalf("line %d = %v, want %+v at 30,00 € per hour", i+1, got, w)
		}
	}
}

// A double-staffed visit of two hours bills 240 minutes at 30,00 €, exactly
// twice what the same visit costs with one carer, and uses twice the
// Entlastungsbetrag.
// Story: doppelbesetzung: Doppelte Zeit auf der Rechnung
func TestDoubleStaffedVisitBillsTwiceTheTimeOfASingleOne(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2025-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)

	e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2025, 11, 3, 10, 0, 0, 0, time.UTC), 120)
	e.addPair(t, fx, fx.ClientID, time.Date(2025, 12, 1, 10, 0, 0, 0, time.UTC), 120)
	e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC), 120)
	e.addPair(t, fx, fx.ClientID, time.Date(2026, 1, 5, 14, 0, 0, 0, time.UTC), 120)

	single := e.invoiceOf(t, fx, fx.ClientID, time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC))
	wantLines(t, single, 6000, wantLine{"Einzelbetreuung", 120, 6000})

	double := e.invoiceOf(t, fx, fx.ClientID, time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC))
	wantLines(t, double, 12000, wantLine{"Einzelbetreuung, 2 Kräfte", 240, 12000})

	mixed := e.invoiceOf(t, fx, fx.ClientID, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	wantLines(t, mixed, 18000, wantLine{"Einzelbetreuung", 120, 6000}, wantLine{"Einzelbetreuung, 2 Kräfte", 240, 12000})

	account := e.budgetAccount(t, fx, fx.ClientID, 2025)
	if nov, dec := month(account, 10), month(account, 11); nov["billedCents"] != 6000.0 || dec["billedCents"] != 12000.0 {
		t.Fatalf("budget billed in November %v and December %v, want 60,00 € for one carer and 120,00 € for two", nov, dec)
	}
	if account["billedCents"] != 18000.0 {
		t.Fatalf("budget account 2025 = %v, want 180,00 € billed", account)
	}
	if jan := month(e.budgetAccount(t, fx, fx.ClientID, 2026), 0); jan["billedCents"] != 18000.0 {
		t.Fatalf("budget billed in January = %v, want 180,00 € for the single and the double visit", jan)
	}
}

// Each carer's own actual time is rounded up to started quarter hours on its
// own, so the pair bills the sum of both and never rounds the pair once.
func TestDoubleStaffedVisitRoundsEachCarersTimeOnItsOwn(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	e.exec(t, `UPDATE clients SET start_date='2025-01-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	e.addPair(t, fx, fx.ClientID, time.Date(2025, 12, 1, 10, 0, 0, 0, time.UTC), 40)
	e.exec(t, `UPDATE visits SET actual_end=actual_start + interval '20 minutes' WHERE id=(
		SELECT id FROM visits WHERE client_id=$1 AND staffing_pair_key IS NOT NULL ORDER BY id LIMIT 1)`, fx.ClientID)

	// 20 minutes bill 30 (two quarters), 40 minutes bill 45: 75 minutes at 30,00 € per hour.
	wantLines(t, e.invoiceOf(t, fx, fx.ClientID, time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC)), 3750,
		wantLine{"Einzelbetreuung, 2 Kräfte", 75, 3750})
}
