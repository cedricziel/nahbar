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

	// The home of a client, the home of an employee and the office are
	// addresses as much as the trip coordinates are; each change also touches a
	// column that is recorded, so the entry exists and only the coordinates are missing.
	e.exec(t, `UPDATE clients SET lat=48.1357911, lng=11.5820246, notes='umgezogen' WHERE id=$1`, fx.ClientID)
	e.exec(t, `UPDATE employees SET home_lat=49.4521234, home_lng=11.0767891, location='Nürnberg' WHERE id=$1`, fx.EmployeeID)
	e.exec(t, `UPDATE tenants SET office_lat=50.9375678, office_lng=6.9602345, office_address='Domplatz 1' WHERE id=$1`, fx.ID)

	if n := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity_id=$2 AND version >= 2`, fx.ID, visit); n == "0" {
		t.Fatal("the check-in and check-out recorded no visit changes to inspect")
	}
	history := e.scalar(t, `SELECT coalesce(string_agg(coalesce(before::text,'') || coalesce(after::text,''), ' '), '')
		FROM entity_changes WHERE tenant_id=$1`, fx.ID)
	for _, forbidden := range []string{
		"51.2345678", "6.8765432", "12.3456", "51.3456789", "6.9876543", "9.8765", // visit geotags
		"51.1111111", "6.2222222", "51.3333333", "6.4444444", // trip coordinates
		"48.1357911", "11.5820246", "49.4521234", "11.0767891", "50.9375678", "6.9602345", // client, employee and office
		`"lat"`, `"lng"`, "home_lat", "home_lng", "office_lat", "office_lng",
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
	for entity, id := range map[string]string{"client": fx.ClientID, "employee": fx.EmployeeID, "tenant": fx.ID} {
		if n := len(e.changes(t, fx.ID, entity, id)); n < 2 {
			t.Errorf("the change of the %s is missing from the history (%d entries)", entity, n)
		}
	}
}
