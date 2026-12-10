package api

import (
	"testing"
	"time"
)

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

// The personnel record holds the social security number, the tax id and the
// bank account. The erasure of an employee deletes the record and the names of
// its changed fields from the history, whether the employee is deleted or archived.
func TestErasingAnEmployeeDeletesThePersonnelRecordAndItsHistory(t *testing.T) {
	for _, tc := range []struct {
		name    string
		archive bool
	}{{"deleted", false}, {"archived", true}} {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			fx := e.newTenant(t)
			e.exec(t, `INSERT INTO employee_personnel (tenant_id, employee_id, iban, tax_id) VALUES ($1,$2,'DE89370400440532013000','86095742719')`,
				fx.ID, fx.EmployeeID)
			e.exec(t, `UPDATE employee_personnel SET iban='DE02120300000000202051' WHERE employee_id=$1`, fx.EmployeeID)
			if tc.archive {
				e.addVisit(t, fx, fx.ClientID, "completed", time.Now().AddDate(0, 0, -3), 60)
			}
			history := `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='employee_personnel'`
			if e.scalar(t, history, fx.ID) == "0" {
				t.Fatal("setup: the change history names no personnel field")
			}

			e.expect(t, 200, "POST", "/api/v1/employees/"+fx.EmployeeID+"/erasure", fx.Tokens["office"], map[string]string{"confirmName": "Erika Muster"})

			if tc.archive && e.scalar(t, `SELECT (archived_at IS NOT NULL)::text FROM employees WHERE id=$1`, fx.EmployeeID) != "true" {
				t.Fatal("setup: the employee was deleted, not archived")
			}
			if got := e.scalar(t, `SELECT count(*)::text FROM employee_personnel WHERE tenant_id=$1`, fx.ID); got != "0" {
				t.Errorf("%s personnel records remain", got)
			}
			if got := e.scalar(t, history, fx.ID); got != "0" {
				t.Errorf("%s personnel history entries remain", got)
			}
		})
	}
}
