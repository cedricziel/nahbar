package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"matthias/api/internal/accesslog"
)

type accessRow struct {
	Method, Route, Entity, Tool, UserID, APIKeyID, Role, Channel, IP, IDs string
	Status                                                                int
}

// accessRows returns the access log entries that match where, oldest first.
// It writes what the server still buffers first.
func (e *itEnv) accessRows(t *testing.T, where string, args ...any) []accessRow {
	t.Helper()
	if err := e.srv.access.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	rows, err := e.owner.Query(context.Background(), `
		SELECT method, route, entity, coalesce(tool, ''), coalesce(user_id::text, ''), coalesce(api_key_id::text, ''),
		       coalesce(role, ''), channel, coalesce(client_ip, ''), entity_ids::text, status
		FROM access_log WHERE `+where+` ORDER BY at, id`, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []accessRow
	for rows.Next() {
		var r accessRow
		if err := rows.Scan(&r.Method, &r.Route, &r.Entity, &r.Tool, &r.UserID, &r.APIKeyID, &r.Role, &r.Channel, &r.IP, &r.IDs, &r.Status); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

func (e *itEnv) accessOf(t *testing.T, fx tenantFx) []accessRow {
	return e.accessRows(t, `tenant_id = $1`, fx.ID)
}

// withRequestID sends a request with an id of its own, which is how a test finds
// the entry of a request that has no tenant.
func (e *itEnv) withRequestID(t *testing.T, id, method, path, token string, body string) int {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("X-Request-Id", id)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec.Code
}

// Story: implizite-protokollierung: Kundin geöffnet
func TestOpeningAClientIsLogged(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"], nil)

	got := e.accessRows(t, `tenant_id = $1 AND route = '/api/v1/clients/{id}'`, fx.ID)
	if len(got) != 1 {
		t.Fatalf("%d entries, want 1: %+v", len(got), got)
	}
	office := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office'`, fx.ID)
	want := accessRow{Method: "GET", Route: "/api/v1/clients/{id}", Entity: "kern", UserID: office, Role: "buero", Channel: "app",
		IP: "192.0.2.1", IDs: "{" + fx.ClientID + "}", Status: 200}
	if got[0] != want {
		t.Fatalf("entry\n got %+v\nwant %+v", got[0], want)
	}
}

// Story: implizite-protokollierung: Verweigerter Zugriff
func TestRefusedAccessIsLoggedWithItsStatus(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 403, "GET", "/api/v1/history/client/"+fx.ClientID, fx.Tokens["field"], nil)

	got := e.accessRows(t, `tenant_id = $1 AND route LIKE '/api/v1/history/%'`, fx.ID)
	if len(got) != 1 || got[0].Status != 403 || got[0].IDs != "{"+fx.ClientID+"}" {
		t.Fatalf("entries %+v, want one 403 naming the client", got)
	}
}

// Story: implizite-protokollierung: Suche
func TestSearchTermsAndQueryParametersAreNeverStored(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 200, "GET", "/api/v1/clients?query=M%C3%BCller&status=active", fx.Tokens["office"], nil)

	got := e.accessRows(t, `tenant_id = $1 AND route = '/api/v1/clients'`, fx.ID)
	if len(got) != 1 {
		t.Fatalf("%d entries for the search, want 1", len(got))
	}
	everything := e.scalar(t, `SELECT string_agg(row_to_json(a)::text, ' ') FROM access_log a WHERE tenant_id=$1`, fx.ID)
	for _, leaked := range []string{"Müller", "ller", "query", "status=active", "?"} {
		if strings.Contains(everything, leaked) {
			t.Errorf("the access log contains %q: %s", leaked, everything)
		}
	}
}

// Story: implizite-protokollierung: Anmeldeversuch
func TestFailedLoginIsLoggedWithoutTheEmail(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	email := "office@" + fx.Slug + ".test"
	if got := e.withRequestID(t, "fail-"+fx.Slug, "POST", "/api/v1/auth/login", "", `{"email":"`+email+`","password":"wrong-password"}`); got != 401 {
		t.Fatalf("status %d", got)
	}
	got := e.accessRows(t, `request_id = $1`, "fail-"+fx.Slug)
	if len(got) != 1 || got[0].Status != 401 || got[0].Route != "/api/v1/auth/login" || got[0].Channel != "public" || got[0].IP == "" {
		t.Fatalf("entries %+v, want one public 401 with the address", got)
	}
	if everything := e.scalar(t, `SELECT row_to_json(a)::text FROM access_log a WHERE request_id=$1`, "fail-"+fx.Slug); strings.Contains(everything, email) || strings.Contains(everything, "wrong-password") {
		t.Fatalf("the login attempt stored credentials: %s", everything)
	}
}

func TestSuccessfulLoginNamesTheUser(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	if got := e.withRequestID(t, "ok-"+fx.Slug, "POST", "/api/v1/auth/login", "", `{"email":"office@`+fx.Slug+`.test","password":"`+testPassword+`"}`); got != 200 {
		t.Fatalf("status %d", got)
	}
	got := e.accessRows(t, `request_id = $1`, "ok-"+fx.Slug)
	office := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office'`, fx.ID)
	if len(got) != 1 || got[0].Status != 200 || got[0].UserID != office {
		t.Fatalf("entries %+v, want one 200 for the office user", got)
	}
}

func TestUnauthenticatedAndUnknownRequestsAreLogged(t *testing.T) {
	e := newEnv(t)
	id := "anon-" + e.scalar(t, `SELECT substr(md5(random()::text), 1, 8)`)
	if got := e.withRequestID(t, id+"-a", "GET", "/api/v1/clients", "", ""); got != 401 {
		t.Fatalf("status %d", got)
	}
	if got := e.withRequestID(t, id+"-b", "GET", "/api/v1/secret-client-name-12345", "", ""); got != 401 && got != 404 {
		t.Fatalf("status %d", got)
	}
	rows := e.accessRows(t, `request_id LIKE $1`, id+"-%")
	if len(rows) != 2 || rows[0].Status != 401 || rows[0].UserID != "" {
		t.Fatalf("entries %+v, want two without user, the first a 401", rows)
	}
	for _, r := range rows {
		if strings.Contains(r.Route, "secret-client-name") {
			t.Fatalf("the raw path was stored: %q", r.Route)
		}
	}
}

func TestRolledBackRequestStaysInTheAccessLog(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 422, "POST", "/api/v1/clients", fx.Tokens["office"], map[string]any{"firstName": ""})
	got := e.accessRows(t, `tenant_id = $1 AND method = 'POST' AND route = '/api/v1/clients'`, fx.ID)
	if len(got) != 1 || got[0].Status < 400 || got[0].Route != "/api/v1/clients" {
		t.Fatalf("entries %+v, want the refused creation", got)
	}
}

// Story: implizite-protokollierung: Werkzeug über MCP
func TestToolCallsAreLoggedWithTheirIds(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	created := e.expect(t, 201, "POST", "/api/v1/api-keys", office, map[string]any{"name": "mcp"})
	keyID, key := created["id"].(string), created["key"].(string)

	if text, isErr := e.mcpTool(t, key, "entity_history", map[string]any{"entity": "client", "entityId": fx.ClientID}); isErr {
		t.Fatal(text)
	}
	got := e.accessRows(t, `tenant_id = $1 AND tool = 'entity_history'`, fx.ID)
	if len(got) != 1 {
		t.Fatalf("%d tool entries, want 1", len(got))
	}
	if r := got[0]; r.APIKeyID != keyID || r.IDs != "{"+fx.ClientID+"}" || r.Channel != "api" || r.Status != 200 {
		t.Fatalf("entry %+v, want the key, the client and channel api", r)
	}
	// Names and free text of arguments stay out; only UUID values are kept.
	e.mcpTool(t, office, "list_clients", map[string]any{"query": "Müller"})
	if everything := e.scalar(t, `SELECT string_agg(row_to_json(a)::text, ' ') FROM access_log a WHERE tenant_id=$1`, fx.ID); strings.Contains(everything, "ller") {
		t.Fatalf("a tool argument was stored: %s", everything)
	}
}

func TestRefusedToolCallIsLogged(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.mcpCallRaw(t, fx.Tokens["client"], "issue_invoice", map[string]any{"id": fx.ClientID})
	got := e.accessRows(t, `tenant_id = $1 AND tool = 'issue_invoice'`, fx.ID)
	if len(got) != 1 || got[0].Status != 403 {
		t.Fatalf("entries %+v, want one refused call with 403", got)
	}
	e.mcpCallRaw(t, fx.Tokens["office"], "tool-named-after-a-client-Mueller", map[string]any{})
	if got := e.accessRows(t, `tenant_id = $1 AND tool = '(unknown)'`, fx.ID); len(got) != 1 || got[0].Status != 404 {
		t.Fatalf("entries %+v, want one unknown tool, without the name", got)
	}
}

// mcpCallRaw calls a tool and accepts any answer.
func (e *itEnv) mcpCallRaw(t *testing.T, token, name string, args map[string]any) {
	t.Helper()
	body := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": name, "arguments": args}}
	e.call(t, "POST", "/mcp", token, body)
}

func TestPanickingHandlerIsLoggedAsAnError(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	srv := e.srv
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Recoverer)
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(srv.logAccess)
		moduleRouter{s: srv, r: r.With(srv.authenticate, srv.tenantTx), module: "kern", prefix: "/api/v1"}.
			post("/probe/{id}", "klienten.bearbeiten", func(http.ResponseWriter, *http.Request) { panic("boom") })
	})
	if got := probeCall(r, "POST", "/api/v1/probe/"+probeID, fx.Tokens["office"]); got != 500 {
		t.Fatalf("status %d", got)
	}
	got := e.accessRows(t, `tenant_id = $1 AND route = '/api/v1/probe/{id}'`, fx.ID)
	if len(got) != 1 || got[0].Status != 500 {
		t.Fatalf("entries %+v, want one 500", got)
	}
}

func TestHealthProbesAreNotLogged(t *testing.T) {
	e := newEnv(t)
	e.withRequestID(t, "probe-health", "GET", "/healthz", "", "")
	e.withRequestID(t, "probe-ready", "GET", "/readyz", "", "")
	if got := e.accessRows(t, `request_id IN ('probe-health', 'probe-ready')`); len(got) != 0 {
		t.Fatalf("%d entries for the health probes, want none", len(got))
	}
}

// spySink collects what the writer would store, so a test can see when.
type spySink struct {
	mu      sync.Mutex
	entries []accesslog.Entry
}

func (s *spySink) write(_ context.Context, batch []accesslog.Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = append(s.entries, batch...)
	return nil
}

func (s *spySink) all() []accesslog.Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.entries)
}

// spyOn makes the server write its access log into a spy.
func (e *itEnv) spyOn() *spySink {
	spy := &spySink{}
	e.srv.access = accesslog.New(spy.write, accesslog.Options{FlushEvery: time.Hour})
	return spy
}

// probeRouter serves one dispatch route below logAccess, with extra outer middleware.
func (e *itEnv) probeRouter(handler http.HandlerFunc, outer ...func(http.Handler) http.Handler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(outer...)
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(e.srv.logAccess)
		moduleRouter{s: e.srv, r: r.With(e.srv.authenticate, e.srv.tenantTx), module: "assistent", prefix: "/api/v1"}.
			dispatch("POST", "/probe", handler)
	})
	return r
}

func TestToolCallEntriesAreWrittenAfterTheTransactionEnds(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	spy := e.spyOn()
	var during int
	h := e.probeRouter(func(w http.ResponseWriter, r *http.Request) {
		for i := 0; i < 3; i++ {
			if _, err := e.srv.runTool(r, "whoami", map[string]any{}); err != nil {
				t.Error(err)
			}
		}
		// The request still holds its transaction, hence a pool connection. Whatever the
		// writer receives now could make a caller write for itself and need a second one.
		if err := e.srv.access.Flush(context.Background()); err != nil {
			t.Error(err)
		}
		during = len(spy.all())
		w.WriteHeader(http.StatusNoContent)
	})
	if got := probeCall(h, "POST", "/api/v1/probe", fx.Tokens["office"]); got != http.StatusNoContent {
		t.Fatalf("status %d", got)
	}
	if during != 0 {
		t.Fatalf("%d entries reached the writer while the request transaction was open", during)
	}
	if err := e.srv.access.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	tools := 0
	for _, entry := range spy.all() {
		if entry.Tool == "whoami" {
			tools++
		}
	}
	if len(spy.all()) != 4 || tools != 3 {
		t.Fatalf("writer got %d entries with %d tool calls, want the request and three calls", len(spy.all()), tools)
	}
}

func TestRequestThatRunsOutOfTimeIsLoggedAs504(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	spy := e.spyOn()
	h := e.probeRouter(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done() // answers nothing; the Timeout middleware answers 504 after this returns
	}, middleware.Timeout(50*time.Millisecond))
	if got := probeCall(h, "POST", "/api/v1/probe", fx.Tokens["office"]); got != http.StatusGatewayTimeout {
		t.Fatalf("status %d, want the 504 of the Timeout middleware", got)
	}
	if err := e.srv.access.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	var got []int
	for _, entry := range spy.all() {
		got = append(got, entry.Status)
	}
	if !slices.Equal(got, []int{http.StatusGatewayTimeout}) {
		t.Fatalf("logged statuses %v, want one 504", got)
	}
}

func TestFailedOAuthPasswordLoginIsLoggedWithoutTheEmail(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	_, challenge := pkcePair()
	client := e.newClient(t, "Mein Assistent")
	q := authzQuery(client, challenge)
	cookie := csrfOf(t, e.send("GET", "/oauth/authorize?"+q.Encode(), nil))
	email := "office@" + fx.Slug + ".test"

	id := "oauth-fail-" + fx.Slug
	if rec := e.loginStep(q, cookie, email, "wrong-password", withHeader("X-Request-Id", id)); rec.Code != 401 {
		t.Fatalf("status %d", rec.Code)
	}
	got := e.accessRows(t, `request_id = $1`, id)
	if len(got) != 1 || got[0].Route != "/oauth/authorize" || got[0].Method != "POST" || got[0].Status != 401 || got[0].Channel != "public" {
		t.Fatalf("entries %+v, want one public 401 for the authorize route", got)
	}
	everything := e.scalar(t, `SELECT row_to_json(a)::text FROM access_log a WHERE request_id=$1`, id)
	for _, leaked := range []string{email, "wrong-password", "st4te", client, "?"} {
		if strings.Contains(everything, leaked) {
			t.Errorf("the entry holds %q: %s", leaked, everything)
		}
	}

	okID := "oauth-ok-" + fx.Slug
	e.loginStep(q, cookie, email, testPassword, withHeader("X-Request-Id", okID))
	office := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office'`, fx.ID)
	if got := e.accessRows(t, `request_id = $1`, okID); len(got) != 1 || got[0].UserID != office || got[0].Status != 200 {
		t.Fatalf("entries %+v, want the successful login of the office user", got)
	}
}

func TestRequestsAfterCloseAreStillLogged(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	if err := e.srv.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	// A handler that outlives the shutdown timeout records into a closed writer,
	// which writes the entry itself instead of dropping it or panicking.
	e.withRequestID(t, "late-"+fx.Slug, "GET", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"], "")
	got := e.accessRows(t, `request_id = $1`, "late-"+fx.Slug)
	if len(got) != 1 {
		t.Fatalf("entries %+v, want the late request", got)
	}
}
