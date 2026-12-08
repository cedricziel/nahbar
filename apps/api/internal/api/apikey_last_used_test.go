package api

import "testing"

// Story: mcp-schnittstelle: Letzte Nutzung
func TestAPIKeyLastUsedAt(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	created := e.expect(t, 201, "POST", "/api/v1/api-keys", office, map[string]any{"name": "mcp"})
	id, key := created["id"].(string), created["key"].(string)
	lastUsed := func() string {
		return e.scalar(t, `SELECT coalesce(last_used_at::text, '') FROM api_keys WHERE id=$1`, id)
	}
	if got := lastUsed(); got != "" {
		t.Fatalf("new key already used at %s", got)
	}

	ping := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}
	e.expect(t, 200, "POST", "/mcp", key, ping)
	first := lastUsed()
	if first == "" {
		t.Fatal("lastUsedAt not set after the key authenticated")
	}
	for _, item := range e.expect(t, 200, "GET", "/api/v1/api-keys", office, nil)["items"].([]any) {
		if item := item.(map[string]any); item["id"] == id && item["lastUsedAt"] == nil {
			t.Fatalf("the key list shows no lastUsedAt: %v", item)
		}
	}

	e.expect(t, 200, "POST", "/mcp", key, ping)
	if got := lastUsed(); got != first {
		t.Fatalf("lastUsedAt rewritten within a minute: %s -> %s", first, got)
	}

	e.exec(t, `UPDATE api_keys SET last_used_at = now() - interval '2 minutes' WHERE id=$1`, id)
	stale := lastUsed()
	e.expect(t, 200, "POST", "/mcp", key, ping)
	if got := lastUsed(); got == stale {
		t.Fatal("lastUsedAt not refreshed after a minute")
	}
}
