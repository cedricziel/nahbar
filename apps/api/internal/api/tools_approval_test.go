package api

import "testing"

func TestApprovalToolsNeedATarget(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	absence := e.scalar(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days)
		VALUES ($1,$2,'vacation','2030-06-10','2030-06-10',1) RETURNING id::text`, fx.ID, fx.EmployeeID)
	out := e.expect(t, 200, "POST", "/api/v1/assistant/chat", fx.Tokens["office"], map[string]string{"message": "Genehmige den Urlaub"})
	if out["toolCalls"].([]any)[0].(map[string]any)["error"] == nil {
		t.Fatalf("approval without a name ran: %v", out)
	}
	if status := e.scalar(t, `SELECT status FROM absences WHERE id=$1`, absence); status != "requested" {
		t.Fatalf("absence status %q: an empty name must not approve the earliest request", status)
	}

}
