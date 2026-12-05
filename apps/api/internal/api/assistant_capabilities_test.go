package api

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"matthias/api/internal/auth"
	"matthias/api/internal/config"
)

func capabilities(t *testing.T, cfg config.Config, role string) map[string]any {
	t.Helper()
	req := httptest.NewRequest("GET", "/api/v1/assistant/capabilities", nil)
	req = req.WithContext(context.WithValue(req.Context(), claimsKey, callerAs(role, auth.Claims{})))
	rec := httptest.NewRecorder()
	New(cfg, nil).assistantCapabilities(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body
}

func TestAssistantCapabilitiesWithoutLLM(t *testing.T) {
	body := capabilities(t, config.Config{}, "field")
	if body["mode"] != "rules" {
		t.Fatalf("mode: %v", body["mode"])
	}
	tools, _ := body["tools"].([]any)
	if len(tools) != len(toolsFor(legacyCaller("field"))) {
		t.Fatalf("field tools: %v", tools)
	}
	first, _ := tools[0].(map[string]any)
	if first["name"] != "whoami" || first["description"] == "" {
		t.Fatalf("tool entry: %v", first)
	}
}

func TestAssistantCapabilitiesWithLLM(t *testing.T) {
	cfg := config.Config{AssistantLLMBaseURL: "http://llm.invalid/v1", AssistantLLMModel: "m"}
	if body := capabilities(t, cfg, "office"); body["mode"] != "llm" {
		t.Fatalf("mode: %v", body["mode"])
	}
}
