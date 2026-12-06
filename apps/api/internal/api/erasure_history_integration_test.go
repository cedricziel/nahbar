package api

import "testing"

func TestErasingAClientDeletesTheHistoryOfItsMonthProofsAndBudgetAdjustments(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `INSERT INTO care_proofs (tenant_id, client_id, month, signed_at, signature_data)
		VALUES ($1,$2,date_trunc('month', now() - interval '1 month')::date,now(),'monatsunterschrift')`, fx.ID, fx.ClientID)
	e.exec(t, `INSERT INTO client_budget_adjustments (tenant_id, client_id, kind, fund, year, amount_cents, note)
		VALUES ($1,$2,'carry_over','entlastung',2026,12000,'Übertrag laut Bescheid')`, fx.ID, fx.ClientID)
	history := `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity IN ('care_proof','budget_adjustment')`
	if got := e.scalar(t, history, fx.ID); got == "0" {
		t.Fatal("setup: the change history does not hold the proof and the adjustment")
	}

	e.expect(t, 200, "POST", "/api/v1/clients/"+fx.ClientID+"/erasure", fx.Tokens["pdl"], map[string]string{"confirmName": "Karl Kunde"})

	if got := e.scalar(t, history, fx.ID); got != "0" {
		t.Errorf("%s history entries of the deleted client's proofs and adjustments remain", got)
	}
}
