package api

import (
	"strings"
	"testing"
)

// Check-in and check-out coordinates fall under the location retention, and
// hashes are secrets. The history lives ten years, so neither may enter it.
func TestHistoryNeverHoldsGeotagsHashesOrSignatures(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	field, office := fx.Tokens["field"], fx.Tokens["office"]
	visit := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T06:00:00Z")

	e.keyed(t, "/api/v1/visits/"+visit+"/checkin", field, "in", map[string]any{
		"timestamp": syncDay + "T06:05:00Z", "lat": 51.2345678, "lng": 6.8765432, "accuracy": 12.3456})
	status, _, _ := e.keyed(t, "/api/v1/visits/"+visit+"/checkout", field, "out", map[string]any{
		"timestamp": syncDay + "T06:50:00Z", "lat": 51.3456789, "lng": 6.9876543, "accuracy": 9.8765,
		"signatureData": "data:image/png;base64,SIGNATUREBYTES"})
	if status != 200 {
		t.Fatalf("check-out: %d", status)
	}
	created := e.expect(t, 201, "POST", "/api/v1/api-keys", office, map[string]any{"name": "k"})
	e.expect(t, 200, "POST", "/api/v1/auth/password", office, map[string]string{"currentPassword": testPassword, "newPassword": "Neues-Passwort-77"})
	trip := e.scalar(t, `INSERT INTO trips (tenant_id, employee_id, trip_date, from_label, from_lat, from_lng, to_label, to_lat, to_lng)
		VALUES ($1,$2,'2030-06-10','Büro',51.1111111,6.2222222,'Kunde',51.3333333,6.4444444) RETURNING id::text`, fx.ID, fx.EmployeeID)

	if n := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity_id=$2 AND version >= 2`, fx.ID, visit); n == "0" {
		t.Fatal("the check-in and check-out recorded no visit changes to inspect")
	}
	history := e.scalar(t, `SELECT coalesce(string_agg(coalesce(before::text,'') || coalesce(after::text,''), ' '), '')
		FROM entity_changes WHERE tenant_id=$1`, fx.ID)
	for _, forbidden := range []string{
		"51.2345678", "6.8765432", "12.3456", "51.3456789", "6.9876543", "9.8765", // visit geotags
		"51.1111111", "6.2222222", "51.3333333", "6.4444444", // trip coordinates
		"SIGNATUREBYTES", "start_lat", "start_lng", "start_accuracy", "end_lat", "end_lng", "end_accuracy",
		"from_lat", "from_lng", "to_lat", "to_lng", "password_hash", "key_hash", created["key"].(string),
		e.scalar(t, `SELECT password_hash FROM users WHERE tenant_id=$1 AND role='office'`, fx.ID),
		e.scalar(t, `SELECT key_hash FROM api_keys WHERE id=$1`, created["id"].(string)),
	} {
		if strings.Contains(history, forbidden) {
			t.Errorf("the history holds %q", forbidden)
		}
	}
	if len(e.changes(t, fx.ID, "trip", trip)) != 1 {
		t.Error("the trip is missing from the history")
	}
}
