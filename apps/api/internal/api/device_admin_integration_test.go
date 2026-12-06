package api

import "testing"

// deviceID reads the row id of a login's device.
func (e *itEnv) deviceID(t *testing.T, email, device string) string {
	t.Helper()
	return e.scalar(t, `SELECT d.id::text FROM user_devices d JOIN users u ON u.id = d.user_id
		WHERE u.email = $1 AND d.key_hash = $2`, email, hashAPIKey(device))
}

// Spec: geraetefreigabe – Freigabe, Ablehnen, Geräteliste und Gerätewechsel
// by the team lead of the login.
func TestTeamLeadDecidesAboutDevices(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	lead := fx.Tokens["teamlead"]
	field := "field@" + fx.Slug + ".test"
	petra := e.userID(t, field)
	e.requireDeviceApproval(t, fx, true)

	e.loginOn(t, field, "old-phone-0001")
	old := e.deviceID(t, field, "old-phone-0001")
	requests := e.expect(t, 200, "GET", "/api/v1/device-requests", lead, nil)["items"].([]any)
	if len(requests) != 1 || requests[0].(map[string]any)["userName"] != "field" ||
		requests[0].(map[string]any)["name"] != "Telefon old-phone-0001" {
		t.Fatalf("requests %v", requests)
	}
	e.expect(t, 204, "POST", "/api/v1/users/"+petra+"/devices/"+old+"/approve", lead, map[string]any{})
	e.expect(t, 409, "POST", "/api/v1/users/"+petra+"/devices/"+old+"/approve", lead, map[string]any{})
	_, out := e.loginOn(t, field, "old-phone-0001")
	oldSession := out["token"].(string)

	e.loginOn(t, field, "new-phone-0001")
	replacement := e.deviceID(t, field, "new-phone-0001")
	listed := e.expect(t, 200, "GET", "/api/v1/users/"+petra+"/devices", lead, nil)["items"].([]any)
	if len(listed) != 2 {
		t.Fatalf("devices %v, want the approved and the requested one", listed)
	}
	if d := listed[0].(map[string]any); d["status"] != "approved" || d["decidedBy"] != "teamlead" || d["lastLoginAt"] == nil {
		t.Fatalf("approved device listed as %v", d)
	}
	e.expect(t, 204, "POST", "/api/v1/users/"+petra+"/devices/"+replacement+"/approve", lead,
		map[string]any{"signOut": []string{old}})
	e.expect(t, 401, "GET", "/api/v1/me", oldSession, nil)
	if code, _ := e.loginOn(t, field, "new-phone-0001"); code != 200 {
		t.Fatalf("login on the new phone: status %d", code)
	}

	e.loginOn(t, field, "lost-phone-0001")
	lost := e.deviceID(t, field, "lost-phone-0001")
	e.expect(t, 204, "POST", "/api/v1/users/"+petra+"/devices/"+lost+"/reject", lead, nil)
	if code, _ := e.loginOn(t, field, "lost-phone-0001"); code != 403 {
		t.Fatalf("login on the rejected phone: status %d", code)
	}
	if n := len(e.expect(t, 200, "GET", "/api/v1/device-requests", lead, nil)["items"].([]any)); n != 0 {
		t.Fatalf("%d open requests after the rejection", n)
	}

	audit := e.scalar(t, `SELECT string_agg(action, ',' ORDER BY created_at) FROM audit_log
		WHERE entity_id=$1 AND action LIKE '%_device'`, petra)
	if audit != "approve_device,approve_device,reject_device" {
		t.Errorf("audit trail %q", audit)
	}
}

// Spec: geraetefreigabe – Gerät entfernen and Fremder Zugang.
func TestRemovingADeviceAndForeignDevices(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.newTenant(t)
	lead := fx.Tokens["teamlead"]
	field := "field@" + fx.Slug + ".test"
	petra := e.userID(t, field)
	e.requireDeviceApproval(t, fx, true)
	e.loginOn(t, field, "petra-phone-0001")
	phone := e.deviceID(t, field, "petra-phone-0001")
	e.expect(t, 204, "POST", "/api/v1/users/"+petra+"/devices/"+phone+"/approve", fx.Tokens["office"], map[string]any{})
	_, out := e.loginOn(t, field, "petra-phone-0001")
	session := out["token"].(string)

	foreignTeam := e.expect(t, 201, "POST", "/api/v1/users", fx.Tokens["office"], map[string]any{
		"email": "team-b@" + fx.Slug + ".test", "role": "field", "employeeId": e.addEmployee(t, fx.ID, "Team B"),
	})["user"].(map[string]any)["id"].(string)
	e.expect(t, 403, "GET", "/api/v1/users/"+foreignTeam+"/devices", lead, nil)
	e.expect(t, 404, "GET", "/api/v1/users/"+e.userID(t, "field@"+other.Slug+".test")+"/devices", lead, nil)
	e.expect(t, 404, "DELETE", "/api/v1/users/"+petra+"/devices/"+phone, other.Tokens["office"], nil)
	e.expect(t, 403, "GET", "/api/v1/users/"+petra+"/devices", fx.Tokens["field"], nil)

	e.expect(t, 204, "DELETE", "/api/v1/users/"+petra+"/devices/"+phone, lead, nil)
	e.expect(t, 401, "GET", "/api/v1/me", session, nil)
	if code, out := e.loginOn(t, field, "petra-phone-0001"); code != 403 || out["reason"] != "device_pending" {
		t.Fatalf("login on the removed phone: status %d: %v", code, out)
	}
	if n := len(e.expect(t, 200, "GET", "/api/v1/users/"+petra+"/devices", lead, nil)["items"].([]any)); n != 1 {
		t.Fatalf("%d devices listed, want the new request only", n)
	}
}
