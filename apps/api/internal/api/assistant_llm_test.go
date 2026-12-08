package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/config"
	"matthias/api/internal/llm"
)

type cannedReply struct {
	status int
	body   string
}

func textReply(text string) cannedReply {
	body, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": text}}}})
	return cannedReply{200, string(body)}
}

func toolCallReply(calls ...[2]string) cannedReply {
	var tc []any
	for i, c := range calls {
		tc = append(tc, map[string]any{"id": fmt.Sprintf("call_%d", i+1), "type": "function",
			"function": map[string]any{"name": c[0], "arguments": c[1]}})
	}
	body, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": nil, "tool_calls": tc}}}})
	return cannedReply{200, string(body)}
}

// fakeLLM serves the canned replies in order (the last one repeats) and records every request body.
type fakeLLM struct {
	*httptest.Server
	mu       sync.Mutex
	requests []map[string]any
}

func newFakeLLM(t *testing.T, replies ...cannedReply) *fakeLLM {
	t.Helper()
	f := &fakeLLM{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.mu.Lock()
		f.requests = append(f.requests, body)
		reply := replies[min(len(f.requests), len(replies))-1]
		f.mu.Unlock()
		w.WriteHeader(reply.status)
		_, _ = w.Write([]byte(reply.body))
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *fakeLLM) toolNames(request int) []string {
	var names []string
	tools, _ := f.requests[request]["tools"].([]any)
	for _, tool := range tools {
		names = append(names, tool.(map[string]any)["function"].(map[string]any)["name"].(string))
	}
	return names
}

func (f *fakeLLM) client() *llm.Client { return llm.New(f.URL, "", "test-model") }

func recordingExecutor(results map[string]any) (toolExecutor, *[]string) {
	var called []string
	return func(name string, _ map[string]any) (any, error) {
		called = append(called, name)
		if r, ok := results[name]; ok {
			if err, isErr := r.(error); isErr {
				return nil, err
			}
			return r, nil
		}
		return nil, fmt.Errorf("tool %q is not available", name)
	}, &called
}

func TestRunLLMChatStopsAtIterationCap(t *testing.T) {
	fake := newFakeLLM(t, toolCallReply([2]string{"whoami", "{}"}))
	exec, called := recordingExecutor(map[string]any{"whoami": map[string]any{"role": "office"}})
	res, err := runLLMChat(context.Background(), fake.client(), "office", toolsFor(legacyCaller("office")), assistantChatRequest{Message: "hi"}, exec, nil)
	if err != nil {
		t.Fatal(err)
	}
	reply, calls := res.Reply, res.Calls
	if len(fake.requests) != llmMaxSteps || len(*called) != llmMaxSteps || len(calls) != llmMaxSteps {
		t.Fatalf("requests %d, executions %d, recorded %d, want %d each", len(fake.requests), len(*called), len(calls), llmMaxSteps)
	}
	if !strings.Contains(reply, "Schritte") {
		t.Fatalf("reply: %q", reply)
	}
}

func TestRunLLMChatCapsToolCallsPerStep(t *testing.T) {
	var many [][2]string
	for i := 0; i < llmMaxCallsPerStep+3; i++ {
		many = append(many, [2]string{"whoami", "{}"})
	}
	fake := newFakeLLM(t, toolCallReply(many...), textReply("fertig"))
	exec, called := recordingExecutor(map[string]any{"whoami": map[string]any{}})
	if _, err := runLLMChat(context.Background(), fake.client(), "office", toolsFor(legacyCaller("office")), assistantChatRequest{Message: "hi"}, exec, nil); err != nil {
		t.Fatal(err)
	}
	if len(*called) != llmMaxCallsPerStep {
		t.Fatalf("executed %d calls, want %d", len(*called), llmMaxCallsPerStep)
	}
	// Every tool_call id still needs an answer, or the next request is invalid.
	messages := fake.requests[1]["messages"].([]any)
	answered := 0
	for _, m := range messages {
		if m.(map[string]any)["role"] == "tool" {
			answered++
		}
	}
	if answered != len(many) {
		t.Fatalf("answered %d of %d tool calls", answered, len(many))
	}
}

func TestRunLLMChatReportsFailureAfterToolsRan(t *testing.T) {
	fake := newFakeLLM(t, toolCallReply([2]string{"whoami", "{}"}), cannedReply{500, "down"})
	exec, _ := recordingExecutor(map[string]any{"whoami": map[string]any{}})
	res, err := runLLMChat(context.Background(), fake.client(), "office", toolsFor(legacyCaller("office")), assistantChatRequest{Message: "hi"}, exec, nil)
	if err == nil || len(res.Calls) != 1 || !res.Executed {
		t.Fatalf("err %v, calls %d, executed %v: executed calls must be reported with the error", err, len(res.Calls), res.Executed)
	}
}

func TestRunLLMChatHandlesBadArgumentsAndForwardsHistory(t *testing.T) {
	fake := newFakeLLM(t, toolCallReply([2]string{"whoami", "{not json"}), textReply("ok"))
	exec, called := recordingExecutor(map[string]any{"whoami": map[string]any{}})
	history := []assistantMessage{{Role: "user", Content: "früher"}, {Role: "assistant", Content: "antwort"}, {Role: "system", Content: "ignoriert"}}
	res, err := runLLMChat(context.Background(), fake.client(), "office", toolsFor(legacyCaller("office")), assistantChatRequest{Message: "jetzt", History: history}, exec, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(*called) != 0 || res.Calls[0].Error == "" || res.Executed {
		t.Fatalf("tool ran with unparsable arguments: %v %+v", *called, res)
	}
	var roles []string
	for _, m := range fake.requests[0]["messages"].([]any) {
		roles = append(roles, m.(map[string]any)["role"].(string))
	}
	if strings.Join(roles, ",") != "system,user,assistant,user" {
		t.Fatalf("roles: %v (client-supplied system messages must be dropped)", roles)
	}
}

func TestRunLLMChatRejectedCallIsNotAnExecution(t *testing.T) {
	fake := newFakeLLM(t, toolCallReply([2]string{"whoami", "{not json"}), cannedReply{500, "down"})
	exec, called := recordingExecutor(map[string]any{"whoami": map[string]any{}})
	res, err := runLLMChat(context.Background(), fake.client(), "office", toolsFor(legacyCaller("office")), assistantChatRequest{Message: "hi"}, exec, nil)
	if err == nil || len(*called) != 0 || res.Executed {
		t.Fatalf("err %v, executed %v: a rejected call must not block the rule-based fallback", err, res.Executed)
	}
	if len(res.Calls) != 1 {
		t.Fatalf("the rejected call is still reported: %+v", res.Calls)
	}
}

func TestRunLLMChatNormalizesEmptyArgumentsInTranscript(t *testing.T) {
	fake := newFakeLLM(t, toolCallReply([2]string{"whoami", ""}), textReply("ok"))
	exec, called := recordingExecutor(map[string]any{"whoami": map[string]any{}})
	if _, err := runLLMChat(context.Background(), fake.client(), "office", toolsFor(legacyCaller("office")), assistantChatRequest{Message: "hi"}, exec, nil); err != nil {
		t.Fatal(err)
	}
	if len(*called) != 1 {
		t.Fatalf("a tool without arguments must still run, executed %v", *called)
	}
	messages := fake.requests[1]["messages"].([]any)
	assistant := messages[len(messages)-2].(map[string]any)
	args := assistant["tool_calls"].([]any)[0].(map[string]any)["function"].(map[string]any)["arguments"]
	if args != "{}" {
		t.Fatalf("replayed arguments %q, want a JSON object", args)
	}
}

func recordingProposer() (actionProposer, *[]string) {
	var proposed []string
	return func(name string, args map[string]any) (assistantPendingAction, error) {
		proposed = append(proposed, name)
		return assistantPendingAction{ID: fmt.Sprintf("action-%d", len(proposed)), Tool: name, Arguments: args}, nil
	}, &proposed
}

func TestWriteToolsAreMarked(t *testing.T) {
	var got []string
	for _, tool := range allTools() {
		if tool.Write {
			got = append(got, tool.Name)
		}
	}
	if want := "approve_absence,approve_travel_statement,cancel_absence,create_client,issue_invoice,mark_invoice_paid,plan_visit,reject_absence,reject_travel_statement,request_absence,reschedule_visit,submit_travel_statement,substitute_visit"; strings.Join(sortedStrings(got), ",") != want {
		t.Fatalf("write tools: %v, want %s", got, want)
	}
}

func sortedStrings(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}

func TestRunLLMChatProposesWriteToolsInsteadOfRunningThem(t *testing.T) {
	fake := newFakeLLM(t,
		toolCallReply([2]string{"whoami", "{}"}, [2]string{"approve_absence", `{"employeeName":"Sabine Vogt"}`}),
		textReply("Bitte bestätigen."))
	exec, executed := recordingExecutor(map[string]any{"whoami": map[string]any{}, "approve_absence": map[string]any{"approved": true}})
	propose, proposed := recordingProposer()
	res, err := runLLMChat(context.Background(), fake.client(), "office", toolsFor(legacyCaller("office")), assistantChatRequest{Message: "Genehmige Sabine"}, exec, propose)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(*executed, ",") != "whoami" || strings.Join(*proposed, ",") != "approve_absence" {
		t.Fatalf("executed %v, proposed %v: only read tools may run", *executed, *proposed)
	}
	if len(res.Pending) != 1 || res.Pending[0].Tool != "approve_absence" || res.Pending[0].Arguments["employeeName"] != "Sabine Vogt" {
		t.Fatalf("pending: %+v", res.Pending)
	}
	if len(res.Calls) != 1 || res.Calls[0].Name != "whoami" {
		t.Fatalf("a proposal is not an executed call: %+v", res.Calls)
	}
	messages := fake.requests[1]["messages"].([]any)
	last := messages[len(messages)-1].(map[string]any)
	if last["role"] != "tool" || last["tool_call_id"] != "call_2" || !strings.Contains(last["content"].(string), "awaiting_user_confirmation") {
		t.Fatalf("model must be told the action is pending: %v", last)
	}
}

func TestRunLLMChatOnlyProposalsKeepTheFallbackOpen(t *testing.T) {
	fake := newFakeLLM(t, toolCallReply([2]string{"create_client", `{"firstName":"A","lastName":"B","careLevel":1,"city":"C"}`}), cannedReply{500, "down"})
	exec, executed := recordingExecutor(nil)
	propose, _ := recordingProposer()
	res, err := runLLMChat(context.Background(), fake.client(), "office", toolsFor(legacyCaller("office")), assistantChatRequest{Message: "hi"}, exec, propose)
	if err == nil || res.Executed || len(*executed) != 0 {
		t.Fatalf("err %v, executed %v: nothing ran, so the router may answer", err, res.Executed)
	}
}

func TestRunLLMChatCapsPendingActions(t *testing.T) {
	var many [][2]string
	for i := 0; i < llmMaxCallsPerStep; i++ {
		many = append(many, [2]string{"create_client", `{"firstName":"A","lastName":"B","careLevel":1,"city":"C"}`})
	}
	fake := newFakeLLM(t, toolCallReply(many...))
	exec, _ := recordingExecutor(nil)
	propose, proposed := recordingProposer()
	res, err := runLLMChat(context.Background(), fake.client(), "office", toolsFor(legacyCaller("office")), assistantChatRequest{Message: "hi"}, exec, propose)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Pending) != llmMaxPending || len(*proposed) != llmMaxPending {
		t.Fatalf("pending %d, proposed %d, want %d", len(res.Pending), len(*proposed), llmMaxPending)
	}
}

func TestAssistantLLMIntegration(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	chat := func(t *testing.T, fake *fakeLLM, email, message string) map[string]any {
		t.Helper()
		cfg := config.Config{JWTSecret: "test-secret-32-bytes-long-enough", TokenTTLHours: 1}
		if fake != nil {
			cfg.AssistantLLMBaseURL, cfg.AssistantLLMModel = fake.URL, "test-model"
		}
		handler := New(cfg, pool).Handler()
		post := func(path, token, body string) map[string]any {
			req := httptest.NewRequest("POST", path, bytes.NewBufferString(body))
			if token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != 200 {
				t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
			}
			var out map[string]any
			_ = json.Unmarshal(rec.Body.Bytes(), &out)
			return out
		}
		token := post("/api/v1/auth/login", "", fmt.Sprintf(`{"email":%q,"password":"demo1234"}`, email))["token"].(string)
		return post("/api/v1/assistant/chat", token, fmt.Sprintf(`{"message":%q}`, message))
	}
	auditCount := func(t *testing.T, action string) int {
		t.Helper()
		var n int
		if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE action=$1`, action).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// Story: assistent: Tool-Aufruf über das Modell
	t.Run("tool call, execution and final answer", func(t *testing.T) {
		fake := newFakeLLM(t, toolCallReply([2]string{"whoami", "{}"}), textReply("Du hast die Rolle Admin."))
		before := auditCount(t, "assistant.tool")
		out := chat(t, fake, "demo@matthias.de", "Wer bin ich?")
		if out["mode"] != "llm" || out["reply"] != "Du hast die Rolle Admin." {
			t.Fatalf("response: %v", out)
		}
		call := out["toolCalls"].([]any)[0].(map[string]any)
		if call["name"] != "whoami" || call["result"].(map[string]any)["roles"] != "Admin" {
			t.Fatalf("tool call: %v", call)
		}
		if got := len(fake.toolNames(0)); got != len(toolsFor(legacyCaller("office"))) {
			t.Fatalf("office was offered %d tools", got)
		}
		last := fake.requests[1]["messages"].([]any)
		toolMsg := last[len(last)-1].(map[string]any)
		if toolMsg["role"] != "tool" || toolMsg["tool_call_id"] != "call_1" || !strings.Contains(toolMsg["content"].(string), `"roles":"Admin"`) {
			t.Fatalf("tool result not returned to the model: %v", toolMsg)
		}
		if got := auditCount(t, "assistant.tool"); got != before+1 {
			t.Fatalf("audit rows %d -> %d", before, got)
		}
	})

	// Story: assistent: Modell ruft ein nicht freigegebenes Tool auf
	t.Run("the role restricts the offered and the executable tools", func(t *testing.T) {
		fake := newFakeLLM(t, toolCallReply([2]string{"budget_warnings", "{}"}), textReply("Das darf ich nicht."))
		before := auditCount(t, "assistant.tool")
		out := chat(t, fake, "feld@matthias.de", "Zeig Budgets")
		if names := fake.toolNames(0); !slices.Equal(slices.Sorted(slices.Values(names)), fieldToolNames) {
			t.Fatalf("field user was offered %v, want %v", names, fieldToolNames)
		}
		call := out["toolCalls"].([]any)[0].(map[string]any)
		if call["error"] == nil || call["result"] != nil {
			t.Fatalf("forbidden tool executed: %v", call)
		}
		if got := auditCount(t, "assistant.tool"); got != before {
			t.Fatal("forbidden tool call was audited as executed")
		}
		last := fake.requests[1]["messages"].([]any)
		if !strings.Contains(last[len(last)-1].(map[string]any)["content"].(string), "not available") {
			t.Fatalf("model not told the tool is unavailable: %v", last[len(last)-1])
		}
	})

	// Story: assistent: Modell nicht erreichbar
	t.Run("an LLM error falls back to the rule-based router", func(t *testing.T) {
		fake := newFakeLLM(t, cannedReply{500, "boom"})
		out := chat(t, fake, "demo@matthias.de", "budget")
		call := out["toolCalls"].([]any)[0].(map[string]any)
		if out["mode"] != "rules" || call["name"] != "budget_warnings" || call["error"] != nil {
			t.Fatalf("response: %v", out)
		}
	})

	// Story: assistent: Modell nicht erreichbar
	t.Run("a rejected call followed by an LLM error still falls back to the router", func(t *testing.T) {
		fake := newFakeLLM(t, toolCallReply([2]string{"whoami", "{not json"}), cannedReply{500, "boom"})
		out := chat(t, fake, "demo@matthias.de", "budget")
		if out["mode"] != "rules" || out["toolCalls"].([]any)[0].(map[string]any)["name"] != "budget_warnings" {
			t.Fatalf("response: %v", out)
		}
	})

	t.Run("without LLM configuration the router answers", func(t *testing.T) {
		out := chat(t, nil, "demo@matthias.de", "budget")
		if out["mode"] != "rules" || out["toolCalls"].([]any)[0].(map[string]any)["name"] != "budget_warnings" {
			t.Fatalf("response: %v", out)
		}
	})
}
