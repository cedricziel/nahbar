package api

import "testing"

// Story: mitarbeiterverwaltung: Feldkraft mit Konto

// Task 6.1: the Tagesplan of a field user holds their own published visits and
// nothing else, whatever the request asks for.
// Story: feldapp: Fremde Einsätze
func TestFieldUserSeesOnlyOwnPublishedVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	field := fx.Tokens["field"]
	colleague := e.addEmployee(t, fx.ID, "Team A")

	own := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T08:00:00Z")
	draft := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T09:00:00Z")
	e.exec(t, `UPDATE visits SET published_at=NULL WHERE id=$1`, draft)
	theirs := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T10:00:00Z")
	e.exec(t, `UPDATE visits SET employee_id=$2 WHERE id=$1`, theirs, colleague)

	for _, query := range []string{"?date=" + syncDay, "?employeeId=" + colleague, ""} {
		items := e.expect(t, 200, "GET", "/api/v1/visits"+query, field, nil)["items"].([]any)
		if len(items) != 1 || items[0].(map[string]any)["id"] != own {
			t.Errorf("GET /visits%s returned %v, want only %s", query, items, own)
		}
	}
	e.expect(t, 403, "GET", "/api/v1/visits/"+theirs, field, nil)
	e.expect(t, 404, "GET", "/api/v1/visits/"+draft, field, nil)
	e.expect(t, 200, "GET", "/api/v1/visits/"+own, field, nil)
}
