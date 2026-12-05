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

// The audit entry of a tool call keeps the result of a tool that changed data,
// as the record of what it did. A read-only tool changed nothing, and copying
// what it returned (a client list, a history) into audit_log would spread the
// data into a table that is kept for ten years and scrubbed by hand.
func TestReadOnlyToolResultsStayOutOfTheAuditLog(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	stored := func(tool string) (rows, withResult string) {
		t.Helper()
		rows = e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action='assistant.tool' AND before->>'tool'=$2`, fx.ID, tool)
		withResult = e.scalar(t, `SELECT count(after)::text FROM audit_log WHERE tenant_id=$1 AND action='assistant.tool' AND before->>'tool'=$2`, fx.ID, tool)
		return rows, withResult
	}

	for tool, args := range map[string]map[string]any{
		"whoami":         {},
		"list_changes":   {},
		"entity_history": {"entity": "client", "entityId": fx.ClientID},
		"entity_version": {"entity": "client", "entityId": fx.ClientID, "version": 1},
	} {
		if _, isErr := e.mcpTool(t, office, tool, args); isErr {
			t.Fatalf("%s failed", tool)
		}
		if rows, withResult := stored(tool); rows != "1" || withResult != "0" {
			t.Errorf("%s left %s audit rows, %s of them with its result, want 1 and 0", tool, rows, withResult)
		}
	}

	e.mcpJSON(t, office, "request_absence", map[string]any{"employeeId": fx.EmployeeID, "type": "other", "from": "2031-05-05", "to": "2031-05-05"})
	if rows, withResult := stored("request_absence"); rows != "1" || withResult != "1" {
		t.Errorf("request_absence left %s audit rows, %s with its result, want 1 and 1", rows, withResult)
	}
}
