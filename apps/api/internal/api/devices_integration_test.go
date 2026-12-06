package api

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
)

// loginOn signs in from device ("" sends no device key).
func (e *itEnv) loginOn(t *testing.T, email, device string) (int, map[string]any) {
	t.Helper()
	body := map[string]string{"email": email, "password": testPassword}
	if device != "" {
		body["deviceId"], body["deviceName"] = device, "Telefon "+device
	}
	return e.call(t, "POST", "/api/v1/auth/login", "", body)
}

func (e *itEnv) requireDeviceApproval(t *testing.T, fx tenantFx, on bool) {
	t.Helper()
	e.expect(t, 200, "PUT", "/api/v1/tenant/device-approval", fx.Tokens["office"],
		map[string]any{"required": on, "deviceId": "office-desk-0001", "deviceName": "Büro-PC"})
}

func (e *itEnv) deviceStatus(t *testing.T, email, device string) string {
	t.Helper()
	return e.scalar(t, `SELECT coalesce(string_agg(d.status, ','), '') FROM user_devices d JOIN users u ON u.id = d.user_id
		WHERE u.email = $1 AND d.key_hash = $2`, email, hashAPIKey(device))
}

// Spec: geraetefreigabe – Pflicht ausgeschaltet.
func TestLoginWithoutDeviceApprovalIsUnchanged(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	field := "field@" + fx.Slug + ".test"
	for _, device := range []string{"", "petra-phone-0001"} {
		if code, out := e.loginOn(t, field, device); code != 200 {
			t.Fatalf("login on %q: status %d: %v", device, code, out)
		}
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM user_devices WHERE tenant_id=$1`, fx.ID); n != "0" {
		t.Fatalf("%s devices recorded while the duty is off", n)
	}
}

// Spec: geraetefreigabe – Anmeldung auf neuem Gerät nur nach Freigabe.
func TestLoginOnAnUnknownDeviceWaitsForApproval(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	field := "field@" + fx.Slug + ".test"
	e.expect(t, 403, "PUT", "/api/v1/tenant/device-approval", fx.Tokens["pdl"], map[string]any{"required": true})
	e.requireDeviceApproval(t, fx, true)
	if out := e.expect(t, 200, "GET", "/api/v1/tenant", fx.Tokens["office"], nil); out["deviceApproval"] != true {
		t.Fatalf("tenant %v", out)
	}

	// Sessions from before the switch stay; the office keeps the device it switched on from.
	e.expect(t, 200, "GET", "/api/v1/me", fx.Tokens["field"], nil)
	if code, _ := e.loginOn(t, "office@"+fx.Slug+".test", "office-desk-0001"); code != 200 {
		t.Fatalf("office on its own device: status %d", code)
	}
	if code, _ := e.loginOn(t, "client@"+fx.Slug+".test", ""); code != 200 {
		t.Fatalf("client login: status %d", code)
	}

	if code, out := e.loginOn(t, field, ""); code != 403 || out["reason"] != "device_required" {
		t.Fatalf("login without a device: status %d: %v", code, out)
	}
	for range 2 {
		if code, out := e.loginOn(t, field, "petra-phone-0001"); code != 403 || out["reason"] != "device_pending" {
			t.Fatalf("login on a new phone: status %d: %v", code, out)
		}
	}
	if got := e.deviceStatus(t, field, "petra-phone-0001"); got != "pending" {
		t.Fatalf("device rows %q, want one pending request", got)
	}

	e.exec(t, `UPDATE user_devices SET status='approved' WHERE key_hash=$1`, hashAPIKey("petra-phone-0001"))
	code, out := e.loginOn(t, field, "petra-phone-0001")
	if code != 200 {
		t.Fatalf("login on the approved phone: status %d: %v", code, out)
	}
	phone := out["token"].(string)
	e.expect(t, 200, "GET", "/api/v1/me", phone, nil)

	// A removed device loses its session and asks again; a rejected one stays out.
	e.exec(t, `UPDATE user_devices SET status='removed' WHERE key_hash=$1`, hashAPIKey("petra-phone-0001"))
	e.expect(t, 401, "GET", "/api/v1/me", phone, nil)
	if code, _ := e.loginOn(t, field, "petra-phone-0001"); code != 403 {
		t.Fatalf("login on the removed phone: status %d", code)
	}
	if got := e.deviceStatus(t, field, "petra-phone-0001"); got != "pending" {
		t.Fatalf("removed phone after a login: %q, want pending", got)
	}
	e.exec(t, `UPDATE user_devices SET status='rejected' WHERE key_hash=$1`, hashAPIKey("petra-phone-0001"))
	if code, out := e.loginOn(t, field, "petra-phone-0001"); code != 403 || out["reason"] != "device_rejected" {
		t.Fatalf("login on the rejected phone: status %d: %v", code, out)
	}

	e.requireDeviceApproval(t, fx, false)
	if code, _ := e.loginOn(t, field, ""); code != 200 {
		t.Fatalf("login after switching the duty off: status %d", code)
	}

	other := e.newTenant(t)
	e.inTenant(t, other.ID, func(tx pgx.Tx) {
		var n int
		if err := tx.QueryRow(context.Background(), `SELECT count(*) FROM user_devices WHERE tenant_id=$1`, fx.ID).Scan(&n); err != nil || n != 0 {
			t.Fatalf("another tenant sees %d devices (%v)", n, err)
		}
	})
}

// Spec: geraetefreigabe – Erstes Gerät bei der Einladung.
func TestTheInvitationApprovesTheFirstDevice(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.requireDeviceApproval(t, fx, true)
	email := "neu@" + fx.Slug + ".test"
	link := e.expect(t, 201, "POST", "/api/v1/users", fx.Tokens["office"], map[string]any{
		"email": email, "role": "field", "employeeId": e.addEmployee(t, fx.ID, "Team A"),
	})["link"].(map[string]any)["token"].(string)

	e.expect(t, 204, "POST", "/api/v1/auth/set-password", "", map[string]string{
		"token": link, "password": newPassword, "deviceId": "first-phone-0001", "deviceName": "Mein Telefon",
	})
	for device, want := range map[string]int{"first-phone-0001": 200, "other-phone-0001": 403} {
		if code, _ := e.call(t, "POST", "/api/v1/auth/login", "", map[string]string{
			"email": email, "password": newPassword, "deviceId": device,
		}); code != want {
			t.Errorf("login on %s: status %d, want %d", device, code, want)
		}
	}
}
