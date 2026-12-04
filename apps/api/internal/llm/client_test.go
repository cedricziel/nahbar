package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestChatSendsToolsAndParsesToolCalls(t *testing.T) {
	var gotPath, gotAuth string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotAuth = r.URL.Path, r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":null,"tool_calls":[
			{"id":"call_1","type":"function","function":{"name":"whoami","arguments":"{\"a\":1}"}}]}}]}`))
	}))
	defer srv.Close()

	c := New(srv.URL+"/v1/", "secret-key", "test-model")
	msg, err := c.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}},
		[]Tool{{Name: "whoami", Description: "d", Parameters: map[string]any{"type": "object"}}})
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/v1/chat/completions" || gotAuth != "Bearer secret-key" {
		t.Fatalf("path %q auth %q", gotPath, gotAuth)
	}
	if gotBody["model"] != "test-model" {
		t.Fatalf("body: %v", gotBody)
	}
	tools := gotBody["tools"].([]any)
	fn := tools[0].(map[string]any)["function"].(map[string]any)
	if tools[0].(map[string]any)["type"] != "function" || fn["name"] != "whoami" {
		t.Fatalf("tools: %v", tools)
	}
	if len(msg.ToolCalls) != 1 || msg.ToolCalls[0].ID != "call_1" || msg.ToolCalls[0].Function.Name != "whoami" || msg.ToolCalls[0].Function.Arguments != `{"a":1}` {
		t.Fatalf("message: %+v", msg)
	}
}

func TestChatOmitsAuthorizationWithoutKeyAndToolsWithoutTools(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("authorization sent without key")
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if _, ok := body["tools"]; ok {
			t.Error("tools sent although none given")
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"hallo"}}]}`))
	}))
	defer srv.Close()
	msg, err := New(srv.URL, "", "m").Chat(context.Background(), []Message{{Role: "user", Content: "hi"}}, nil)
	if err != nil || msg.Content != "hallo" {
		t.Fatalf("%+v %v", msg, err)
	}
}

func TestChatReturnsRefusalWhenThereIsNoContent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":null,"refusal":"Das darf ich nicht."}}]}`))
	}))
	defer srv.Close()
	msg, err := New(srv.URL, "", "m").Chat(context.Background(), []Message{{Role: "user", Content: "hi"}}, nil)
	if err != nil || msg.Content != "Das darf ich nicht." {
		t.Fatalf("%+v %v: a refusal must not become a blank answer", msg, err)
	}
}

func TestChatErrors(t *testing.T) {
	for name, handler := range map[string]http.HandlerFunc{
		"http error": func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "boom secret-key", 500) },
		"bad json":   func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("{")) },
		"no choices": func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"choices":[]}`)) },
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(handler)
			defer srv.Close()
			_, err := New(srv.URL, "secret-key", "m").Chat(context.Background(), []Message{{Role: "user", Content: "x"}}, nil)
			if err == nil {
				t.Fatal("no error")
			}
			if strings.Contains(err.Error(), "secret-key") {
				t.Fatalf("error leaks response body or key: %v", err)
			}
		})
	}
}
