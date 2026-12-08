package api

import (
	"net/http"
	"testing"
)

// Story: implizite-protokollierung: Neuer Endpunkt ohne Protokollcode
func TestRouteWithoutAuditCallRecordsPermissionPersonAndChanges(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	h := e.probeServer(t, func(s *Server, m moduleRouter) {
		m.post("/probe/{id}", "klienten.bearbeiten", func(w http.ResponseWriter, r *http.Request) {
			_, _ = s.q(r).Exec(r.Context(), `UPDATE clients SET notes='geaendert' WHERE id=$1`, fx.ClientID)
			w.WriteHeader(http.StatusNoContent)
		})
	})
	if got := probeCall(h, "POST", "/api/v1/probe/"+probeID, fx.Tokens["office"]); got != http.StatusNoContent {
		t.Fatalf("status %d", got)
	}

	office := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office'`, fx.ID)
	if got := e.scalar(t, `SELECT action || '|' || user_id::text FROM audit_log WHERE tenant_id=$1`, fx.ID); got != "klienten.bearbeiten|"+office {
		t.Fatalf("action by %q, want the route's permission by the acting person %s", got, office)
	}
	// Action and data change share one transaction, which is how the log ties them together.
	got := e.scalar(t, `SELECT count(*)::text FROM entity_changes c JOIN audit_log a ON a.tx_id = c.tx_id AND a.tenant_id = c.tenant_id
		WHERE c.tenant_id=$1 AND c.entity='client' AND c.entity_id=$2 AND c.op='update' AND c.after->>'notes' = 'geaendert'`, fx.ID, fx.ClientID)
	if got != "1" {
		t.Fatalf("%s data changes of the request share the action's transaction, want 1", got)
	}
}

// Story: implizite-protokollierung: Fehlgeschlagene Anfrage
func TestRefusedWriteLeavesNoActionButAnAccessEntry(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	before := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1`, fx.ID)
	e.expect(t, 422, "POST", "/api/v1/clients", fx.Tokens["office"], map[string]any{"firstName": ""})

	if got := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1`, fx.ID); got != before {
		t.Fatalf("the refused request left %s actions, want none", got)
	}
	got := e.accessRows(t, `tenant_id = $1 AND method = 'POST' AND route = '/api/v1/clients'`, fx.ID)
	if len(got) != 1 || got[0].Status != 422 {
		t.Fatalf("entries %+v, want one with status 422", got)
	}
}

// Story: implizite-protokollierung: Anonymisierte Mitarbeiterin
func TestAnonymisedEmployeeAppearsUnderThePseudonymInTheAccessLog(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID, fx.Tokens["field"], nil)
	field := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='field'`, fx.ID)
	feed := func() map[string]any {
		items := e.accessFeed(t, fx.Tokens["office"], "?userId="+field)["items"].([]any)
		if len(items) == 0 {
			t.Fatal("no access of the employee's login")
		}
		return items[0].(map[string]any)
	}
	if name := feed()["userName"]; name != "field" {
		t.Fatalf("name %v before the erasure, want the login's name", name)
	}

	// Trips of twelve years ago keep the employee as a record that is anonymised at once.
	e.exec(t, `UPDATE employees SET active=false WHERE id=$1`, fx.EmployeeID)
	e.exec(t, `INSERT INTO trips (tenant_id, employee_id, trip_date, from_label, to_label, distance_km)
		VALUES ($1,$2,CURRENT_DATE - 4400,'Wohnort','Karl Kunde',5)`, fx.ID, fx.EmployeeID)
	out := e.expect(t, 200, "POST", "/api/v1/employees/"+fx.EmployeeID+"/erasure", fx.Tokens["office"], map[string]string{"confirmName": "Erika Muster"})
	if got := e.scalar(t, `SELECT (anonymized_at IS NOT NULL)::text FROM employees WHERE id=$1`, fx.EmployeeID); got != "true" {
		t.Fatalf("the employee was not anonymised: %v", out)
	}

	if item := feed(); item["userName"] != "Gelöscht" || item["userId"] != field {
		t.Fatalf("entry %v after the erasure, want the pseudonym Gelöscht for the same login", item)
	}
}
