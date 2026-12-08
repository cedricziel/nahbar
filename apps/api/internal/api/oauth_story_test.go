package api

import (
	"context"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/retention"
)

// Story: mcp-schnittstelle: Client entdeckt den Autorisierungsserver
func TestClientFollowsTheChallengeToTheAuthorizationServer(t *testing.T) {
	h := metadataServer(nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/mcp", strings.NewReader(`{}`)))
	challenge := rec.Header().Get("WWW-Authenticate")
	_, after, found := strings.Cut(challenge, `resource_metadata="`)
	if rec.Code != 401 || !found {
		t.Fatalf("status %d, WWW-Authenticate %q", rec.Code, challenge)
	}
	metadataURL, _, _ := strings.Cut(after, `"`)
	if metadataURL != testBase+"/.well-known/oauth-protected-resource" {
		t.Fatalf("resource_metadata = %q", metadataURL)
	}
	parsed, err := url.Parse(metadataURL)
	if err != nil {
		t.Fatal(err)
	}
	_, doc := getJSON(t, h, parsed.Path)
	if doc["resource"] != testBase+"/mcp" {
		t.Errorf("resource = %v", doc["resource"])
	}
	if servers, _ := doc["authorization_servers"].([]any); len(servers) != 1 || servers[0] != testBase {
		t.Errorf("authorization_servers = %v", doc["authorization_servers"])
	}
	// The issuer the resource names serves the authorization-server metadata.
	_, server := getJSON(t, h, "/.well-known/oauth-authorization-server")
	if server["issuer"] != testBase {
		t.Errorf("issuer = %v", server["issuer"])
	}
}

// Story: mcp-schnittstelle: Eigene Freigabe widerrufen
func TestRevokingOwnGrantRejectsItsAccessAndRefreshTokens(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	clientID, tokens := e.connect(t, fx, "field")
	grant := e.scalar(t, `SELECT id::text FROM oauth_grants WHERE tenant_id=$1`, fx.ID)
	if status, _, _ := e.mcpRaw(tokens["access_token"].(string), toolsList); status != 200 {
		t.Fatalf("before the revocation: %d", status)
	}

	e.expect(t, 204, "DELETE", "/api/v1/oauth/grants/"+grant, fx.Tokens["field"], nil)

	if status, _, _ := e.mcpRaw(tokens["access_token"].(string), toolsList); status != 401 {
		t.Errorf("access token after the revocation: %d, want 401", status)
	}
	oauthErrorOf(t, e.postForm("/oauth/token", refreshForm(clientID, tokens["refresh_token"].(string))), 400, "invalid_grant")
}

// Story: mcp-schnittstelle: Abgelaufenes aufräumen
func TestRetentionRunRemovesWhatHasExpired(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	_, live := e.connect(t, fx, "office")
	_, aged := e.connect(t, fx, "pdl")
	exists := func(table, id string) bool {
		return e.scalar(t, `SELECT EXISTS(SELECT 1 FROM `+table+` WHERE id=$1)::text`, id) == "true"
	}
	grantOf := func(role string) string {
		return e.scalar(t, `SELECT id::text FROM oauth_grants WHERE tenant_id=$1 AND user_id=(SELECT id FROM users WHERE tenant_id=$1 AND role=$2)`, fx.ID, role)
	}
	liveGrant, agedGrant := grantOf("office"), grantOf("pdl")
	token := func(plain any) string {
		return e.scalar(t, `SELECT id::text FROM oauth_tokens WHERE token_hash=$1`, hashOpaqueToken(plain.(string)))
	}
	liveAccess, liveRefresh := token(live["access_token"]), token(live["refresh_token"])
	e.exec(t, `UPDATE oauth_grants SET created_at = now() - interval '91 days' WHERE id=$1`, agedGrant)

	user := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='teamlead'`, fx.ID)
	client := e.newClient(t, "Nie genutzt")
	e.exec(t, `UPDATE oauth_clients SET created_at = now() - interval '2 days' WHERE id=$1`, client)
	abandoned := e.scalar(t, `INSERT INTO oauth_grants (tenant_id, user_id, client_id, resource, created_at)
		VALUES ($1,$2,$3,$4, now() - interval '2 days') RETURNING id::text`, fx.ID, user, client, testBase+"/mcp")
	expiredAccess := e.scalar(t, `INSERT INTO oauth_tokens (tenant_id, grant_id, kind, token_hash, expires_at)
		VALUES ($1,$2,'access',md5(random()::text), now() - interval '1 minute') RETURNING id::text`, fx.ID, liveGrant)
	spentRefresh := e.scalar(t, `INSERT INTO oauth_tokens (tenant_id, grant_id, kind, token_hash, expires_at, used_at)
		VALUES ($1,$2,'refresh',md5(random()::text), now() + interval '5 days', now()) RETURNING id::text`, fx.ID, liveGrant)
	oldCode := e.scalar(t, `INSERT INTO oauth_codes (tenant_id, grant_id, code_hash, redirect_uri, code_challenge, expires_at)
		VALUES ($1,$2,md5(random()::text),$3,'c', now() - interval '2 hours') RETURNING id::text`, fx.ID, liveGrant, testRedirect)

	if _, err := retention.PurgeOAuth(context.Background(), e.app, time.Now()); err != nil {
		t.Fatal(err)
	}

	for name, tc := range map[string]struct {
		table, id string
		kept      bool
	}{
		"expired access token":                {"oauth_tokens", expiredAccess, false},
		"expired code":                        {"oauth_codes", oldCode, false},
		"grant nobody redeemed":               {"oauth_grants", abandoned, false},
		"grant past 90 days":                  {"oauth_grants", agedGrant, false},
		"client nobody used":                  {"oauth_clients", client, false},
		"live access token":                   {"oauth_tokens", liveAccess, true},
		"live refresh token":                  {"oauth_tokens", liveRefresh, true},
		"rotated refresh token before expiry": {"oauth_tokens", spentRefresh, true},
		"live grant":                          {"oauth_grants", liveGrant, true},
	} {
		if got := exists(tc.table, tc.id); got != tc.kept {
			t.Errorf("%s: exists=%v, want %v", name, got, tc.kept)
		}
	}
	if e.accessValid(t, aged["access_token"].(string)) {
		t.Error("a token of the purged grant still resolves")
	}
}
