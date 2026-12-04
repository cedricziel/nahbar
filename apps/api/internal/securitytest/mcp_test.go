//go:build security

package securitytest

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestAPIKeysAndMCPStayInTheirTenant(t *testing.T) {
	a, b := tenants(t)
	office := a.office()
	keyA := createKey(t, office, nil)
	before := snapshot(t, b)

	if res := send(t, office.base, "", "POST", "/mcp", rpc("tools/list", nil)); res.status != http.StatusUnauthorized {
		t.Errorf("/mcp without token: status %d, want 401", res.status)
	}
	if res := send(t, office.base, keyA.key, "GET", "/api/v1/me", nil); res.status != http.StatusUnauthorized {
		t.Errorf("API key on the REST API: status %d, want 401", res.status)
	}

	who := mcpCall(t, office.base, keyA.key, "whoami", nil)
	if who.isError || !strings.Contains(who.text, office.tenantName) || strings.Contains(who.text, b.office().tenantName) {
		t.Errorf("whoami with tenant A's key: %s", who.text)
	}
	for _, tool := range []string{"list_clients", "budget_warnings", "list_today_visits", "list_pending_absences", "list_open_invoices", "list_trips", "dashboard_summary"} {
		out := mcpCall(t, office.base, keyA.key, tool, nil)
		if out.isError {
			t.Errorf("MCP %s with tenant A's key failed: %s", tool, out.text)
			continue
		}
		if found := leaks([]byte(out.text), b); len(found) > 0 {
			t.Errorf("MCP %s with tenant A's key reveals tenant B data: %v", tool, found)
		}
	}
	for _, id := range b.ids["absence"] {
		if out := mcpCall(t, office.base, keyA.key, "approve_absence", map[string]any{"absenceId": id}); !out.isError {
			t.Errorf("MCP approve_absence for tenant B's absence %s succeeded: %s", id, out.text)
		}
		break
	}

	// Tenant B cannot list, revoke or use tenant A's key.
	for _, k := range b.office().get(t, "/api/v1/api-keys").items(t) {
		if k["id"] == keyA.id {
			t.Error("tenant B lists tenant A's API key")
		}
	}
	if res := b.office().do(t, "DELETE", "/api/v1/api-keys/"+keyA.id, nil); res.status != http.StatusNotFound {
		t.Errorf("tenant B revoking tenant A's key: status %d, want 404", res.status)
	}
	if out := mcpCall(t, office.base, keyA.key, "whoami", nil); out.isError {
		t.Error("tenant A's key stopped working after tenant B's revoke attempt")
	}

	// Role scope: tools of other roles are neither listed nor callable.
	for role, forbidden := range map[string]string{"field": "list_clients", "client": "list_today_visits", "teamlead": "list_open_invoices"} {
		s := a.users[role]
		if s == nil {
			continue
		}
		listed := send(t, s.base, s.token, "POST", "/mcp", rpc("tools/list", nil))
		if bytes.Contains(listed.body, []byte(`"`+forbidden+`"`)) {
			t.Errorf("tools/list for %s offers %s", role, forbidden)
		}
		if out := mcpCall(t, s.base, s.token, forbidden, nil); !out.isError {
			t.Errorf("%s may call %s over MCP: %s", role, forbidden, out.text)
		}
	}

	// An address-bound key refuses other addresses; a revoked key is dead.
	bound := createKey(t, office, []string{"192.0.2.0/24"})
	if res := send(t, office.base, bound.key, "POST", "/mcp", rpc("tools/list", nil)); res.status != http.StatusForbidden {
		t.Errorf("address-bound key from another address: status %d, want 403", res.status)
	}
	if res := office.do(t, "DELETE", "/api/v1/api-keys/"+keyA.id, nil); res.status != http.StatusNoContent {
		t.Fatalf("revoke key: status %d", res.status)
	}
	if res := send(t, office.base, keyA.key, "POST", "/mcp", rpc("tools/list", nil)); res.status != http.StatusUnauthorized {
		t.Errorf("revoked key: status %d, want 401", res.status)
	}
	assertUnchanged(t, before, b)
}

type apiKey struct{ id, key string }

func createKey(t *testing.T, s *session, cidrs []string) apiKey {
	t.Helper()
	res := s.do(t, "POST", "/api/v1/api-keys", map[string]any{"name": "security-suite", "expiresInDays": 1, "allowedCidrs": cidrs})
	if res.status != http.StatusCreated {
		t.Fatalf("create API key: status %d: %s", res.status, res.body)
	}
	out := res.json(t)
	k := apiKey{id: out["id"].(string), key: out["key"].(string)}
	t.Cleanup(func() { s.do(t, "DELETE", "/api/v1/api-keys/"+k.id, nil) })
	return k
}

func rpc(method string, params any) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params}
}

type toolResult struct {
	text    string
	isError bool
}

func mcpCall(t *testing.T, base, token, tool string, args map[string]any) toolResult {
	t.Helper()
	res := send(t, base, token, "POST", "/mcp", rpc("tools/call", map[string]any{"name": tool, "arguments": args}))
	if res.status != http.StatusOK {
		t.Fatalf("MCP %s: status %d: %s", tool, res.status, res.body)
	}
	var out struct {
		Result struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		} `json:"result"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(res.body, &out); err != nil {
		t.Fatal(err)
	}
	if out.Error != nil {
		return toolResult{text: out.Error.Message, isError: true}
	}
	var text strings.Builder
	for _, c := range out.Result.Content {
		text.WriteString(c.Text)
	}
	return toolResult{text: text.String(), isError: out.Result.IsError}
}
