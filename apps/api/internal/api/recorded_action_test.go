package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"matthias/api/internal/config"
)

const probeID = "6f1c2f1e-5b7a-4a52-9d64-0e5d9a1c7b10"

// probeServer mounts routes next to the real middleware chain: authenticate,
// tenantTx and moduleRouter.handle, which is where actions are recorded.
func (e *itEnv) probeServer(t *testing.T, register func(*Server, moduleRouter)) http.Handler {
	t.Helper()
	srv := New(config.Config{JWTSecret: testSecret, TokenTTLHours: 1}, e.app)
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		register(srv, moduleRouter{s: srv, r: r.With(srv.authenticate, srv.tenantTx), module: "kern", prefix: "/api/v1"})
	})
	return r
}

func probeCall(h http.Handler, method, path, token string) int {
	req := httptest.NewRequest(method, path, strings.NewReader("{}"))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func (e *itEnv) actions(t *testing.T, tenantID string) []string {
	t.Helper()
	rows, err := e.owner.Query(context.Background(), `SELECT action || '|' || entity || '|' || coalesce(entity_id::text, '')
		FROM audit_log WHERE tenant_id=$1 ORDER BY seq`, tenantID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

func TestRouteWithoutAuditCallLeavesTheDefaultAction(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	h := e.probeServer(t, func(_ *Server, m moduleRouter) {
		m.post("/probe/{id}", "klienten.bearbeiten", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	})
	if got := probeCall(h, "POST", "/api/v1/probe/"+probeID, fx.Tokens["office"]); got != 204 {
		t.Fatalf("status %d", got)
	}
	want := "klienten.bearbeiten|kern|" + probeID
	if got := e.actions(t, fx.ID); len(got) != 1 || got[0] != want {
		t.Fatalf("actions %v, want [%s]", got, want)
	}
	if got := e.scalar(t, `SELECT after->>'method' || ' ' || (after->>'route') FROM audit_log WHERE tenant_id=$1`, fx.ID); got != "POST /api/v1/probe/{id}" {
		t.Fatalf("default action describes %q", got)
	}
}

// Story: implizite-protokollierung: Eigener Vorgang bleibt
func TestNamedActionReplacesTheDefault(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	h := e.probeServer(t, func(s *Server, m moduleRouter) {
		m.post("/probe/{id}", "klienten.bearbeiten", func(w http.ResponseWriter, r *http.Request) {
			s.audit(r, "issue", "invoice", probeID, nil, nil)
			w.WriteHeader(http.StatusNoContent)
		})
	})
	probeCall(h, "POST", "/api/v1/probe/"+probeID, fx.Tokens["office"])
	if got := e.actions(t, fx.ID); len(got) != 1 || got[0] != "issue|invoice|"+probeID {
		t.Fatalf("actions %v, want only the named one", got)
	}
}

func TestFailedRequestLeavesNoAction(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	h := e.probeServer(t, func(s *Server, m moduleRouter) {
		m.post("/probe/{id}", "klienten.bearbeiten", func(w http.ResponseWriter, r *http.Request) {
			s.audit(r, "issue", "invoice", probeID, nil, nil)
			fail(w, http.StatusConflict, "conflict")
		})
		m.post("/empty/{id}", "klienten.bearbeiten", func(w http.ResponseWriter, _ *http.Request) {
			fail(w, http.StatusUnprocessableEntity, "invalid")
		})
	})
	probeCall(h, "POST", "/api/v1/probe/"+probeID, fx.Tokens["office"])
	probeCall(h, "POST", "/api/v1/empty/"+probeID, fx.Tokens["office"])
	if got := e.actions(t, fx.ID); len(got) != 0 {
		t.Fatalf("actions %v after refused requests, want none", got)
	}
}

// Story: aenderungsprotokoll: Fehlgeschlagene Anfrage
func TestFailedRequestLeavesNeitherChangeNorEntry(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.addVisit(t, fx, fx.ClientID, "planned", time.Now(), 60)
	h := e.probeServer(t, func(s *Server, m moduleRouter) {
		m.post("/probe/{id}", "klienten.bearbeiten", func(w http.ResponseWriter, r *http.Request) {
			_, _ = s.q(r).Exec(r.Context(), `UPDATE visits SET status='cancelled' WHERE id=$1`, visit)
			fail(w, http.StatusConflict, "conflict")
		})
	})
	if got := probeCall(h, "POST", "/api/v1/probe/"+probeID, fx.Tokens["office"]); got != http.StatusConflict {
		t.Fatalf("status %d, want 409", got)
	}
	if got := e.scalar(t, `SELECT status FROM visits WHERE id=$1`, visit); got != "planned" {
		t.Fatalf("the visit is %q after the refused request, want planned", got)
	}
	if got := e.changes(t, fx.ID, "visit", visit); len(got) != 1 || got[0].Op != "create" {
		t.Fatalf("history of the visit = %+v, want only its creation", got)
	}
}

// An action that cannot be written turns the answer into a 500 before anything
// is sent, and the change of the request is rolled back with it.
func TestUnwritableActionFailsTheRequest(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	h := e.probeServer(t, func(s *Server, m moduleRouter) {
		m.post("/probe/{id}", "klienten.bearbeiten", func(w http.ResponseWriter, r *http.Request) {
			_, _ = s.q(r).Exec(r.Context(), `UPDATE clients SET notes='changed' WHERE id=$1`, fx.ClientID)
			s.audit(r, "update", "client", "not-a-uuid", nil, nil)
			w.WriteHeader(http.StatusNoContent)
		})
	})
	if got := probeCall(h, "POST", "/api/v1/probe/"+probeID, fx.Tokens["office"]); got != 500 {
		t.Fatalf("status %d, want 500", got)
	}
	if got := e.scalar(t, `SELECT notes FROM clients WHERE id=$1`, fx.ClientID); got == "changed" {
		t.Fatal("the change survived its failed action")
	}
}

func TestReplayedRequestLeavesNoSecondAction(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	h := e.probeServer(t, func(s *Server, m moduleRouter) {
		m.post("/probe/{id}", "klienten.bearbeiten", s.idempotent(func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, http.StatusOK, map[string]string{"ok": "yes"})
		}))
	})
	call := func() {
		req := httptest.NewRequest("POST", "/api/v1/probe/"+probeID, strings.NewReader("{}"))
		req.Header.Set("Authorization", "Bearer "+fx.Tokens["office"])
		req.Header.Set("Idempotency-Key", "k-1")
		h.ServeHTTP(httptest.NewRecorder(), req)
	}
	call()
	call()
	if got := e.actions(t, fx.ID); len(got) != 1 {
		t.Fatalf("actions %v, want one: the retry changed nothing", got)
	}
}

// Every route that writes ends in one action even when its handler names none.
// The handlers are replaced by a stub, so the test shows what the routing
// guarantees and not what a handler happens to do.
func TestEveryWritingRouteRecordsAnAction(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	stub := func(http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }
	}
	srv := New(config.Config{JWTSecret: testSecret, TokenTTLHours: 1}, e.app)
	srv.routes = nil
	r := chi.NewRouter()
	everything := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			c := *claimsFrom(req.Context())
			c.Grants = Grants{}
			for _, p := range permissions {
				c.Grants[p.Key] = ScopeAll
			}
			c.Modules = nil
			for _, m := range modules {
				c.Modules = append(c.Modules, m.Key)
			}
			next.ServeHTTP(w, req.WithContext(context.WithValue(req.Context(), claimsKey, &c)))
		})
	}
	r.Route("/api/v1", func(r chi.Router) {
		group := r.With(srv.authenticate, srv.tenantTx, everything)
		for _, mod := range moduleRoutes {
			mod.register(srv, moduleRouter{s: srv, r: group, module: mod.module, prefix: "/api/v1", wrap: stub})
		}
	})

	param := regexp.MustCompile(`\{[^}]+\}`)
	tested := 0
	for _, spec := range srv.routes {
		if spec.Method == http.MethodGet || spec.Method == http.MethodHead || spec.Dispatch || spec.Private {
			continue
		}
		path := param.ReplaceAllString(spec.Pattern, probeID)
		before := len(e.actions(t, fx.ID))
		if got := probeCall(r, spec.Method, path, fx.Tokens["office"]); got != http.StatusNoContent {
			t.Errorf("%s %s: status %d, want the stub's 204", spec.Method, spec.Pattern, got)
			continue
		}
		got := e.actions(t, fx.ID)
		if len(got) != before+1 {
			t.Errorf("%s %s recorded %d actions, want 1", spec.Method, spec.Pattern, len(got)-before)
			continue
		}
		wantAction := spec.Permission
		if wantAction == "" {
			wantAction = spec.Module + "." + strings.ToLower(spec.Method)
		}
		if !strings.HasPrefix(got[before], wantAction+"|"+spec.Module+"|") {
			t.Errorf("%s %s recorded %q, want action %s of module %s", spec.Method, spec.Pattern, got[before], wantAction, spec.Module)
		}
		tested++
	}
	if tested < 60 {
		t.Fatalf("only %d writing routes tested, expected the whole API", tested)
	}
}
