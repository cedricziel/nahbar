package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"matthias/api/internal/config"
)

// fieldToolNames is what a field user may use: read access to own data, and
// requesting, cancelling and submitting their own absences and statements.
var fieldToolNames = []string{"absence_balance", "cancel_absence", "list_absences", "list_today_visits", "list_travel_statements", "list_visits", "request_absence", "submit_travel_statement", "whoami"}

func sortedToolNames(tools []Tool) []string {
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	sort.Strings(names)
	return names
}

func TestToolRoles(t *testing.T) {
	if got := sortedToolNames(toolsFor(legacyCaller("field"))); !slices.Equal(got, fieldToolNames) {
		t.Fatalf("field tools: %v, want %v", got, fieldToolNames)
	}
	if got, want := sortedToolNames(toolsFor(legacyCaller("client"))), []string{"list_my_invoices", "list_my_visits", "whoami"}; !slices.Equal(got, want) {
		t.Fatalf("client tools: %v, want %v", got, want)
	}
	office := sortedToolNames(toolsFor(legacyCaller("office")))
	for _, name := range []string{"list_visits", "list_travel_statements", "list_absences", "absence_balance", "budget_warnings"} {
		if !slices.Contains(office, name) {
			t.Fatalf("office lacks %s: %v", name, office)
		}
	}
	for _, name := range []string{"list_my_invoices", "list_my_visits"} {
		if slices.Contains(office, name) {
			t.Fatalf("office sees the client tool %s", name)
		}
	}
	if _, err := findTool("budget_warnings", legacyCaller("client")); err == nil {
		t.Fatal("client can access budget")
	}
	if _, err := findTool("missing", legacyCaller("office")); err == nil {
		t.Fatal("unknown tool accepted")
	}
}

func TestRouteIntent(t *testing.T) {
	for _, tc := range []struct{ message, want string }{{"budget", "budget_warnings"}, {"urlaub genehmigen", "approve_absence"}, {"rechnungen", "list_open_invoices"}, {"fahrten", "list_trips"}, {"termine", "list_today_visits"}, {"auslastung", "dashboard_summary"}, {"hallo", "whoami"}} {
		t.Run(tc.message, func(t *testing.T) {
			got, _ := routeIntent(tc.message, toolsFor(legacyCaller("office")))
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
	var names []string
	for _, tool := range list["tools"].([]any) {
		names = append(names, tool.(map[string]any)["name"].(string))
	}
	sort.Strings(names)
	if !slices.Equal(names, fieldToolNames) {
		t.Fatalf("field sees %v, want %v", names, fieldToolNames)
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
	if len(officeList["tools"].([]any)) != len(toolsFor(legacyCaller("office"))) {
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
