package api

import (
	"strings"
	"testing"
)

// The OAuth login page cannot tell devices apart, so it refuses staff while
// the tenant requires device approval.
func TestOAuthLoginRefusesStaffWhileDevicesNeedApproval(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	e.requireDeviceApproval(t, fx, true)
	_, challenge := pkcePair()
	q := authzQuery(e.newClient(t, "Mein Assistent"), challenge)
	cookie := csrfOf(t, e.send("GET", "/oauth/authorize?"+q.Encode(), nil))
	if rec := e.loginStep(q, cookie, "pdl@"+fx.Slug+".test", testPassword); rec.Code != 403 || strings.Contains(rec.Body.String(), `name="ticket"`) {
		t.Errorf("staff login on the OAuth page: %d", rec.Code)
	}
	e.requireDeviceApproval(t, fx, false)
	if rec := e.loginStep(q, cookie, "pdl@"+fx.Slug+".test", testPassword); rec.Code != 200 {
		t.Errorf("staff login with the duty off: %d", rec.Code)
	}
}

// Switching approval on needs the caller's own device, and the last active
// office login keeps signing in on any device, so the tenant cannot lose
// everybody who can approve devices or switch the duty off.
func TestDeviceApprovalCannotLockOutTheOffice(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := "office@" + fx.Slug + ".test"
	e.expect(t, 400, "PUT", "/api/v1/tenant/device-approval", fx.Tokens["office"], map[string]any{"required": true})
	if out := e.expect(t, 200, "GET", "/api/v1/tenant", fx.Tokens["office"], nil); out["deviceApproval"] != false {
		t.Fatalf("approval switched on without a device: %v", out)
	}
	e.requireDeviceApproval(t, fx, true)
	for _, device := range []string{"", "new-laptop-0001"} {
		if code, out := e.loginOn(t, office, device); code != 200 {
			t.Fatalf("last office login on %q: status %d: %v", device, code, out)
		}
	}

	// With a second active office login, both need approved devices again.
	e.exec(t, `INSERT INTO users (tenant_id, email, password_hash, name, role) VALUES ($1, $2, $3, 'office 2', 'office')`,
		fx.ID, "office2@"+fx.Slug+".test", e.hash)
	if code, _ := e.loginOn(t, office, "new-laptop-0001"); code != 403 {
		t.Fatalf("office login on a new device with a second office login: status %d", code)
	}
}
