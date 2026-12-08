package api

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"matthias/api/internal/config"
)

// llmCall drives the real router with the assistant in LLM mode.
type llmCall func(t *testing.T, method, path, token string, body any) (int, map[string]any)

func (e *itEnv) withLLM(fake *fakeLLM) llmCall {
	handler := New(config.Config{
		JWTSecret: testSecret, TokenTTLHours: 1,
		AssistantLLMBaseURL: fake.URL, AssistantLLMModel: "test-model",
	}, e.app).Handler()
	return func(t *testing.T, method, path, token string, body any) (int, map[string]any) {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		var out map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}
}

const newClientArgs = `{"firstName":"Anna","lastName":"Bestaetigt","careLevel":2,"city":"Köln"}`

// proposeViaChat has the model ask for create_client and returns the pending action id.
func proposeViaChat(t *testing.T, e *itEnv, token, args string) (llmCall, map[string]any, *fakeLLM) {
	t.Helper()
	fake := newFakeLLM(t, toolCallReply([2]string{"create_client", args}), textReply("Bitte bestätigen."))
	call := e.withLLM(fake)
	code, out := call(t, "POST", "/api/v1/assistant/chat", token, map[string]string{"message": "Lege Anna an"})
	if code != 200 {
		t.Fatalf("chat: %d %v", code, out)
	}
	pending, _ := out["pendingActions"].([]any)
	if len(pending) != 1 {
		t.Fatalf("pendingActions: %v", out["pendingActions"])
	}
	return call, pending[0].(map[string]any), fake
}

func TestAssistantWriteToolsNeedConfirmation(t *testing.T) {
	e := newEnv(t)
	fx, other := e.newTenant(t), e.newTenant(t)
	count := func(sql string, args ...any) int {
		n, err := strconv.Atoi(e.scalar(t, sql, args...))
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	clients := func() int {
		return count(`SELECT count(*)::text FROM clients WHERE tenant_id=$1 AND last_name='Bestaetigt'`, fx.ID)
	}
	audits := func(action string) int {
		return count(`SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action=$2`, fx.ID, action)
	}

	// Story: assistent: Schreibendes Tool wird nur vorgemerkt
	t.Run("the model's write call is not executed", func(t *testing.T) {
		_, action, fake := proposeViaChat(t, e, fx.Tokens["office"], newClientArgs)
		if action["tool"] != "create_client" || action["id"] == "" || action["expiresAt"] == nil ||
			action["arguments"].(map[string]any)["firstName"] != "Anna" {
			t.Fatalf("action card: %v", action)
		}
		if clients() != 0 || audits("assistant.tool") != 0 {
			t.Fatalf("write ran without confirmation: clients %d, audits %d", clients(), audits("assistant.tool"))
		}
		last := fake.requests[1]["messages"].([]any)
		if !strings.Contains(last[len(last)-1].(map[string]any)["content"].(string), "awaiting_user_confirmation") {
			t.Fatalf("model not told the action is pending: %v", last[len(last)-1])
		}
	})

	// Story: assistent: Bestätigung führt die Aktion einmal aus
	t.Run("confirming runs the action exactly once", func(t *testing.T) {
		call, action, _ := proposeViaChat(t, e, fx.Tokens["office"], newClientArgs)
		code, out := call(t, "POST", "/api/v1/assistant/confirm", fx.Tokens["office"], map[string]string{"id": action["id"].(string)})
		if code != 200 || !strings.Contains(out["reply"].(string), "angelegt") || out["toolCall"].(map[string]any)["error"] != nil {
			t.Fatalf("confirm: %d %v", code, out)
		}
		if clients() != 1 || audits("assistant.tool") != 1 || audits("assistant.confirm") != 1 {
			t.Fatalf("clients %d, tool audits %d, confirm audits %d", clients(), audits("assistant.tool"), audits("assistant.confirm"))
		}
		if code, _ := call(t, "POST", "/api/v1/assistant/confirm", fx.Tokens["office"], map[string]string{"id": action["id"].(string)}); code != 404 {
			t.Fatalf("replay: %d, want 404", code)
		}
		if clients() != 1 {
			t.Fatal("replay created a second client")
		}
	})

	// Story: assistent: Fremde oder abgelaufene Bestätigung
	t.Run("another user or tenant cannot confirm, and the owner still can", func(t *testing.T) {
		call, action, _ := proposeViaChat(t, e, fx.Tokens["office"], strings.Replace(newClientArgs, "Anna", "Berta", 1))
		body := map[string]string{"id": action["id"].(string)}
		for name, token := range map[string]string{"same tenant, other user": fx.Tokens["pdl"], "other tenant": other.Tokens["office"]} {
			if code, _ := call(t, "POST", "/api/v1/assistant/confirm", token, body); code != 404 {
				t.Fatalf("%s: %d, want 404", name, code)
			}
		}
		before := clients()
		if code, _ := call(t, "POST", "/api/v1/assistant/confirm", fx.Tokens["office"], body); code != 200 {
			t.Fatalf("owner confirm: %d", code)
		}
		if clients() == before {
			t.Fatal("owner confirm did not create the client")
		}
	})

	// Story: assistent: Fremde oder abgelaufene Bestätigung
	t.Run("an expired action is rejected", func(t *testing.T) {
		call, action, _ := proposeViaChat(t, e, fx.Tokens["office"], strings.Replace(newClientArgs, "Anna", "Clara", 1))
		e.exec(t, `UPDATE assistant_pending_actions SET expires_at = now() - interval '1 minute' WHERE id=$1`, action["id"])
		before := clients()
		if code, _ := call(t, "POST", "/api/v1/assistant/confirm", fx.Tokens["office"], map[string]string{"id": action["id"].(string)}); code != 404 {
			t.Fatalf("expired: %d, want 404", code)
		}
		if clients() != before {
			t.Fatal("expired action ran")
		}
	})

	t.Run("malformed and unknown ids are rejected", func(t *testing.T) {
		call := e.withLLM(newFakeLLM(t, textReply("x")))
		if code, _ := call(t, "POST", "/api/v1/assistant/confirm", fx.Tokens["office"], map[string]string{"id": "nope"}); code != 400 {
			t.Fatalf("malformed: %d, want 400", code)
		}
		if code, _ := call(t, "POST", "/api/v1/assistant/confirm", fx.Tokens["office"], map[string]string{"id": "00000000-0000-0000-0000-000000000000"}); code != 404 {
			t.Fatalf("unknown: %d, want 404", code)
		}
	})

	t.Run("a failing action is consumed, reported and audited", func(t *testing.T) {
		fake := newFakeLLM(t,
			toolCallReply([2]string{"plan_visit", `{"clientName":"Kunde","employeeName":"Muster","weekday":1,"startTime":"9 Uhr","endTime":"10 Uhr"}`}),
			textReply("Bitte bestätigen."))
		call := e.withLLM(fake)
		_, out := call(t, "POST", "/api/v1/assistant/chat", fx.Tokens["office"], map[string]string{"message": "Plane etwas"})
		id := out["pendingActions"].([]any)[0].(map[string]any)["id"].(string)
		beforeErr := audits("assistant.tool.error")
		code, res := call(t, "POST", "/api/v1/assistant/confirm", fx.Tokens["office"], map[string]string{"id": id})
		if code != 200 || res["toolCall"].(map[string]any)["error"] == nil {
			t.Fatalf("confirm: %d %v", code, res)
		}
		if audits("assistant.tool.error") != beforeErr+1 {
			t.Fatal("failure was not audited")
		}
		if code, _ := call(t, "POST", "/api/v1/assistant/confirm", fx.Tokens["office"], map[string]string{"id": id}); code != 404 {
			t.Fatalf("retry of a failed action: %d, want 404", code)
		}
	})
}
