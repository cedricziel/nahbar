package api

import (
	"testing"
	"time"
)

// Story: budgetkonto: Neukunde mit Restguthaben
// Story: budgetkonto: Leistungen eines anderen Anbieters
func TestOpeningCarryOverAndExternalUse(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.exec(t, `UPDATE clients SET start_date='2026-03-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	path := "/api/v1/clients/" + fx.ClientID + "/budget-adjustments"

	account := e.expect(t, 201, "POST", path, office, map[string]any{"kind": "carry_over", "year": 2026, "amountCents": 30000, "note": "Laut Pflegekasse"})
	if account["carryOverCents"] != 30000.0 || account["year"] != 2026.0 || account["carryOverExpiresOn"] != "2026-06-30" {
		t.Fatalf("after the carry-over: %v", account)
	}
	account = e.expect(t, 201, "POST", path, office, map[string]any{
		"kind": "external_use", "fund": "entlastung", "date": "2026-04-15", "amountCents": 10000, "note": "Anderer Dienst"})
	if apr := month(account, 3); apr["externalCents"] != 10000.0 {
		t.Fatalf("april = %v", apr)
	}
	account = e.expect(t, 201, "POST", path, office, map[string]any{"kind": "carry_over", "year": 2026, "amountCents": 20000})
	adjustments := account["adjustments"].([]any)
	if account["carryOverCents"] != 20000.0 || len(adjustments) != 2 {
		t.Fatalf("a second carry-over must replace the first: %v", account)
	}
	var external string
	for _, raw := range adjustments {
		if a := raw.(map[string]any); a["kind"] == "external_use" {
			external = a["id"].(string)
			if a["date"] != "2026-04-15" || a["note"] != "Anderer Dienst" || a["fund"] != "entlastung" {
				t.Fatalf("external use = %v", a)
			}
		}
	}
	account = e.expect(t, 200, "DELETE", path+"/"+external, office, nil)
	if apr := month(account, 3); apr["externalCents"] != 0.0 {
		t.Fatalf("april after deleting = %v", apr)
	}
	if got := e.budgetAccount(t, fx, fx.ClientID, 2026)["adjustments"].([]any); len(got) != 1 {
		t.Fatalf("adjustments = %v", got)
	}
}

// Story: budgetkonto: Leistungen eines anderen Anbieters
func TestExternalUseCountsWhenIssuing(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	e.exec(t, `UPDATE clients SET start_date='2026-03-01', budget_cents=NULL WHERE id=$1`, fx.ClientID)
	e.expect(t, 201, "POST", "/api/v1/clients/"+fx.ClientID+"/budget-adjustments", office, map[string]any{
		"kind": "external_use", "fund": "entlastung", "date": "2026-03-02", "amountCents": 10000})
	v := e.addVisit(t, fx, fx.ClientID, "completed", time.Date(2026, 3, 5, 9, 0, 0, 0, time.UTC), 60)
	e.exec(t, `UPDATE visits SET price_cents=5000 WHERE id=$1`, v)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	if out := e.expect(t, 409, "POST", "/api/v1/invoices/"+id+"/issue", office, nil); out["budgetCents"] != 3100.0 {
		t.Fatalf("refusal = %v", out)
	}
}

// Story: budgetkonto: Ohne Berechtigung
func TestBudgetAdjustmentRefusals(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	path := "/api/v1/clients/" + fx.ClientID + "/budget-adjustments"
	for name, body := range map[string]map[string]any{
		"unknown kind":           {"kind": "gift", "year": 2026, "amountCents": 100},
		"carry-over for respite": {"kind": "carry_over", "fund": "verhinderung", "year": 2026, "amountCents": 100},
		"carry-over bad year":    {"kind": "carry_over", "year": 1999, "amountCents": 100},
		"external without date":  {"kind": "external_use", "fund": "entlastung", "amountCents": 100},
		"external unknown fund":  {"kind": "external_use", "fund": "kurzzeit", "date": "2026-04-01", "amountCents": 100},
		"negative amount":        {"kind": "external_use", "fund": "entlastung", "date": "2026-04-01", "amountCents": -1},
	} {
		if out := e.expect(t, 400, "POST", path, office, body); out["message"] == nil {
			t.Errorf("%s: no German message: %v", name, out)
		}
	}
	ok := map[string]any{"kind": "external_use", "fund": "entlastung", "date": "2026-04-01", "amountCents": 100}
	for _, role := range []string{"field", "teamlead", "client"} {
		e.expect(t, 403, "POST", path, fx.Tokens[role], ok)
	}
	foreign := e.newTenant(t)
	e.expect(t, 404, "POST", "/api/v1/clients/"+foreign.ClientID+"/budget-adjustments", office, ok)
	e.expect(t, 404, "DELETE", path+"/"+foreign.ClientID, office, nil)
}
