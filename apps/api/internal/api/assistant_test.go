package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"matthias/api/internal/config"
)

func TestToolRoles(t *testing.T) {
	if got := len(toolsForRole("office")); got != 17 {
		t.Fatalf("office tools: %d", got)
	}
	field := toolsForRole("field")
	if len(field) != 2 || field[0].Name != "whoami" || field[1].Name != "list_today_visits" {
		t.Fatalf("field tools: %v", field)
	}
	if _, err := findTool("budget_warnings", "client"); err == nil {
		t.Fatal("client can access budget")
	}
	if _, err := findTool("missing", "office"); err == nil {
		t.Fatal("unknown tool accepted")
	}
}

func TestRouteIntent(t *testing.T) {
	for _, tc := range []struct{ message, want string }{{"budget", "budget_warnings"}, {"urlaub genehmigen", "approve_absence"}, {"rechnungen", "list_open_invoices"}, {"fahrten", "list_trips"}, {"termine", "list_today_visits"}, {"auslastung", "dashboard_summary"}, {"hallo", "whoami"}} {
		t.Run(tc.message, func(t *testing.T) {
			got, _ := routeIntent(tc.message)
			if got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestSummarizeWarnings(t *testing.T) {
	if got := summarize("budget_warnings", map[string]any{"warnings": []map[string]any{}}); !strings.Contains(got, "keine Warnungen") {
		t.Fatal(got)
	}
	if got := summarize("budget_warnings", map[string]any{"warnings": []map[string]any{{"name": "Anna", "percent": 90}}}); !strings.Contains(got, "Anna (90 %)") {
		t.Fatal(got)
	}
}

func TestAPIKeys(t *testing.T) {
	key, hash, err := newAPIKey()
	if err != nil {
		t.Fatal(err)
	}
	other, _, err := newAPIKey()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(key, "nk_") || key == other || hash != hashAPIKey(key) || hashAPIKey(key) != hashAPIKey(key) || hashAPIKey(key) == hashAPIKey(other) {
		t.Fatal("invalid key generation or hash")
	}
}

func TestMCPAndAssistantIntegration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	cfg := config.Config{JWTSecret: "test-secret-32-bytes-long-enough", TokenTTLHours: 1}
	handler := New(cfg, pool).Handler()
	request := func(path, token, body string, status int) map[string]any {
		t.Helper()
		req := httptest.NewRequest("POST", path, bytes.NewBufferString(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s: status %d: %s", path, rec.Code, rec.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	field := request("/api/v1/auth/login", "", `{"email":"feld@matthias.de","password":"demo1234"}`, 200)["token"].(string)
	office := request("/api/v1/auth/login", "", `{"email":"demo@matthias.de","password":"demo1234"}`, 200)["token"].(string)
	list := request("/mcp", field, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`, 200)["result"].(map[string]any)
	if len(list["tools"].([]any)) != 2 {
		t.Fatal(list)
	}
	blocked := request("/mcp", field, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"budget_warnings"}}`, 200)["result"].(map[string]any)
	if blocked["isError"] != true {
		t.Fatal(blocked)
	}
	created := request("/api/v1/api-keys", office, `{"name":"integration test"}`, 201)
	t.Cleanup(func() {
		req := httptest.NewRequest("DELETE", "/api/v1/api-keys/"+created["id"].(string), nil)
		req.Header.Set("Authorization", "Bearer "+office)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != 204 {
			t.Errorf("cleanup: %d %s", rec.Code, rec.Body.String())
		}
	})
	key := created["key"].(string)
	request("/mcp", key, `{"jsonrpc":"2.0","id":3,"method":"initialize"}`, 200)
	officeList := request("/mcp", key, `{"jsonrpc":"2.0","id":4,"method":"tools/list"}`, 200)["result"].(map[string]any)
	if len(officeList["tools"].([]any)) != 17 {
		t.Fatal(officeList)
	}
	for _, tc := range []struct {
		token   string
		blocked bool
	}{{office, false}, {field, true}} {
		out := request("/api/v1/assistant/chat", tc.token, `{"message":"budget"}`, 200)
		calls := out["toolCalls"].([]any)
		call := calls[0].(map[string]any)
		_, hasError := call["error"]
		if hasError != tc.blocked {
			t.Fatalf("chat: %v", out)
		}
	}
}
