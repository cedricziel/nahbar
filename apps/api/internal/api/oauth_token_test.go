package api

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"matthias/api/internal/config"
)

// Story: mcp-schnittstelle: Code einlösen
func TestTokenExchangeIssuesBoundHashedTokens(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	verifier, challenge := pkcePair()
	clientID := e.newClient(t, "Mein Assistent")
	code, _ := e.authorize(t, fx, "office", clientID, challenge)

	rec := e.postForm("/oauth/token", tokenForm(clientID, code, verifier))
	if rec.Code != 200 || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Pragma") != "no-cache" {
		t.Fatalf("status %d, headers %v", rec.Code, rec.Header())
	}
	out := decodeBody(t, rec)
	access, refresh := out["access_token"].(string), out["refresh_token"].(string)
	if !strings.HasPrefix(access, "nat_") || !strings.HasPrefix(refresh, "nrt_") || out["token_type"] != "Bearer" || out["expires_in"] != float64(3600) {
		t.Fatalf("response %v", out)
	}
	for _, plain := range []string{access, refresh} {
		if n := e.scalar(t, `SELECT count(*)::text FROM oauth_tokens WHERE token_hash=$1`, plain); n != "0" {
			t.Fatal("a token was stored in plaintext")
		}
	}
	if got := e.scalar(t, `SELECT kind || ':' || round(extract(epoch FROM expires_at - now()) / 3600)::text FROM oauth_tokens WHERE token_hash=$1`, hashOpaqueToken(access)); got != "access:1" {
		t.Errorf("access token row %q", got)
	}
	if got := e.scalar(t, `SELECT kind || ':' || round(extract(epoch FROM expires_at - now()) / 86400)::text FROM oauth_tokens WHERE token_hash=$1`, hashOpaqueToken(refresh)); got != "refresh:30" {
		t.Errorf("refresh token row %q", got)
	}
	if !e.accessValid(t, access) {
		t.Error("the access token must resolve for the MCP resource")
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM oauth_grants WHERE tenant_id=$1 AND activated_at IS NOT NULL`, fx.ID); n != "1" {
		t.Errorf("the grant was not activated: %s", n)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action='oauth.token' AND oauth_grant_id IS NOT NULL AND role='buero'`, fx.ID); n != "1" {
		t.Errorf("token issuance not audited: %s", n)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND (after::text LIKE '%'||$2||'%' OR after::text LIKE '%'||$3||'%')`, fx.ID, access, refresh); n != "0" {
		t.Error("a token leaked into the audit log")
	}
}

// Story: mcp-schnittstelle: Code wiederverwendet
func TestCodeReplayIsRejectedAndRevokesTheGrant(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	verifier, challenge := pkcePair()
	clientID := e.newClient(t, "Mein Assistent")
	code, _ := e.authorize(t, fx, "office", clientID, challenge)
	first := decodeBody(t, e.postForm("/oauth/token", tokenForm(clientID, code, verifier)))

	oauthErrorOf(t, e.postForm("/oauth/token", tokenForm(clientID, code, verifier)), 400, "invalid_grant")
	if e.accessValid(t, first["access_token"].(string)) {
		t.Error("tokens issued from a replayed code must stop working")
	}
	oauthErrorOf(t, e.postForm("/oauth/token", refreshForm(clientID, first["refresh_token"].(string))), 400, "invalid_grant")
	if got := e.scalar(t, `SELECT revoked_reason FROM oauth_grants WHERE tenant_id=$1`, fx.ID); got != "code_reuse" {
		t.Errorf("revoked_reason = %q", got)
	}
}

// Story: mcp-schnittstelle: PKCE passt nicht
func TestCodeExchangeChecksPKCEClientRedirectAndExpiry(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	verifier, challenge := pkcePair()
	clientID := e.newClient(t, "Mein Assistent")
	other := e.newClient(t, "Anderer Client")
	mutate := func(f func(url.Values)) func(code string) url.Values {
		return func(code string) url.Values { v := tokenForm(clientID, code, verifier); f(v); return v }
	}
	cases := map[string]struct {
		form   func(string) url.Values
		status int
		code   string
	}{
		"wrong verifier":         {mutate(func(v url.Values) { v.Set("code_verifier", strings.Repeat("x", 50)) }), 400, "invalid_grant"},
		"malformed verifier":     {mutate(func(v url.Values) { v.Set("code_verifier", "short") }), 400, "invalid_grant"},
		"missing verifier":       {mutate(func(v url.Values) { v.Del("code_verifier") }), 400, "invalid_request"},
		"wrong redirect":         {mutate(func(v url.Values) { v.Set("redirect_uri", "https://client.example/other") }), 400, "invalid_grant"},
		"missing redirect":       {mutate(func(v url.Values) { v.Del("redirect_uri") }), 400, "invalid_request"},
		"another client":         {mutate(func(v url.Values) { v.Set("client_id", other) }), 400, "invalid_grant"},
		"unknown client":         {mutate(func(v url.Values) { v.Set("client_id", "00000000-0000-0000-0000-000000000000") }), 401, "invalid_client"},
		"no client":              {mutate(func(v url.Values) { v.Del("client_id") }), 401, "invalid_client"},
		"foreign resource":       {mutate(func(v url.Values) { v.Set("resource", "https://other.example/mcp") }), 400, "invalid_target"},
		"unknown code":           {func(string) url.Values { return tokenForm(clientID, "noc_unknown", verifier) }, 400, "invalid_grant"},
		"unsupported grant type": {mutate(func(v url.Values) { v.Set("grant_type", "client_credentials") }), 400, "unsupported_grant_type"},
		"no grant type":          {mutate(func(v url.Values) { v.Del("grant_type") }), 400, "invalid_request"},
	}
	for name, tc := range cases {
		code, _ := e.authorize(t, fx, "office", clientID, challenge)
		oauthErrorOf(t, e.postForm("/oauth/token", tc.form(code)), tc.status, tc.code)
		if n := e.scalar(t, `SELECT count(*)::text FROM oauth_tokens WHERE tenant_id=$1`, fx.ID); n != "0" {
			t.Fatalf("%s issued tokens", name)
		}
	}

	code, _ := e.authorize(t, fx, "office", clientID, challenge)
	e.exec(t, `UPDATE oauth_codes SET expires_at = now() - interval '1 second' WHERE code_hash=$1`, hashOpaqueToken(code))
	oauthErrorOf(t, e.postForm("/oauth/token", tokenForm(clientID, code, verifier)), 400, "invalid_grant")
}

func TestCodeExchangeIsRefusedForABlockedUser(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	verifier, challenge := pkcePair()
	clientID := e.newClient(t, "Mein Assistent")
	code, _ := e.authorize(t, fx, "office", clientID, challenge)
	e.exec(t, `UPDATE users SET active=false WHERE tenant_id=$1 AND role='office'`, fx.ID)
	oauthErrorOf(t, e.postForm("/oauth/token", tokenForm(clientID, code, verifier)), 400, "invalid_grant")
}

// Story: mcp-schnittstelle: Refresh-Rotation
// Story: mcp-schnittstelle: Wiederverwendung eines rotierten Tokens
func TestRefreshRotatesAndReuseRevokesTheWholeGrant(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	clientID, first := e.connect(t, fx, "office")
	refresh1, access1 := first["refresh_token"].(string), first["access_token"].(string)

	rec := e.postForm("/oauth/token", refreshForm(clientID, refresh1))
	if rec.Code != 200 {
		t.Fatalf("refresh: %d %s", rec.Code, rec.Body)
	}
	second := decodeBody(t, rec)
	refresh2, access2 := second["refresh_token"].(string), second["access_token"].(string)
	if refresh2 == refresh1 || access2 == access1 || !strings.HasPrefix(refresh2, "nrt_") {
		t.Fatalf("tokens were not rotated: %v", second)
	}
	if !e.accessValid(t, access2) {
		t.Fatal("the new access token must work")
	}

	// The rotated token comes back, as if stolen: the family is revoked.
	oauthErrorOf(t, e.postForm("/oauth/token", refreshForm(clientID, refresh1)), 400, "invalid_grant")
	if e.accessValid(t, access2) || e.accessValid(t, access1) {
		t.Error("reuse must revoke every access token of the grant")
	}
	oauthErrorOf(t, e.postForm("/oauth/token", refreshForm(clientID, refresh2)), 400, "invalid_grant")
	if got := e.scalar(t, `SELECT revoked_reason FROM oauth_grants WHERE tenant_id=$1`, fx.ID); got != "refresh_reuse" {
		t.Errorf("revoked_reason = %q", got)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action='oauth.revoke'`, fx.ID); n != "1" {
		t.Errorf("revocation not audited: %s", n)
	}
}

func TestRefreshRejectsOtherClientsExpiryAndBlockedUsers(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	clientID, tokens := e.connect(t, fx, "office")
	refresh := tokens["refresh_token"].(string)
	other := e.newClient(t, "Anderer Client")

	oauthErrorOf(t, e.postForm("/oauth/token", refreshForm(other, refresh)), 400, "invalid_grant")
	oauthErrorOf(t, e.postForm("/oauth/token", refreshForm(clientID, "nrt_unknown")), 400, "invalid_grant")
	oauthErrorOf(t, e.postForm("/oauth/token", url.Values{"grant_type": {"refresh_token"}, "client_id": {clientID}}), 400, "invalid_request")

	e.exec(t, `UPDATE users SET active=false WHERE tenant_id=$1 AND role='office'`, fx.ID)
	oauthErrorOf(t, e.postForm("/oauth/token", refreshForm(clientID, refresh)), 400, "invalid_grant")
	e.exec(t, `UPDATE users SET active=true WHERE tenant_id=$1 AND role='office'`, fx.ID)

	e.exec(t, `UPDATE oauth_tokens SET expires_at = now() - interval '1 second' WHERE token_hash=$1`, hashOpaqueToken(refresh))
	oauthErrorOf(t, e.postForm("/oauth/token", refreshForm(clientID, refresh)), 400, "invalid_grant")
}

func TestRefreshRechecksTheRolePolicy(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	clientID, tokens := e.connect(t, fx, "office")

	narrowed := *e
	narrowed.handler = New(config.Config{
		JWTSecret: testSecret, TokenTTLHours: 1, PublicBaseURL: testBase, OAuthAllowedRoles: []string{"pdl"},
	}, e.app).Handler()
	oauthErrorOf(t, narrowed.postForm("/oauth/token", refreshForm(clientID, tokens["refresh_token"].(string))), 400, "invalid_grant")

	// Allowing the role again lets the same, unspent refresh token through.
	if rec := e.postForm("/oauth/token", refreshForm(clientID, tokens["refresh_token"].(string))); rec.Code != 200 {
		t.Fatalf("refresh after the policy allows the role: %d %s", rec.Code, rec.Body)
	}
}

func TestRevokeEndsTheGrantFromAnyOfItsTokens(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	for _, which := range []string{"access_token", "refresh_token"} {
		clientID, tokens := e.connect(t, fx, "office")
		rec := e.postForm("/oauth/revoke", url.Values{"token": {tokens[which].(string)}, "client_id": {clientID}})
		if rec.Code != 200 {
			t.Fatalf("revoke %s: %d %s", which, rec.Code, rec.Body)
		}
		if e.accessValid(t, tokens["access_token"].(string)) {
			t.Errorf("revoking the %s left the access token valid", which)
		}
		oauthErrorOf(t, e.postForm("/oauth/token", refreshForm(clientID, tokens["refresh_token"].(string))), 400, "invalid_grant")
	}
}

func TestRevokeDoesNotRevealOrTouchForeignTokens(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	clientID, tokens := e.connect(t, fx, "office")
	other := e.newClient(t, "Anderer Client")

	if rec := e.postForm("/oauth/revoke", url.Values{"token": {"nat_unknown"}}); rec.Code != 200 {
		t.Errorf("unknown token: %d", rec.Code)
	}
	if rec := e.postForm("/oauth/revoke", url.Values{"token": {tokens["access_token"].(string)}, "client_id": {other}}); rec.Code != 200 {
		t.Errorf("token of another client: %d", rec.Code)
	}
	if !e.accessValid(t, tokens["access_token"].(string)) {
		t.Fatal("a client revoked a token it does not own")
	}
	oauthErrorOf(t, e.postForm("/oauth/revoke", url.Values{}), 400, "invalid_request")
	_ = clientID
}

// Story: mcp-schnittstelle: Passwortwechsel beendet Freigaben
func TestPasswordChangeEndsEveryGrantOfTheUser(t *testing.T) {
	for name, change := range map[string]string{
		"new password": `UPDATE users SET password_hash='$argon2id$other', password_changed_at=now() WHERE tenant_id=$1 AND role='office'`,
		"reset link":   `UPDATE users SET password_hash=NULL WHERE tenant_id=$1 AND role='office'`,
	} {
		t.Run(name, func(t *testing.T) {
			e := oauthEnv(t, nil)
			fx := e.newTenant(t)
			clientID, tokens := e.connect(t, fx, "office")
			_, other := e.connect(t, fx, "pdl")

			e.exec(t, change, fx.ID)

			if e.accessValid(t, tokens["access_token"].(string)) {
				t.Error("the access token survived the password change")
			}
			oauthErrorOf(t, e.postForm("/oauth/token", refreshForm(clientID, tokens["refresh_token"].(string))), 400, "invalid_grant")
			if got := e.scalar(t, `SELECT revoked_reason FROM oauth_grants g JOIN users u ON u.id=g.user_id WHERE g.tenant_id=$1 AND u.role='office'`, fx.ID); got != "password_changed" {
				t.Errorf("revoked_reason = %q", got)
			}
			if !e.accessValid(t, other["access_token"].(string)) {
				t.Error("another user's grant was revoked")
			}
			if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action='oauth.revoke' AND oauth_grant_id IS NOT NULL AND after->>'reason'='password_changed'`, fx.ID); n != "1" {
				t.Errorf("the revocation is audited %s times, want once", n)
			}
		})
	}
}

// Story: mcp-schnittstelle: Passwortwechsel beendet Freigaben
func TestRoleChangeKeepsTheGrantAlive(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	clientID, tokens := e.connect(t, fx, "office")

	e.exec(t, `UPDATE user_roles SET role_key='teamleitung' WHERE tenant_id=$1 AND role_key='buero'`, fx.ID)

	if !e.accessValid(t, tokens["access_token"].(string)) {
		t.Error("a role change must apply without a reconnect")
	}
	if rec := e.postForm("/oauth/token", refreshForm(clientID, tokens["refresh_token"].(string))); rec.Code != 200 {
		t.Errorf("refresh after a role change: %d %s", rec.Code, rec.Body)
	}
}

// registerAndConnect registers a client through the API with the given
// grant_types (none: field omitted) and walks the authorization for it.
func (e *itEnv) registerAndConnect(t *testing.T, fx tenantFx, grantTypes []string) (clientID string, tokens map[string]any) {
	t.Helper()
	body := registration(nil)
	if grantTypes != nil {
		body["grant_types"] = grantTypes
	}
	rec := e.postJSON("/oauth/register", body)
	if rec.Code != 201 {
		t.Fatalf("register: %d %s", rec.Code, rec.Body)
	}
	clientID = decodeBody(t, rec)["client_id"].(string)
	t.Cleanup(func() { _, _ = e.owner.Exec(context.Background(), `DELETE FROM oauth_clients WHERE id=$1`, clientID) })
	verifier, challenge := pkcePair()
	code, _ := e.authorize(t, fx, "office", clientID, challenge)
	rec = e.postForm("/oauth/token", tokenForm(clientID, code, verifier))
	if rec.Code != 200 {
		t.Fatalf("token: %d %s", rec.Code, rec.Body)
	}
	return clientID, decodeBody(t, rec)
}

// Story: mcp-schnittstelle: Kein Refresh ohne Registrierung
func TestRefreshTokensFollowTheRegisteredGrantTypes(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)

	_, both := e.registerAndConnect(t, fx, []string{"authorization_code", "refresh_token"})
	if _, ok := both["refresh_token"]; !ok {
		t.Error("a client that registered refresh_token gets one")
	}
	_, omitted := e.registerAndConnect(t, fx, nil)
	if _, ok := omitted["refresh_token"]; !ok {
		t.Error("a client that left grant_types out registers both, so it gets one")
	}

	clientID, codeOnly := e.registerAndConnect(t, fx, []string{"authorization_code"})
	if _, ok := codeOnly["refresh_token"]; ok {
		t.Error("a client that registered authorization_code only must not receive a refresh token")
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM oauth_tokens t JOIN oauth_grants g ON g.id=t.grant_id WHERE g.client_id=$1 AND t.kind='refresh'`, clientID); n != "0" {
		t.Errorf("%s refresh tokens stored for it", n)
	}
	oauthErrorOf(t, e.postForm("/oauth/token", refreshForm(clientID, "nrt_anything")), 400, "unauthorized_client")
}

// Story: mcp-schnittstelle: Unbekannter Client am Tokenendpunkt
func TestUnknownClientAtTheTokenEndpointGets401WithAChallenge(t *testing.T) {
	e := oauthEnv(t, nil)
	rec := e.postForm("/oauth/token", url.Values{"grant_type": {"refresh_token"}, "client_id": {"00000000-0000-0000-0000-000000000000"}})
	oauthErrorOf(t, rec, 401, "invalid_client")
	if got := rec.Header().Get("WWW-Authenticate"); !strings.HasPrefix(got, "Bearer") && !strings.HasPrefix(got, "Basic") {
		t.Errorf("WWW-Authenticate = %q, want a challenge (RFC 6749 5.2)", got)
	}
}

// Story: mcp-schnittstelle: Höchstdauer einer Freigabe
func TestGrantLifetimeIsCapped(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	clientID, tokens := e.connect(t, fx, "office")
	grant := e.scalar(t, `SELECT id::text FROM oauth_grants WHERE tenant_id=$1`, fx.ID)

	// Close to the cap, rotation cannot hand out tokens that outlive the grant.
	e.exec(t, `UPDATE oauth_grants SET created_at = now() - interval '2159 hours' WHERE id=$1`, grant)
	rec := e.postForm("/oauth/token", refreshForm(clientID, tokens["refresh_token"].(string)))
	if rec.Code != 200 {
		t.Fatalf("refresh near the cap: %d %s", rec.Code, rec.Body)
	}
	next := decodeBody(t, rec)
	if got := e.scalar(t, `SELECT (expires_at <= now() + interval '1 hour 1 minute')::text FROM oauth_tokens WHERE token_hash=$1`, hashOpaqueToken(next["refresh_token"].(string))); got != "true" {
		t.Error("the new refresh token outlives the grant's lifetime")
	}
	if got := e.scalar(t, `SELECT (expires_at <= now() + interval '1 hour 1 minute')::text FROM oauth_tokens WHERE token_hash=$1`, hashOpaqueToken(next["access_token"].(string))); got != "true" {
		t.Error("the new access token outlives the grant's lifetime")
	}

	// Past the cap the grant is over.
	e.exec(t, `UPDATE oauth_grants SET created_at = now() - interval '2184 hours' WHERE id=$1`, grant)
	oauthErrorOf(t, e.postForm("/oauth/token", refreshForm(clientID, next["refresh_token"].(string))), 400, "invalid_grant")
}
