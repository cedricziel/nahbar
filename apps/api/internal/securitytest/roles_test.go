//go:build security

package securitytest

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

// probeRole creates an own role in the tenant of s and removes it after the
// test. The suite reruns against the same stack, so every key is new.
func probeRole(t *testing.T, s *session, permissions []string) string {
	t.Helper()
	key := fmt.Sprintf("probe-%d", time.Now().UnixNano())
	res := s.do(t, "POST", "/api/v1/roles", map[string]any{
		"key": key, "name": "Security probe", "kind": "personal", "permissions": permissions,
	})
	if res.status != http.StatusCreated {
		t.Fatalf("create role %s: status %d: %s", key, res.status, res.body)
	}
	t.Cleanup(func() { _, _ = rawSend(s.base, s.token, "DELETE", "/api/v1/roles/"+key, nil) })
	return key
}

func TestRolesStayInTheirTenant(t *testing.T) {
	a, b := tenants(t)
	key := probeRole(t, b.office(), []string{"feiertage.lesen"})
	for _, role := range a.office().get(t, "/api/v1/roles").items(t) {
		if role["key"] == key {
			t.Fatalf("tenant A lists tenant B's role %s", key)
		}
	}
	if res := a.office().do(t, "PUT", "/api/v1/roles/"+key, map[string]any{"name": "Overwritten"}); res.status != http.StatusNotFound {
		t.Errorf("tenant A changes tenant B's role: status %d, want 404: %s", res.status, res.body)
	}
	if res := a.office().do(t, "DELETE", "/api/v1/roles/"+key, nil); res.status != http.StatusNotFound {
		t.Errorf("tenant A deletes tenant B's role: status %d, want 404: %s", res.status, res.body)
	}
}

func TestSystemRolesAreReadOnly(t *testing.T) {
	a, _ := tenants(t)
	for _, key := range []string{"buero", "pdl", "teamleitung", "betreuungskraft", "kunde"} {
		if res := a.office().do(t, "PUT", "/api/v1/roles/"+key, map[string]any{"name": "Overwritten"}); res.status != http.StatusForbidden {
			t.Errorf("office changes system role %s: status %d, want 403: %s", key, res.status, res.body)
		}
		if res := a.office().do(t, "DELETE", "/api/v1/roles/"+key, nil); res.status != http.StatusForbidden {
			t.Errorf("office deletes system role %s: status %d, want 403: %s", key, res.status, res.body)
		}
	}
}
