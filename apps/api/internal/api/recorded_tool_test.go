package api

import (
	"net/http"
	"slices"
	"testing"
)

// probeTools runs tools through runFoundTool, the part of runTool after the
// lookup, so the test can use tools that the catalog does not have.
func (e *itEnv) probeTools(t *testing.T, tools map[string]Tool) http.Handler {
	t.Helper()
	return e.probeServer(t, func(s *Server, m moduleRouter) {
		for name, tool := range tools {
			m.dispatch(http.MethodPost, "/tool/"+name, func(w http.ResponseWriter, r *http.Request) {
				_, _ = s.runFoundTool(r, tool, map[string]any{"id": probeID})
				w.WriteHeader(http.StatusNoContent)
			})
		}
	})
}

func TestWritingToolWithoutOwnActionLeavesTheDefault(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	h := e.probeTools(t, map[string]Tool{
		"quiet": {Name: "quiet", Write: true, Run: func(*ToolContext, map[string]any) (any, error) { return "ok", nil }},
		"named": {Name: "named", Write: true, Run: func(tc *ToolContext, _ map[string]any) (any, error) {
			tc.env().audit("issue", "invoice", probeID, nil, nil)
			return "ok", nil
		}},
		"reader": {Name: "reader", Run: func(*ToolContext, map[string]any) (any, error) { return "ok", nil }},
	})
	for _, name := range []string{"quiet", "named", "reader"} {
		if got := probeCall(h, "POST", "/api/v1/tool/"+name, fx.Tokens["office"]); got != 204 {
			t.Fatalf("%s: status %d", name, got)
		}
	}
	want := []string{
		"assistant.tool|tool|", "tool.quiet|tool|" + probeID, // quiet: call plus default
		"issue|invoice|" + probeID, "assistant.tool|tool|", // named: its own action plus the call
		"assistant.tool|tool|", // reader: the call only
	}
	if got := e.actions(t, fx.ID); !slices.Equal(got, want) {
		t.Fatalf("actions\n got %v\nwant %v", got, want)
	}
}

func TestFailedToolKeepsNoActionOfItsRolledBackWork(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	h := e.probeTools(t, map[string]Tool{
		"failing": {Name: "failing", Write: true, Run: func(tc *ToolContext, _ map[string]any) (any, error) {
			tc.env().audit("issue", "invoice", probeID, nil, nil)
			return nil, &actionError{Status: 409, Message: "conflict"}
		}},
	})
	probeCall(h, "POST", "/api/v1/tool/failing", fx.Tokens["office"])
	want := []string{"assistant.tool.error|tool|"}
	if got := e.actions(t, fx.ID); !slices.Equal(got, want) {
		t.Fatalf("actions %v, want %v: the issued invoice never happened", got, want)
	}
}
