package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"matthias/api/internal/config"
)

const testBase = "https://nahbar.example"

func metadataServer(roles []string) http.Handler {
	return New(config.Config{JWTSecret: testSecret, PublicBaseURL: testBase, OAuthAllowedRoles: roles}, nil).Handler()
}

func getJSON(t *testing.T, h http.Handler, path string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out
}

func TestProtectedResourceMetadataNamesResourceAndIssuer(t *testing.T) {
	h := metadataServer(nil)
	for _, path := range []string{"/.well-known/oauth-protected-resource", "/.well-known/oauth-protected-resource/mcp"} {
		rec, doc := getJSON(t, h, path)
		if rec.Code != 200 {
			t.Fatalf("%s: status %d", path, rec.Code)
		}
		if doc["resource"] != testBase+"/mcp" {
			t.Fatalf("%s: resource = %v", path, doc["resource"])
		}
		servers, _ := doc["authorization_servers"].([]any)
		if len(servers) != 1 || servers[0] != testBase {
			t.Fatalf("%s: authorization_servers = %v", path, doc["authorization_servers"])
		}
	}
}

// Story: mcp-schnittstelle: Metadaten des Autorisierungsservers
func TestAuthorizationServerMetadata(t *testing.T) {
	h := metadataServer(nil)
	var first map[string]any
	for _, path := range []string{
		"/.well-known/oauth-authorization-server", "/.well-known/oauth-authorization-server/mcp",
	} {
		rec, doc := getJSON(t, h, path)
		if rec.Code != 200 {
			t.Fatalf("%s: status %d", path, rec.Code)
		}
		if first == nil {
			first = doc
		} else if !jsonEqual(first, doc) {
			t.Fatalf("%s differs from the first document", path)
		}
	}
	want := map[string]string{
		"issuer": testBase, "authorization_endpoint": testBase + "/oauth/authorize",
		"token_endpoint": testBase + "/oauth/token", "registration_endpoint": testBase + "/oauth/register",
		"revocation_endpoint": testBase + "/oauth/revoke",
	}
	for key, value := range want {
		if first[key] != value {
			t.Errorf("%s = %v, want %s", key, first[key], value)
		}
	}
	if got := strings.Join(stringList(first["code_challenge_methods_supported"]), ","); got != "S256" {
		t.Errorf("code_challenge_methods_supported = %q, want only S256", got)
	}
	if got := strings.Join(stringList(first["token_endpoint_auth_methods_supported"]), ","); got != "none" {
		t.Errorf("token_endpoint_auth_methods_supported = %q, want only none", got)
	}
	if first["authorization_response_iss_parameter_supported"] != true {
		t.Error("the iss response parameter must be advertised")
	}
}

func jsonEqual(a, b map[string]any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

func stringList(v any) []string {
	items, _ := v.([]any)
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.(string))
	}
	return out
}

func TestMCPChallengePointsClientsAtTheResourceMetadata(t *testing.T) {
	h := metadataServer(nil)
	want := `resource_metadata="` + testBase + `/.well-known/oauth-protected-resource"`
	for name, header := range map[string]string{"no token": "", "unknown token": "Bearer not-a-token"} {
		req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{}`))
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		challenge := rec.Header().Get("WWW-Authenticate")
		if rec.Code != 401 || !strings.HasPrefix(challenge, "Bearer ") || !strings.Contains(challenge, want) {
			t.Errorf("%s: status %d, WWW-Authenticate %q", name, rec.Code, challenge)
		}
		if got := strings.Contains(challenge, `error="invalid_token"`); got != (header != "") {
			t.Errorf("%s: invalid_token in challenge = %v", name, got)
		}
	}
}

func TestResourceIndicatorMatching(t *testing.T) {
	s := New(config.Config{PublicBaseURL: testBase}, nil)
	for resource, want := range map[string]bool{
		testBase + "/mcp": true, testBase + "/mcp/": true, testBase: true, testBase + "/": true,
		testBase + "/api/v1": false, "https://evil.example/mcp": false, "": false, testBase + "/mcpx": false,
	} {
		if got := s.resourceMatches(resource); got != want {
			t.Errorf("resourceMatches(%q) = %v, want %v", resource, got, want)
		}
	}
}

func TestOAuthRolePolicy(t *testing.T) {
	all := New(config.Config{}, nil)
	if !all.oauthRoleAllowed([]string{"betreuungskraft"}) {
		t.Error("nil policy must allow every role")
	}
	restricted := New(config.Config{OAuthAllowedRoles: []string{"buero", "pdl"}}, nil)
	if !restricted.oauthRoleAllowed([]string{"pdl"}) || restricted.oauthRoleAllowed([]string{"betreuungskraft"}) {
		t.Error("a whitelist must allow exactly its roles")
	}
	if !restricted.oauthRoleAllowed([]string{"betreuungskraft", "pdl"}) {
		t.Error("one listed role must be enough")
	}
	none := New(config.Config{OAuthAllowedRoles: []string{}}, nil)
	if none.oauthRoleAllowed([]string{"buero"}) {
		t.Error("an empty whitelist must allow no role")
	}
}

func TestOpaqueTokensArePrefixedRandomAndHashed(t *testing.T) {
	a, hashA, err := newOpaqueToken(accessTokenPrefix)
	if err != nil {
		t.Fatal(err)
	}
	b, _, _ := newOpaqueToken(accessTokenPrefix)
	if !strings.HasPrefix(a, "nat_") || a == b || len(a) < 40 {
		t.Fatalf("token %q", a)
	}
	if hashA != hashOpaqueToken(a) || strings.Contains(hashA, a) || len(hashA) != 64 {
		t.Fatalf("hash %q", hashA)
	}
	if !slices.Contains([]string{"nat_", "nrt_", "noc_"}, a[:4]) {
		t.Fatal("unexpected prefix")
	}
}

// Nahbar is an OAuth 2.0 authorization server, not an OpenID provider: it has
// no ID tokens, userinfo or JWKS. Serving its document under the OIDC name
// would advertise an OpenID Connect provider it is not.
func TestNoOpenIDConnectDiscovery(t *testing.T) {
	h := metadataServer(nil)
	for _, path := range []string{"/.well-known/openid-configuration", "/.well-known/openid-configuration/mcp"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", path, rec.Code)
		}
	}
}
