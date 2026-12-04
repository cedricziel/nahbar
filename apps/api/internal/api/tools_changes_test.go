package api

import (
	"encoding/json"
	"slices"
	"testing"
)

// callTool runs an MCP tool and returns the decoded JSON text of its result.
func (e *itEnv) callTool(t *testing.T, token, name string, args map[string]any) (map[string]any, bool) {
	t.Helper()
	out := e.expect(t, 200, "POST", "/mcp", token, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": name, "arguments": args}})
	result := out["result"].(map[string]any)
	text := result["content"].([]any)[0].(map[string]any)["text"].(string)
	var decoded map[string]any
	_ = json.Unmarshal([]byte(text), &decoded)
	return decoded, result["isError"] == true
}

func TestChangeToolsMirrorTheEndpoints(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID, office, map[string]any{"notes": "neu"})

	feed, isErr := e.callTool(t, office, "list_changes", map[string]any{"entity": "client", "limit": 5})
	if isErr || len(feed["items"].([]any)) < 2 {
		t.Fatalf("list_changes: error %v, %v", isErr, feed)
	}
	if first := feed["items"].([]any)[0].(map[string]any); first["action"] != "update" || first["channel"] != "app" {
		t.Fatalf("newest entry: %v", first)
	}

	history, isErr := e.callTool(t, office, "entity_history", map[string]any{"entity": "client", "entityId": fx.ClientID})
	if isErr || len(history["versions"].([]any)) != 2 {
		t.Fatalf("entity_history: error %v, %v", isErr, history)
	}
	version, isErr := e.callTool(t, office, "entity_version", map[string]any{"entity": "client", "entityId": fx.ClientID, "version": 2})
	if isErr || version["state"].(map[string]any)["notes"] != "neu" {
		t.Fatalf("entity_version: error %v, %v", isErr, version)
	}
	cmp, isErr := e.callTool(t, office, "entity_version", map[string]any{"entity": "client", "entityId": fx.ClientID, "version": 1, "compare": 2})
	if isErr || len(cmp["differences"].([]any)) != 1 {
		t.Fatalf("entity_version with compare: error %v, %v", isErr, cmp)
	}
}

func TestChangeToolsRejectBadInputAndOtherTenants(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	office := a.Tokens["office"]
	for name, args := range map[string]map[string]any{
		"list_changes":   {"op": "rename"},
		"entity_history": {"entity": "client", "entityId": b.ClientID},
		"entity_version": {"entity": "client", "entityId": b.ClientID, "version": 1},
	} {
		if _, isErr := e.callTool(t, office, name, args); !isErr {
			t.Errorf("%s with %v did not fail", name, args)
		}
	}
	if _, isErr := e.callTool(t, office, "entity_version", map[string]any{"entity": "client", "entityId": a.ClientID}); !isErr {
		t.Error("entity_version without a version did not fail")
	}
}

func TestChangeToolsAreOfficeAndPDLOnly(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	names := func(role string) []string {
		out := e.expect(t, 200, "POST", "/mcp", fx.Tokens[role], map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"})
		var got []string
		for _, tool := range out["result"].(map[string]any)["tools"].([]any) {
			got = append(got, tool.(map[string]any)["name"].(string))
		}
		return got
	}
	for _, role := range []string{"office", "pdl"} {
		for _, tool := range []string{"list_changes", "entity_history", "entity_version"} {
			if !slices.Contains(names(role), tool) {
				t.Errorf("%s does not get %s", role, tool)
			}
		}
	}
	for _, role := range []string{"teamlead", "field", "client"} {
		if got := names(role); slices.Contains(got, "list_changes") || slices.Contains(got, "entity_history") || slices.Contains(got, "entity_version") {
			t.Errorf("%s is offered change history tools: %v", role, got)
		}
		if _, isErr := e.callTool(t, fx.Tokens[role], "list_changes", nil); !isErr {
			t.Errorf("%s ran list_changes", role)
		}
	}
}
