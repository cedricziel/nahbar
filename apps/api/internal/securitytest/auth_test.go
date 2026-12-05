//go:build security

package securitytest

import (
	"encoding/base64"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const unknownID = "00000000-0000-4000-8000-000000000000"

func TestUnauthenticatedRequestsGet401(t *testing.T) {
	a, b := tenants(t)
	base := baseURL(t)
	forged := forgedTokens(t, a.office(), b.office())
	for _, r := range routes {
		if r.Public {
			continue
		}
		path := r.path(unknownID)
		if res := send(t, base, "", r.Method, path, map[string]any{}); res.status != http.StatusUnauthorized {
			t.Errorf("%s %s without token: status %d, want 401", r.Method, path, res.status)
		}
		for name, token := range forged {
			if res := send(t, base, token, r.Method, path, map[string]any{}); res.status != http.StatusUnauthorized {
				t.Errorf("%s %s with %s: status %d, want 401", r.Method, path, name, res.status)
			}
		}
	}
}

// forgedTokens returns tokens the API must refuse: garbage, a token signed with
// a guessed secret, an unsigned one, and tenant A's real token re-pointed at
// tenant B without a new signature.
func forgedTokens(t *testing.T, a, b *session) map[string]string {
	t.Helper()
	claims := jwt.MapClaims{
		"uid": unknownID, "tid": b.tenantID, "role": "office", "iss": "matthias",
		"exp": time.Now().Add(time.Hour).Unix(),
	}
	guessed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("dev-only-change-me-please-32-bytes-min"))
	if err != nil {
		t.Fatal(err)
	}
	unsigned, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(a.token, ".")
	payload, err := jwt.NewParser().DecodeSegment(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(payload), a.tenantID) {
		t.Fatal("tenant A token does not carry its tenant ID")
	}
	repointed := strings.Replace(string(payload), a.tenantID, b.tenantID, 1)
	tampered := parts[0] + "." + base64.RawURLEncoding.EncodeToString([]byte(repointed)) + "." + parts[2]
	return map[string]string{
		"garbage token":         "not-a-token",
		"token with dev secret": guessed,
		"unsigned token":        unsigned,
		"tenant-swapped token":  tampered,
		"unknown API key":       "nk_0000000000000000000000000000000000000000",
		"unknown OAuth token":   "nat_0000000000000000000000000000000000000000000",
	}
}

func TestRolesOutsideARouteGet403(t *testing.T) {
	a, _ := tenants(t)
	for _, r := range routes {
		for _, role := range r.deniedRoles() {
			s := a.users[role]
			if s == nil {
				t.Logf("skip %s %s for %s: no demo user", r.Method, r.Pattern, role)
				continue
			}
			path := r.path(unknownID)
			if res := s.do(t, r.Method, path, map[string]any{}); res.status != http.StatusForbidden {
				t.Errorf("%s %s as %s: status %d, want 403: %s", r.Method, path, role, res.status, res.body)
			}
		}
	}
}
