package api

import "testing"

// Story: mandanten-und-zugriff: Teamleitung genehmigt Urlaub
// Story: urlaubsplanung: Antrag genehmigen
func TestTeamLeadApprovalReducesTheVacationBalance(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE employees SET vacation_days=28, vacation_carryover=0 WHERE id=$1`, fx.EmployeeID)
	lead := fx.Tokens["teamlead"]

	req := e.expect(t, 201, "POST", "/api/v1/absences", fx.Tokens["field"], vac("2028-07-03", "2028-07-07"))
	id := req["id"].(string)
	if b := e.balance(t, lead, fx.EmployeeID, 2028); b["approved"] != 0.0 || b["pending"] != 5.0 || b["remaining"] != 28.0 {
		t.Fatalf("balance before approval %v", b)
	}

	out := e.expect(t, 200, "POST", "/api/v1/absences/"+id+"/approve", lead, nil)
	if out["status"] != "approved" {
		t.Fatalf("status %v, want approved", out["status"])
	}
	if b := e.balance(t, lead, fx.EmployeeID, 2028); b["approved"] != 5.0 || b["pending"] != 0.0 || b["remaining"] != 23.0 {
		t.Fatalf("balance after approval %v, want 5 approved and 23 remaining", b)
	}
}

// Story: urlaubsplanung: Antrag ablehnen
func TestTeamLeadRejectionKeepsTheBalanceAndShowsTheReason(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE employees SET vacation_days=28, vacation_carryover=0 WHERE id=$1`, fx.EmployeeID)
	lead, field := fx.Tokens["teamlead"], fx.Tokens["field"]

	id := e.expect(t, 201, "POST", "/api/v1/absences", field, vac("2028-07-03", "2028-07-07"))["id"].(string)
	out := e.expect(t, 200, "POST", "/api/v1/absences/"+id+"/reject", lead, map[string]string{"reason": "Urlaubssperre im Juli"})
	if out["status"] != "rejected" {
		t.Fatalf("status %v, want rejected", out["status"])
	}
	if b := e.balance(t, lead, fx.EmployeeID, 2028); b["approved"] != 0.0 || b["pending"] != 0.0 || b["remaining"] != 28.0 {
		t.Fatalf("balance after rejection %v, want it unchanged", b)
	}

	seen := ""
	for _, raw := range e.expect(t, 200, "GET", "/api/v1/absences", field, nil)["items"].([]any) {
		if a := raw.(map[string]any); a["id"] == id {
			seen, _ = a["note"].(string)
		}
	}
	if seen != "Urlaubssperre im Juli" {
		t.Fatalf("the employee sees the note %q, want the reason", seen)
	}
}
