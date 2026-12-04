package api

import "testing"

func TestMCPAuditRecordsAPIKey(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	created := e.expect(t, 201, "POST", "/api/v1/api-keys", office, map[string]any{"name": "mcp"})
	keyID, key := created["id"].(string), created["key"].(string)

	call := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": "whoami", "arguments": map[string]any{}}}
	row := func(t *testing.T) string {
		t.Helper()
		return e.scalar(t, `SELECT coalesce(api_key_id::text, '') || '|' || coalesce(role, '')
			FROM audit_log WHERE tenant_id=$1 AND action='assistant.tool' ORDER BY created_at DESC LIMIT 1`, fx.ID)
	}

	e.expect(t, 200, "POST", "/mcp", key, call)
	if got := row(t); got != keyID+"|office" {
		t.Fatalf("API key call audited as %q, want %q", got, keyID+"|office")
	}

	e.expect(t, 200, "POST", "/mcp", office, call)
	if got := row(t); got != "|office" {
		t.Fatalf("JWT call audited as %q, want no key and role office", got)
	}

	e.exec(t, `DELETE FROM api_keys WHERE id=$1`, keyID)
	e.expect(t, 200, "POST", "/mcp", office, call)
	if got := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE api_key_id=$1`, keyID); got != "1" {
		t.Fatalf("revoking the key removed its audit rows: %s", got)
	}
}
