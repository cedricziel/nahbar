//go:build security

package securitytest

import (
	"net/http"
	"testing"
)

// loginIDs maps each role to the ID of one login of the tenant.
func loginIDs(t *testing.T, f *tenantFx) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, u := range f.office().get(t, "/api/v1/users").items(t) {
		if _, seen := out[u["role"].(string)]; !seen {
			out[u["role"].(string)] = u["id"].(string)
		}
	}
	return out
}

// TestPDLCannotGrantOrTakeOverHigherRoles: a pdl user who could create, promote
// or reset an office login would gain its rights.
func TestPDLCannotGrantOrTakeOverHigherRoles(t *testing.T) {
	a, _ := tenants(t)
	pdl := a.user(t, "pdl")
	ids := loginIDs(t, a)
	before := a.office().get(t, "/api/v1/users").body
	for _, role := range []string{"office", "pdl"} {
		res := pdl.do(t, "POST", "/api/v1/users", map[string]any{
			"email": "security-probe@example.invalid", "role": role, "employeeId": a.first(t, "employee"),
		})
		if res.status != http.StatusForbidden {
			t.Errorf("pdl creates a %s login: status %d, want 403: %s", role, res.status, res.body)
		}
		if res := pdl.do(t, "PUT", "/api/v1/users/"+ids["field"]+"/role", map[string]any{"role": role}); res.status != http.StatusForbidden {
			t.Errorf("pdl promotes a field login to %s: status %d, want 403: %s", role, res.status, res.body)
		}
	}
	for _, path := range []string{"/block", "/unblock", "/password-reset"} {
		if res := pdl.do(t, "POST", "/api/v1/users/"+ids["office"]+path, nil); res.status != http.StatusForbidden {
			t.Errorf("pdl calls %s on an office login: status %d, want 403: %s", path, res.status, res.body)
		}
	}
	if after := a.office().get(t, "/api/v1/users").body; string(after) != string(before) {
		t.Error("the logins changed during the escalation probes")
	}
}

func TestNobodyManagesTheirOwnLogin(t *testing.T) {
	a, _ := tenants(t)
	for _, role := range []string{"office", "pdl"} {
		s := a.user(t, role)
		self := s.get(t, "/api/v1/me").json(t)["id"].(string)
		for _, path := range []string{"/block", "/password-reset"} {
			if res := s.do(t, "POST", "/api/v1/users/"+self+path, nil); is2xx(res.status) {
				t.Errorf("%s calls %s on its own login: status %d", role, path, res.status)
			}
		}
		if res := s.do(t, "PUT", "/api/v1/users/"+self+"/role", map[string]any{"role": "office"}); is2xx(res.status) {
			t.Errorf("%s changes its own role: status %d", role, res.status)
		}
	}
}
