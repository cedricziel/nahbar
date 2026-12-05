//go:build security

package securitytest

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"matthias/api/internal/oauthtest"
)

var (
	appOnce sync.Once
	appID   string
	appErr  error
)

// registeredApp returns one client id for the whole run: registrations are
// rate limited per address, and a client may be authorized many times.
func registeredApp(t *testing.T) string {
	t.Helper()
	appOnce.Do(func() {
		var c *oauthtest.Client
		if c, appErr = oauthtest.New(baseURL(t)); appErr == nil {
			appID, _, appErr = c.Register("security-suite app")
		}
	})
	if appErr != nil {
		t.Fatal(appErr)
	}
	return appID
}

// connected runs the whole OAuth flow as the office user of a tenant, so a
// test can spend its codes and tokens without touching the fixture's grant.
// Each call has its own cookie jar and its own grant.
func connected(t *testing.T, f *tenantFx) (*oauthtest.Client, string, oauthtest.Tokens) {
	t.Helper()
	client, err := oauthtest.New(f.office().base)
	if err != nil {
		t.Fatal(err)
	}
	id := registeredApp(t)
	tokens, err := client.ConnectAs(id, f.office().email, envOr("SECURITY_PASSWORD", "demo1234"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { revokeGrantOf(t, f, id) })
	return client, id, tokens
}

// revokeGrantOf removes the grant of clientID through the REST API.
func revokeGrantOf(t *testing.T, f *tenantFx, clientID string) {
	t.Helper()
	for _, g := range f.office().get(t, "/api/v1/oauth/grants").items(t) {
		if g["clientId"] == clientID {
			f.office().do(t, "DELETE", "/api/v1/oauth/grants/"+g["id"].(string), nil)
		}
	}
}

func mcpStatus(t *testing.T, c *oauthtest.Client, token string) int {
	t.Helper()
	status, err := c.ToolsStatus(token)
	if err != nil {
		t.Fatal(err)
	}
	return status
}

func TestOAuthMCPChallengeNamesTheMetadata(t *testing.T) {
	a, _ := tenants(t)
	for name, token := range map[string]string{"no token": "", "unknown token": "nat_" + strings.Repeat("0", 43)} {
		res := send(t, a.office().base, token, "POST", "/mcp", rpc("tools/list", nil))
		if res.status != http.StatusUnauthorized {
			t.Errorf("%s: status %d, want 401", name, res.status)
		}
	}
	req, _ := http.NewRequest("POST", a.office().base+"/mcp", strings.NewReader(`{}`))
	res, err := httpClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if got := res.Header.Get("WWW-Authenticate"); !strings.HasPrefix(got, "Bearer") || !strings.Contains(got, `resource_metadata="`) {
		t.Errorf("WWW-Authenticate = %q, want a Bearer challenge with resource_metadata", got)
	}
}

// TestOAuthTokensOnlyWorkOnMCP: an access or refresh token on any REST route
// would let a connected assistant act with the user's whole API reach.
func TestOAuthTokensOnlyWorkOnMCP(t *testing.T) {
	a, _ := tenants(t)
	base := baseURL(t)
	tokens := a.oauth.tokens
	for _, r := range routes {
		if r.Public || r.Pattern == "/mcp" {
			continue
		}
		path := r.path(unknownID)
		for name, token := range map[string]string{"OAuth access token": tokens.Access, "OAuth refresh token": tokens.Refresh} {
			if res := send(t, base, token, r.Method, path, map[string]any{}); res.status != http.StatusUnauthorized {
				t.Errorf("%s %s with %s: status %d, want 401", r.Method, path, name, res.status)
			}
		}
	}
	if got := mcpStatus(t, a.oauth.client, tokens.Refresh); got != http.StatusUnauthorized {
		t.Errorf("refresh token on /mcp: status %d, want 401", got)
	}
	if got := mcpStatus(t, a.oauth.client, tokens.Access); got != http.StatusOK {
		t.Errorf("access token on /mcp: status %d, want 200", got)
	}
}

func TestOAuthMCPStaysInTheUsersTenant(t *testing.T) {
	a, b := tenants(t)
	who := mcpCall(t, a.office().base, a.oauth.tokens.Access, "whoami", nil)
	if who.isError || !strings.Contains(who.text, a.office().tenantName) || strings.Contains(who.text, b.office().tenantName) {
		t.Errorf("whoami through OAuth does not name only tenant A: %s", who.text)
	}
	// Another tenant's grant cannot be listed or revoked.
	own := a.office().get(t, "/api/v1/oauth/grants?scope=tenant").body
	for _, id := range b.ids["oauthGrant"] {
		if strings.Contains(string(own), id) {
			t.Errorf("tenant A lists tenant B's grant %s", id)
		}
		if res := a.office().do(t, "DELETE", "/api/v1/oauth/grants/"+id, nil); !denied(res.status) {
			t.Errorf("tenant A revokes tenant B's grant: status %d", res.status)
		}
	}
	if got := mcpStatus(t, b.oauth.client, b.oauth.tokens.Access); got != http.StatusOK {
		t.Errorf("tenant B's grant stopped working after tenant A's probes: status %d", got)
	}
}

func TestOAuthAuthorizationRefusesWhatItCannotVouchFor(t *testing.T) {
	a, _ := tenants(t)
	client, err := oauthtest.New(a.office().base)
	if err != nil {
		t.Fatal(err)
	}
	id := registeredApp(t)

	// An unregistered redirect gets an error page and never a redirect.
	bad := client.NewAuthz(id)
	bad.RedirectURI = "https://attacker.example/callback"
	res, err := client.OpenAuthorize(bad.Query())
	if err != nil {
		t.Fatal(err)
	}
	if res.Status < 400 || res.Header.Get("Location") != "" {
		t.Errorf("unregistered redirect_uri: status %d Location %q, want an error page", res.Status, res.Header.Get("Location"))
	}
	// A near miss is not a match either.
	near := client.NewAuthz(id)
	near.RedirectURI = oauthtest.RedirectURI + "/"
	if res, _ := client.OpenAuthorize(near.Query()); res.Status < 400 || res.Header.Get("Location") != "" {
		t.Errorf("redirect_uri with a trailing slash: status %d Location %q", res.Status, res.Header.Get("Location"))
	}
	// The page cannot be framed or scripted.
	ok, err := client.OpenAuthorize(client.NewAuthz(id).Query())
	if err != nil || ok.Status != http.StatusOK {
		t.Fatalf("authorization page: %v %d", err, ok.Status)
	}
	if csp := ok.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "frame-ancestors 'none'") || strings.Contains(csp, "unsafe-inline") {
		t.Errorf("authorization page CSP = %q", csp)
	}

	// Errors with a valid redirect go to the client, not to the page.
	for name, mutate := range map[string]func(q url.Values){
		"no PKCE":        func(q url.Values) { q.Del("code_challenge") },
		"plain PKCE":     func(q url.Values) { q.Set("code_challenge_method", "plain") },
		"other audience": func(q url.Values) { q.Set("resource", "https://other.example/mcp") },
		"token response": func(q url.Values) { q.Set("response_type", "token") },
	} {
		q := client.NewAuthz(id).Query()
		mutate(q)
		res, err := client.OpenAuthorize(q)
		if err != nil {
			t.Fatal(err)
		}
		loc, _ := url.Parse(res.Header.Get("Location"))
		if res.Status != http.StatusSeeOther && res.Status != http.StatusFound || loc == nil || loc.Query().Get("error") == "" || loc.Query().Get("code") != "" {
			t.Errorf("%s: status %d Location %q, want an error redirect", name, res.Status, res.Header.Get("Location"))
		}
	}
}

func TestOAuthCodesAreSingleUseAndBoundToPKCE(t *testing.T) {
	a, _ := tenants(t)
	client, err := oauthtest.New(a.office().base)
	if err != nil {
		t.Fatal(err)
	}
	id := registeredApp(t)
	t.Cleanup(func() { revokeGrantOf(t, a, id) })
	password := envOr("SECURITY_PASSWORD", "demo1234")

	// A wrong verifier burns nothing it should not and gives no token.
	az := client.NewAuthz(id)
	code, err := client.Authorize(az, a.office().email, password)
	if err != nil {
		t.Fatal(err)
	}
	wrong := az
	wrong.Verifier = az.Verifier + "x"
	res, _ := client.Exchange(wrong, code)
	if res.Status != http.StatusBadRequest || res.JSON()["error"] != "invalid_grant" {
		t.Errorf("wrong verifier: %d %s, want 400 invalid_grant", res.Status, res.Body)
	}

	// A fresh code works once; the replay fails and takes the first token with it.
	az = client.NewAuthz(id)
	code, err = client.Authorize(az, a.office().email, password)
	if err != nil {
		t.Fatal(err)
	}
	first, err := client.Exchange(az, code)
	if err != nil {
		t.Fatal(err)
	}
	tokens, err := oauthtest.ParseTokens(first)
	if err != nil {
		t.Fatal(err)
	}
	if got := mcpStatus(t, client, tokens.Access); got != http.StatusOK {
		t.Fatalf("fresh access token: status %d", got)
	}
	replay, _ := client.Exchange(az, code)
	if replay.Status != http.StatusBadRequest || replay.JSON()["error"] != "invalid_grant" {
		t.Errorf("code replay: %d %s, want 400 invalid_grant", replay.Status, replay.Body)
	}
	if got := mcpStatus(t, client, tokens.Access); got != http.StatusUnauthorized {
		t.Errorf("access token after code replay: status %d, want 401", got)
	}
}

func TestOAuthRefreshReuseRevokesTheGrant(t *testing.T) {
	a, _ := tenants(t)
	client, id, first := connected(t, a)

	res, err := client.Refresh(id, first.Refresh)
	if err != nil {
		t.Fatal(err)
	}
	second, err := oauthtest.ParseTokens(res)
	if err != nil {
		t.Fatal(err)
	}
	if second.Refresh == first.Refresh || second.Access == first.Access {
		t.Error("refresh did not rotate the tokens")
	}
	if got := mcpStatus(t, client, second.Access); got != http.StatusOK {
		t.Errorf("rotated access token: status %d, want 200", got)
	}

	// Replaying the spent refresh token is theft evidence: the whole grant dies.
	reuse, _ := client.Refresh(id, first.Refresh)
	if reuse.Status != http.StatusBadRequest || reuse.JSON()["error"] != "invalid_grant" {
		t.Errorf("refresh reuse: %d %s, want 400 invalid_grant", reuse.Status, reuse.Body)
	}
	if got := mcpStatus(t, client, second.Access); got != http.StatusUnauthorized {
		t.Errorf("access token after refresh reuse: status %d, want 401", got)
	}
	if again, _ := client.Refresh(id, second.Refresh); again.Status != http.StatusBadRequest {
		t.Errorf("refresh token of a revoked grant: status %d, want 400", again.Status)
	}
}

func TestOAuthRevocationEndsAccess(t *testing.T) {
	a, _ := tenants(t)
	client, id, tokens := connected(t, a)
	other, _, otherTokens := connected(t, a)

	// Another client cannot revoke this grant's token.
	if res, _ := other.Revoke(a.oauth.clientID, tokens.Refresh); res.Status != http.StatusOK {
		t.Errorf("revocation by a foreign client: status %d, want 200 (RFC 7009)", res.Status)
	}
	if got := mcpStatus(t, client, tokens.Access); got != http.StatusOK {
		t.Errorf("a foreign client revoked the token: status %d", got)
	}
	if res, _ := client.Revoke(id, tokens.Refresh); res.Status != http.StatusOK {
		t.Errorf("revocation: status %d, want 200", res.Status)
	}
	if got := mcpStatus(t, client, tokens.Access); got != http.StatusUnauthorized {
		t.Errorf("access token after revocation: status %d, want 401", got)
	}
	if got := mcpStatus(t, other, otherTokens.Access); got != http.StatusOK {
		t.Errorf("revoking one app ended another: status %d", got)
	}

	// The user can end a grant from the app, and the token stops at once.
	client2, id2, tokens2 := connected(t, a)
	revokeGrantOf(t, a, id2)
	if got := mcpStatus(t, client2, tokens2.Access); got != http.StatusUnauthorized {
		t.Errorf("access token after the user revoked the app: status %d, want 401", got)
	}
}

// TestOAuthTokenOfABlockedUserStops uses a throwaway login: blocking a demo
// user would invalidate the sessions the rest of the suite shares.
func TestOAuthTokenOfABlockedUserStops(t *testing.T) {
	a, _ := tenants(t)
	office := a.office()
	suffix := strings.ToLower(rand.Text()[:10])
	employee := map[string]any{
		"firstName": "Security", "lastName": "OAuth " + suffix, "email": "security-oauth-" + suffix + "@example.invalid",
		"employmentType": "full_time", "weeklyHours": 40, "vacationDays": 30, "qualifications": []any{},
		"team": "Security", "location": "Düsseldorf", "homeAddress": "Testweg 2, 40217 Düsseldorf",
		"homeLat": 51.20, "homeLng": 6.75, "startDate": time.Now().AddDate(0, -3, 0).Format("2006-01-02"), "active": true,
	}
	res := office.do(t, "POST", "/api/v1/employees", employee)
	if res.status != http.StatusCreated {
		t.Fatalf("create employee: status %d: %s", res.status, res.body)
	}
	employeeID := res.json(t)["id"].(string)
	t.Cleanup(func() {
		employee["active"] = false
		office.do(t, "PUT", "/api/v1/employees/"+employeeID, employee)
	})
	res = office.do(t, "POST", "/api/v1/users", map[string]any{"email": employee["email"], "role": "field", "employeeId": employeeID})
	if res.status != http.StatusCreated {
		t.Fatalf("create login: status %d: %s", res.status, res.body)
	}
	created := res.json(t)
	userID := created["user"].(map[string]any)["id"].(string)
	t.Cleanup(func() { office.do(t, "POST", "/api/v1/users/"+userID+"/block", nil) })
	password := "Security-" + rand.Text()
	if res := send(t, office.base, "", "POST", "/api/v1/auth/set-password", map[string]string{
		"token": created["link"].(map[string]any)["token"].(string), "password": password,
	}); res.status != http.StatusNoContent {
		t.Fatalf("set password: status %d: %s", res.status, res.body)
	}

	client, err := oauthtest.New(office.base)
	if err != nil {
		t.Fatal(err)
	}
	tokens, err := client.ConnectAs(registeredApp(t), employee["email"].(string), password)
	if err != nil {
		t.Fatal(err)
	}
	if got := mcpStatus(t, client, tokens.Access); got != http.StatusOK {
		t.Fatalf("access token of an active user: status %d", got)
	}
	if res := office.do(t, "POST", "/api/v1/users/"+userID+"/block", nil); res.status != http.StatusOK {
		t.Fatalf("block: status %d: %s", res.status, res.body)
	}
	if got := mcpStatus(t, client, tokens.Access); got != http.StatusUnauthorized {
		t.Errorf("access token of a blocked user: status %d, want 401", got)
	}
	var authzErr *oauthtest.AuthzError
	if _, err := client.Authorize(client.NewAuthz(registeredApp(t)), employee["email"].(string), password); !errors.As(err, &authzErr) {
		t.Errorf("a blocked user signed in on the authorization page: %v", err)
	}
}

func TestOAuthRegistrationRefusesUnsafeClients(t *testing.T) {
	a, _ := tenants(t)
	client, err := oauthtest.New(a.office().base)
	if err != nil {
		t.Fatal(err)
	}
	for name, uris := range map[string][]string{
		"plain http": {"http://client.example/callback"},
		"javascript": {"javascript:alert(1)"},
		"fragment":   {"https://client.example/callback#x"},
		"userinfo":   {"https://user:pass@client.example/callback"},
	} {
		raw, _ := json.Marshal(map[string]any{
			"client_name": "security-suite app", "redirect_uris": uris, "token_endpoint_auth_method": "none",
		})
		res, err := client.Do("POST", client.Meta.RegisterPath, raw, "application/json")
		if err != nil {
			t.Fatal(err)
		}
		if res.Status != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400: %s", name, res.Status, res.Body)
		}
	}
}
