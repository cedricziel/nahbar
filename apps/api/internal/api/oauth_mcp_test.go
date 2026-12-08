package api

import (
	"strings"
	"testing"

	"matthias/api/internal/config"
)

const toolsList = `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`

func (e *itEnv) mcpRaw(token, body string) (int, string, string) {
	rec := e.send("POST", "/mcp", strings.NewReader(body), withHeader("Authorization", "Bearer "+token), withHeader("Content-Type", "application/json"))
	return rec.Code, rec.Body.String(), rec.Header().Get("WWW-Authenticate")
}

func toolNamesIn(body string) []string {
	var names []string
	for _, part := range strings.Split(body, `"name":"`)[1:] {
		names = append(names, part[:strings.Index(part, `"`)])
	}
	return names
}

// Story: mcp-schnittstelle: Gültiges OAuth-Token
func TestMCPAcceptsAnOAuthAccessToken(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	_, tokens := e.connect(t, fx, "office")
	access := tokens["access_token"].(string)

	status, body, _ := e.mcpRaw(access, `{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
	if status != 200 || !strings.Contains(body, "nahbar-mcp") {
		t.Fatalf("initialize: %d %s", status, body)
	}
	status, body, _ = e.mcpRaw(access, toolsList)
	if status != 200 || !strings.Contains(body, "list_clients") {
		t.Fatalf("tools/list: %d %s", status, body)
	}
	status, body, _ = e.mcpRaw(access, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"whoami","arguments":{}}}`)
	if status != 200 || !strings.Contains(body, fx.Slug) || !strings.Contains(body, "office") {
		t.Fatalf("whoami: %d %s", status, body)
	}
	if got := e.scalar(t, `SELECT coalesce(g.last_used_at::text, '') FROM oauth_grants g WHERE g.tenant_id=$1`, fx.ID); got == "" {
		t.Error("the grant's last use was not recorded")
	}
}

// Story: mcp-schnittstelle: OAuth-Token an der REST-API
func TestOAuthTokenWorksOnMCPOnlyNeverOnTheRESTAPI(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	_, tokens := e.connect(t, fx, "office")
	access := tokens["access_token"].(string)
	for _, path := range []string{"/api/v1/me", "/api/v1/clients", "/api/v1/api-keys", "/api/v1/assistant/capabilities"} {
		if got, _ := e.call(t, "GET", path, access, nil); got != 401 {
			t.Errorf("GET %s with an OAuth token: %d, want 401", path, got)
		}
	}
	if got, _ := e.call(t, "POST", "/api/v1/assistant/chat", access, map[string]any{"message": "hilfe"}); got != 401 {
		t.Errorf("assistant chat with an OAuth token: %d", got)
	}
}

// Story: mcp-schnittstelle: Token für eine andere Ressource
func TestMCPRejectsTokensOfTheWrongAudienceExpiredAndRevoked(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	_, tokens := e.connect(t, fx, "office")
	access := tokens["access_token"].(string)
	hash := hashOpaqueToken(access)

	e.exec(t, `UPDATE oauth_grants SET resource='https://other.example/mcp' WHERE tenant_id=$1`, fx.ID)
	status, _, challenge := e.mcpRaw(access, toolsList)
	if status != 401 || !strings.Contains(challenge, `error="invalid_token"`) || !strings.Contains(challenge, "resource_metadata=") {
		t.Errorf("wrong audience: %d %q", status, challenge)
	}
	e.exec(t, `UPDATE oauth_grants SET resource=$2 WHERE tenant_id=$1`, fx.ID, testBase+"/mcp")

	e.exec(t, `UPDATE oauth_tokens SET expires_at = now() - interval '1 second' WHERE token_hash=$1`, hash)
	if status, _, _ := e.mcpRaw(access, toolsList); status != 401 {
		t.Errorf("expired token: %d", status)
	}
	e.exec(t, `UPDATE oauth_tokens SET expires_at = now() + interval '1 hour' WHERE token_hash=$1`, hash)
	if status, _, _ := e.mcpRaw(access, toolsList); status != 200 {
		t.Fatalf("restored token: %d", status)
	}

	e.exec(t, `UPDATE oauth_grants SET revoked_at = now() WHERE tenant_id=$1`, fx.ID)
	if status, _, _ := e.mcpRaw(access, toolsList); status != 401 {
		t.Errorf("revoked grant: %d", status)
	}
	if status, _, _ := e.mcpRaw("nat_made-up", toolsList); status != 401 {
		t.Errorf("unknown token: %d", status)
	}
}

// Story: mcp-schnittstelle: Rollenwechsel wirkt sofort
// Story: mcp-schnittstelle: Gesperrter Benutzer
func TestMCPFollowsTheUsersCurrentRoleAndState(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	_, tokens := e.connect(t, fx, "office")
	access := tokens["access_token"].(string)

	_, body, _ := e.mcpRaw(access, toolsList)
	if got := toolNamesIn(body); len(got) < 5 || !strings.Contains(body, "list_clients") {
		t.Fatalf("office tools: %v", got)
	}

	// The roles are read on every request, not from the token.
	setRole := func(key string) {
		e.exec(t, `UPDATE user_roles SET role_key=$3 WHERE user_id=(SELECT id FROM users WHERE tenant_id=$1 AND email=$2)`,
			fx.ID, "office@"+fx.Slug+".test", key)
	}
	setRole("betreuungskraft")
	status, body, _ := e.mcpRaw(access, toolsList)
	if got := strings.Join(toolNamesIn(body), ","); status != 200 || !strings.Contains(got, "whoami") || strings.Contains(got, "list_clients") {
		t.Errorf("after the role change: %d %q", status, got)
	}
	setRole("buero")

	e.exec(t, `UPDATE users SET active=false WHERE tenant_id=$1 AND email=$2`, fx.ID, "office@"+fx.Slug+".test")
	if status, _, _ := e.mcpRaw(access, toolsList); status != 401 {
		t.Errorf("blocked user: %d", status)
	}
	e.exec(t, `UPDATE users SET active=true WHERE tenant_id=$1 AND email=$2`, fx.ID, "office@"+fx.Slug+".test")

	_, ftokens := e.connect(t, fx, "field")
	e.exec(t, `UPDATE employees SET start_date = current_date - 30, exit_date = current_date - 1 WHERE id=(SELECT employee_id FROM users WHERE tenant_id=$1 AND role='field')`, fx.ID)
	if status, _, _ := e.mcpRaw(ftokens["access_token"].(string), toolsList); status != 401 {
		t.Errorf("departed employee: %d", status)
	}
}

// Story: mcp-schnittstelle: Rolle nicht zugelassen
func TestMCPAppliesTheRolePolicyToExistingGrants(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	_, tokens := e.connect(t, fx, "field")
	access := tokens["access_token"].(string)
	if status, _, _ := e.mcpRaw(access, toolsList); status != 200 {
		t.Fatalf("default policy: %d", status)
	}
	strict := oauthEnv(t, func(c *config.Config) { c.OAuthAllowedRoles = []string{"buero", "pdl"} })
	if status, _, _ := strict.mcpRaw(access, toolsList); status != 401 {
		t.Fatalf("restricted policy: %d", status)
	}
}

// Story: mcp-schnittstelle: Limit für OAuth-Freigaben
func TestMCPRateLimitsPerGrant(t *testing.T) {
	e := oauthEnv(t, func(c *config.Config) { c.APIKeyRateLimitPerMinute = 2 })
	fx := e.newTenant(t)
	_, a := e.connect(t, fx, "office")
	_, b := e.connect(t, fx, "pdl")
	for i := 0; i < 2; i++ {
		if status, _, _ := e.mcpRaw(a["access_token"].(string), toolsList); status != 200 {
			t.Fatalf("call %d: %d", i, status)
		}
	}
	rec := e.send("POST", "/mcp", strings.NewReader(toolsList), withHeader("Authorization", "Bearer "+a["access_token"].(string)))
	if rec.Code != 429 || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("third call: %d, Retry-After %q", rec.Code, rec.Header().Get("Retry-After"))
	}
	if status, _, _ := e.mcpRaw(b["access_token"].(string), toolsList); status != 200 {
		t.Fatalf("another grant must keep its budget: %d", status)
	}
}

func TestMCPAuditsToolCallsWithTheGrant(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	_, tokens := e.connect(t, fx, "office")
	e.mcpRaw(tokens["access_token"].(string), `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"whoami","arguments":{}}}`)
	got := e.scalar(t, `SELECT coalesce(oauth_grant_id::text,'') || '|' || coalesce(api_key_id::text,'') || '|' || coalesce(role,'')
		FROM audit_log WHERE tenant_id=$1 AND action='assistant.tool' ORDER BY created_at DESC LIMIT 1`, fx.ID)
	grantID := e.scalar(t, `SELECT id::text FROM oauth_grants WHERE tenant_id=$1`, fx.ID)
	if got != grantID+"||buero" {
		t.Fatalf("tool call audited as %q, want grant %s and role buero", got, grantID)
	}
}
