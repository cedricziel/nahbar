package api

import (
	"slices"
	"strings"
	"testing"

	"matthias/api/internal/config"
)

func rpc(method string) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "id": 1, "method": method}
}

func (e *itEnv) newKey(t *testing.T, token string, extra map[string]any) (id, key string) {
	t.Helper()
	out := e.expect(t, 201, "POST", "/api/v1/api-keys", token, merge(map[string]any{"name": "assistent"}, extra))
	return out["id"].(string), out["key"].(string)
}

func listedToolNames(t *testing.T, out map[string]any) []string {
	t.Helper()
	var names []string
	for _, tool := range out["result"].(map[string]any)["tools"].([]any) {
		names = append(names, tool.(map[string]any)["name"].(string))
	}
	slices.Sort(names)
	return names
}

// Story: mcp-schnittstelle: Initialisierung
func TestMCPInitializeNamesProtocolServerAndToolCapability(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	result := e.expect(t, 200, "POST", "/mcp", fx.Tokens["office"], rpc("initialize"))["result"].(map[string]any)
	if result["protocolVersion"] == "" || result["protocolVersion"] == nil {
		t.Errorf("no protocol version: %v", result)
	}
	if info := result["serverInfo"].(map[string]any); info["name"] != "nahbar-mcp" || info["version"] == "" {
		t.Errorf("serverInfo = %v", info)
	}
	if _, ok := result["capabilities"].(map[string]any)["tools"]; !ok {
		t.Errorf("capabilities = %v, want tools", result["capabilities"])
	}
}

// Story: mcp-schnittstelle: Unbekannte Methode
func TestMCPUnknownMethodIsAJSONRPCError(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	out := e.expect(t, 200, "POST", "/mcp", fx.Tokens["office"], rpc("resources/list"))
	if rpcErr, _ := out["error"].(map[string]any); rpcErr["code"] != float64(-32601) {
		t.Fatalf("error = %v, want code -32601", out["error"])
	}
}

// Story: mcp-schnittstelle: Gültiger API-Schlüssel
func TestAPIKeyRunsToolsInTheTenantAndRoleOfItsOwner(t *testing.T) {
	e := newEnv(t)
	fx, other := e.newTenant(t), e.newTenant(t)
	_, key := e.newKey(t, fx.Tokens["office"], nil)

	viaKey := e.mcpJSON(t, key, "whoami", nil)
	viaLogin := e.mcpJSON(t, fx.Tokens["office"], "whoami", nil)
	if viaKey["userId"] != viaLogin["userId"] || viaKey["tenant"] != viaLogin["tenant"] || viaKey["roles"] != viaLogin["roles"] {
		t.Fatalf("key acts as %v, its owner is %v", viaKey, viaLogin)
	}
	if viaKey["tenant"] == e.mcpJSON(t, other.Tokens["office"], "whoami", nil)["tenant"] {
		t.Fatal("the key resolved to another tenant")
	}
	keyTools := listedToolNames(t, e.expect(t, 200, "POST", "/mcp", key, rpc("tools/list")))
	loginTools := listedToolNames(t, e.expect(t, 200, "POST", "/mcp", fx.Tokens["office"], rpc("tools/list")))
	if !slices.Equal(keyTools, loginTools) {
		t.Fatalf("key sees %v, owner sees %v", keyTools, loginTools)
	}
}

// Story: mcp-schnittstelle: Abgelaufener Schlüssel
func TestExpiredAPIKeyIsRejected(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	id, key := e.newKey(t, fx.Tokens["office"], map[string]any{"expiresInDays": 7})
	if got, _ := e.call(t, "POST", "/mcp", key, rpc("ping")); got != 200 {
		t.Fatalf("before the expiry: %d", got)
	}
	e.exec(t, `UPDATE api_keys SET expires_at = now() - interval '1 second' WHERE id=$1`, id)
	if got, _ := e.call(t, "POST", "/mcp", key, rpc("ping")); got != 401 {
		t.Fatalf("expired key: %d, want 401", got)
	}
}

// Story: mcp-schnittstelle: Ungültiger Schlüssel
func TestUnknownKeyGetsTheSame401AsAnyOtherFailure(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	id, revoked := e.newKey(t, fx.Tokens["office"], nil)
	e.expect(t, 204, "DELETE", "/api/v1/api-keys/"+id, fx.Tokens["office"], nil)
	_, live := e.newKey(t, fx.Tokens["office"], nil)
	unknown := live[:len(live)-4] + "0000"

	answer := func(token string) (int, string, string) {
		return e.mcpRaw(token, `{"jsonrpc":"2.0","id":1,"method":"ping"}`)
	}
	status, body, challenge := answer(unknown)
	if status != 401 {
		t.Fatalf("unknown key: %d", status)
	}
	for name, token := range map[string]string{"revoked key": revoked, "no such token": "nk_gibtsnicht"} {
		s, b, c := answer(token)
		if s != 401 || b != body || c != challenge {
			t.Errorf("%s: %d %q %q differs from the unknown key's %q %q", name, s, b, c, body, challenge)
		}
	}
	for _, leak := range []string{unknown, fx.Slug, "exist", "unknown", "revoked"} {
		if strings.Contains(strings.ToLower(body+challenge), strings.ToLower(leak)) {
			t.Errorf("the answer contains %q: %s %s", leak, body, challenge)
		}
	}
}

// Story: mcp-schnittstelle: Schlüssel erzeugen
func TestAPIKeyIsShownOnceAndStoredAsHash(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	id, key := e.newKey(t, fx.Tokens["office"], map[string]any{"expiresInDays": 30})
	if !strings.HasPrefix(key, "nk_") {
		t.Fatalf("key %q", key)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM api_keys WHERE id=$1 AND key_hash=$2 AND expires_at IS NOT NULL`, id, hashAPIKey(key)); got != "1" {
		t.Fatalf("the hash of the key is not stored: %s", got)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM api_keys WHERE tenant_id=$1 AND key_hash=$2`, fx.ID, key); got != "0" {
		t.Fatal("the plaintext key was stored")
	}
	listed := e.expect(t, 200, "GET", "/api/v1/api-keys", fx.Tokens["office"], nil)["items"].([]any)
	if len(listed) != 1 || strings.Contains(listed[0].(map[string]any)["name"].(string), "nk_") {
		t.Fatalf("list %v", listed)
	}
	for field, value := range listed[0].(map[string]any) {
		if s, ok := value.(string); ok && strings.Contains(s, key) {
			t.Errorf("the list repeats the key in %s", field)
		}
	}
}

// Story: mcp-schnittstelle: Schlüssel widerrufen
func TestRevokedAPIKeyIsRejected(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	id, key := e.newKey(t, fx.Tokens["pdl"], nil)
	if got, _ := e.call(t, "POST", "/mcp", key, rpc("ping")); got != 200 {
		t.Fatalf("before the revocation: %d", got)
	}
	e.expect(t, 204, "DELETE", "/api/v1/api-keys/"+id, fx.Tokens["office"], nil)
	if got, _ := e.call(t, "POST", "/mcp", key, rpc("ping")); got != 401 {
		t.Fatalf("revoked key: %d, want 401", got)
	}
}

// Story: mcp-schnittstelle: Schlüsselliste für andere Rollen
func TestAPIKeysAreOnlyForOfficeAndPDL(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	id, _ := e.newKey(t, fx.Tokens["office"], nil)
	for _, role := range []string{"teamlead", "field", "client"} {
		token := fx.Tokens[role]
		e.expect(t, 403, "GET", "/api/v1/api-keys", token, nil)
		e.expect(t, 403, "POST", "/api/v1/api-keys", token, map[string]any{"name": "x"})
		e.expect(t, 403, "DELETE", "/api/v1/api-keys/"+id, token, nil)
	}
	e.expect(t, 200, "GET", "/api/v1/api-keys", fx.Tokens["pdl"], nil)
	if got := e.scalar(t, `SELECT count(*)::text FROM api_keys WHERE tenant_id=$1`, fx.ID); got != "1" {
		t.Fatalf("%s keys after the refused calls, want 1", got)
	}
}

// Story: mcp-schnittstelle: Limit überschritten
func TestAPIKeyRateLimitIsPerKey(t *testing.T) {
	e := newEnvWith(t, func(c *config.Config) { c.APIKeyRateLimitPerMinute = 3 })
	fx := e.newTenant(t)
	_, busy := e.newKey(t, fx.Tokens["office"], nil)
	_, quiet := e.newKey(t, fx.Tokens["office"], nil)
	ping := func(key string) int {
		status, _, _ := e.mcpRaw(key, `{"jsonrpc":"2.0","id":1,"method":"ping"}`)
		return status
	}
	for i := 0; i < 3; i++ {
		if got := ping(busy); got != 200 {
			t.Fatalf("request %d: %d", i+1, got)
		}
	}
	rec := e.send("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`), withHeader("Authorization", "Bearer "+busy))
	if rec.Code != 429 || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("over the budget: %d, Retry-After %q", rec.Code, rec.Header().Get("Retry-After"))
	}
	if got := ping(quiet); got != 200 {
		t.Fatalf("another key lost its budget: %d", got)
	}
}

// Story: mcp-schnittstelle: Nicht erlaubte Adresse
func TestAPIKeyBoundToAddressesRefusesOthers(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	_, key := e.newKey(t, fx.Tokens["office"], map[string]any{"allowedCidrs": []string{"203.0.113.0/24"}})
	from := func(remote string, opts ...reqOpt) int {
		opts = append(opts, withRemote(remote), withHeader("Authorization", "Bearer "+key))
		return e.send("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`), opts...).Code
	}
	if got := from("203.0.113.9:5000"); got != 200 {
		t.Fatalf("allowed address: %d", got)
	}
	if got := from("198.51.100.1:5000"); got != 403 {
		t.Fatalf("other address: %d, want 403", got)
	}
	spoof := []reqOpt{withHeader("X-Forwarded-For", "203.0.113.9"), withHeader("X-Real-IP", "203.0.113.9"), withHeader("True-Client-IP", "203.0.113.9")}
	if got := from("198.51.100.1:5000", spoof...); got != 403 {
		t.Fatalf("forwarding headers with an allowed address: %d, want 403", got)
	}
}

// Story: mcp-schnittstelle: Aufruf protokollieren
func TestMCPCallsAreAuditedWithKeyOrGrantUserAndRole(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	keyID, key := e.newKey(t, fx.Tokens["office"], nil)
	_, tokens := e.connect(t, fx, "office")
	grantID := e.scalar(t, `SELECT id::text FROM oauth_grants WHERE tenant_id=$1`, fx.ID)
	user := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office'`, fx.ID)
	newest := func(action string) string {
		return e.scalar(t, `SELECT coalesce(api_key_id::text,'') || '|' || coalesce(oauth_grant_id::text,'') || '|' || coalesce(user_id::text,'') || '|' || coalesce(role,'') || '|' || coalesce(before->>'tool','')
			FROM audit_log WHERE tenant_id=$1 AND action=$2 ORDER BY created_at DESC, seq DESC LIMIT 1`, fx.ID, action)
	}

	e.mcpJSON(t, key, "list_clients", nil)
	if got, want := newest("assistant.tool"), keyID+"||"+user+"|buero|list_clients"; got != want {
		t.Errorf("API key call audited as %q, want %q", got, want)
	}
	e.mcpJSON(t, tokens["access_token"].(string), "list_clients", nil)
	if got, want := newest("assistant.tool"), "|"+grantID+"|"+user+"|buero|list_clients"; got != want {
		t.Errorf("OAuth call audited as %q, want %q", got, want)
	}
	if _, isErr := e.mcpTool(t, key, "approve_absence", map[string]any{}); !isErr {
		t.Fatal("approve_absence without a target succeeded")
	}
	if got, want := newest("assistant.tool.error"), keyID+"||"+user+"|buero|approve_absence"; got != want {
		t.Errorf("a failed call audited as %q, want %q", got, want)
	}
}

// Story: mcp-schnittstelle: Feldkraft listet Tools
// Story: mcp-schnittstelle: Kunde listet Tools
// Story: mcp-schnittstelle: Büro listet Tools
func TestToolListFollowsTheRoleOfTheCaller(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	list := func(role string) []string {
		return listedToolNames(t, e.expect(t, 200, "POST", "/mcp", fx.Tokens[role], rpc("tools/list")))
	}
	if got := list("field"); !slices.Equal(got, fieldToolNames) {
		t.Errorf("field sees %v, want %v", got, fieldToolNames)
	}
	if got, want := list("client"), []string{"list_my_invoices", "list_my_visits", "whoami"}; !slices.Equal(got, want) {
		t.Errorf("client sees %v, want %v", got, want)
	}
	var want []string
	for _, tool := range allTools() {
		if tool.Allowed(grantsOf(legacyCaller("office"))) {
			want = append(want, tool.Name)
		}
	}
	slices.Sort(want)
	if got := list("office"); !slices.Equal(got, want) || !slices.Contains(got, "approve_absence") || slices.Contains(got, "list_my_invoices") {
		t.Errorf("office sees %v, want %v", got, want)
	}
}

// Story: mcp-schnittstelle: Verbotener Aufruf
func TestCallingAToolTheRoleMayNotUseIsAToolError(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	if !slices.Contains(listedToolNames(t, e.expect(t, 200, "POST", "/mcp", fx.Tokens["office"], rpc("tools/list"))), "budget_warnings") {
		t.Fatal("budget_warnings must exist for office")
	}
	result := e.mcpCall(t, fx.Tokens["field"], "budget_warnings", nil)
	text := result["content"].([]any)[0].(map[string]any)["text"].(string)
	if result["isError"] != true || !strings.Contains(text, "budget_warnings") || !strings.Contains(text, "not available") {
		t.Fatalf("result %v", result)
	}
}

// Story: mcp-schnittstelle: Urlaub über MCP genehmigen
func TestApproveAbsenceToolApprovesUpdatesTheBalanceAndIsAudited(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	e.exec(t, `UPDATE employees SET vacation_days=30, vacation_carryover=0 WHERE id=$1`, fx.EmployeeID)
	balance := func() map[string]any {
		return e.mcpJSON(t, fx.Tokens["office"], "absence_balance", map[string]any{"employeeId": fx.EmployeeID, "year": 2030})
	}
	if before := balance(); before["pending"] != 1.0 || before["approved"] != 0.0 {
		t.Fatalf("balance before: %v", before)
	}

	e.mcpJSON(t, fx.Tokens["office"], "approve_absence", map[string]any{"absenceId": fx.absenceA})

	if got := e.scalar(t, `SELECT status FROM absences WHERE id=$1`, fx.absenceA); got != "approved" {
		t.Fatalf("absence is %s", got)
	}
	if after := balance(); after["pending"] != 0.0 || after["approved"] != 1.0 || after["remaining"] != 29.0 {
		t.Fatalf("balance after: %v", after)
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action='assistant.tool' AND before->>'tool'='approve_absence'`, fx.ID); got != "1" {
		t.Fatalf("the tool call is audited %s times", got)
	}
}
