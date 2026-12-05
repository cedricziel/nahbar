package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"matthias/api/internal/auth"
	"matthias/api/internal/config"
)

// changeContext is who and what a history row names, read for the newest
// entity_changes row of the tenant.
type changeContext struct{ Entity, Channel, Actor, ActorName, APIKey, RequestID string }

func (e *itEnv) newestChange(t *testing.T, tenantID, entity string) changeContext {
	t.Helper()
	var c changeContext
	err := e.owner.QueryRow(context.Background(), `
		SELECT entity, channel, coalesce(actor_user_id::text,''), coalesce(actor_name,''),
		       coalesce(api_key_id::text,''), coalesce(request_id,'')
		FROM entity_changes WHERE tenant_id=$1 AND entity=$2 ORDER BY seq DESC LIMIT 1`, tenantID, entity).
		Scan(&c.Entity, &c.Channel, &c.Actor, &c.ActorName, &c.APIKey, &c.RequestID)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestChangesNameChannelActorAndRequest(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	officeUser := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office'`, fx.ID)
	created := e.expect(t, 201, "POST", "/api/v1/api-keys", office, map[string]any{"name": "mcp"})
	keyID, key := created["id"].(string), created["key"].(string)

	createClient := func(name string) map[string]any {
		return map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{
			"name": "create_client", "arguments": map[string]any{"firstName": "Ina", "lastName": name, "careLevel": 2, "city": "Neuss"}}}
	}

	t.Run("app", func(t *testing.T) {
		e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID, office, map[string]any{"insuranceNumber": "K987654321"})
		got := e.newestChange(t, fx.ID, "client")
		if got.Channel != "app" || got.Actor != officeUser || got.ActorName != "office" || got.APIKey != "" || got.RequestID == "" {
			t.Fatalf("JWT request recorded as %+v", got)
		}
	})
	t.Run("mcp", func(t *testing.T) {
		e.expect(t, 200, "POST", "/mcp", office, createClient("Mcp"))
		got := e.newestChange(t, fx.ID, "client")
		if got.Channel != "mcp" || got.Actor != officeUser || got.APIKey != "" {
			t.Fatalf("MCP call with a JWT recorded as %+v", got)
		}
	})
	t.Run("api", func(t *testing.T) {
		e.expect(t, 200, "POST", "/mcp", key, createClient("Api"))
		got := e.newestChange(t, fx.ID, "client")
		if got.Channel != "api" || got.APIKey != keyID || got.Actor != officeUser {
			t.Fatalf("API key call recorded as %+v, want key %s", got, keyID)
		}
	})
	t.Run("assistant", func(t *testing.T) {
		action := e.scalar(t, `INSERT INTO assistant_pending_actions (tenant_id, user_id, tool, args, expires_at)
			VALUES ($1,$2,'create_client','{"firstName":"Ina","lastName":"Assistent","careLevel":2,"city":"Neuss"}', now() + interval '5 minutes')
			RETURNING id::text`, fx.ID, officeUser)
		e.expect(t, 200, "POST", "/api/v1/assistant/confirm", office, map[string]string{"id": action})
		if got := e.newestChange(t, fx.ID, "client"); got.Channel != "assistant" || got.Actor != officeUser {
			t.Fatalf("confirmed assistant action recorded as %+v", got)
		}
	})
	t.Run("public", func(t *testing.T) {
		link := e.addLink(t, fx.ID, "client@"+fx.Slug+".test", "reset", "1 hour")
		e.expect(t, 204, "POST", "/api/v1/auth/set-password", "", map[string]string{"token": link, "password": "Passwort-12345"})
		clientUser := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='client'`, fx.ID)
		got := e.newestChange(t, fx.ID, "user")
		if got.Channel != "public" || got.Actor != clientUser {
			t.Fatalf("password link recorded as %+v", got)
		}
	})
	t.Run("system", func(t *testing.T) {
		e.exec(t, `UPDATE clients SET notes='von Hand' WHERE id=$1`, fx.ClientID)
		if got := e.newestChange(t, fx.ID, "client"); got.Channel != "system" || got.Actor != "" || got.RequestID != "" {
			t.Fatalf("change without request context recorded as %+v", got)
		}
	})
}

func TestBusinessEventsNameChannelAndRequest(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"], map[string]any{"insuranceNumber": "K987654321"})
	got := e.scalar(t, `SELECT channel || '|' || (request_id IS NOT NULL)::text FROM audit_log
		WHERE tenant_id=$1 AND action='update' AND entity='client'`, fx.ID)
	if got != "app|true" {
		t.Fatalf("audit_log row carries %q, want the request's channel and id", got)
	}
}

// A request whose business event cannot be written must fail as a whole instead
// of answering 200 and silently losing both.
func TestFailedAuditWriteAbortsTheRequest(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	officeUser := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office'`, fx.ID)
	s := New(config.Config{JWTSecret: testSecret, TokenTTLHours: 1}, e.app)

	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			claims := callerAs("office", auth.Claims{UserID: officeUser, TenantID: fx.ID})
			next.ServeHTTP(w, req.WithContext(context.WithValue(req.Context(), claimsKey, claims)))
		})
	})
	r.Use(s.tenantTx)
	r.Post("/changed", func(w http.ResponseWriter, req *http.Request) {
		if _, err := s.q(req).Exec(req.Context(), `UPDATE clients SET phone='0211 1' WHERE id=$1`, fx.ClientID); err != nil {
			t.Error(err)
		}
		s.audit(req, "update", "client", "not-a-uuid", nil, nil)
		writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
	})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("POST", "/changed", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500: %s", rec.Code, rec.Body)
	}
	if got := e.scalar(t, `SELECT phone FROM clients WHERE id=$1`, fx.ClientID); got != "" {
		t.Fatalf("the change survived its failed audit entry: phone %q", got)
	}
}

// A request that changes a visit and then answers with an error status leaves no
// change and no history entry behind.
func TestErrorAnswerRollsBackTheChangeAndItsHistory(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	officeUser := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office'`, fx.ID)
	visit := e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, price_cents)
		VALUES ($1,$2,$3,$4, now() + interval '1 day', now() + interval '1 day 1 hour', 100) RETURNING id::text`,
		fx.ID, fx.ClientID, fx.EmployeeID, fx.ServiceID)
	s := New(config.Config{JWTSecret: testSecret, TokenTTLHours: 1}, e.app)

	for _, tc := range []struct {
		name   string
		status int
	}{{"client error", http.StatusConflict}, {"server error", http.StatusInternalServerError}, {"success", http.StatusOK}} {
		t.Run(tc.name, func(t *testing.T) {
			e.exec(t, `UPDATE visits SET notes='' WHERE id=$1`, visit)
			before := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE entity='visit' AND entity_id=$1`, visit)

			r := chi.NewRouter()
			r.Use(func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
					claims := callerAs("office", auth.Claims{UserID: officeUser, TenantID: fx.ID})
					next.ServeHTTP(w, req.WithContext(context.WithValue(req.Context(), claimsKey, claims)))
				})
			})
			r.Use(s.tenantTx)
			r.Post("/changed", func(w http.ResponseWriter, req *http.Request) {
				if _, err := s.q(req).Exec(req.Context(), `UPDATE visits SET notes='geändert' WHERE id=$1`, visit); err != nil {
					t.Error(err)
				}
				writeJSON(w, tc.status, map[string]string{"ok": "maybe"})
			})
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest("POST", "/changed", nil))
			if rec.Code != tc.status {
				t.Fatalf("status %d, want %d", rec.Code, tc.status)
			}

			kept := tc.status < http.StatusBadRequest
			notes := e.scalar(t, `SELECT notes FROM visits WHERE id=$1`, visit)
			after := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE entity='visit' AND entity_id=$1`, visit)
			// Resetting the notes above recorded one entry; the request records another only when it commits.
			wantEntries := before
			if kept {
				wantEntries = e.scalar(t, `SELECT ($1::int + 1)::text`, before)
			}
			if (notes == "geändert") != kept || after != wantEntries {
				t.Fatalf("notes %q and %s history entries after a %d answer (had %s); kept=%v", notes, after, tc.status, before, kept)
			}
		})
	}
}

// The request id of a change is a correlation key for the log, so a client may
// supply one but not choose its shape: anything long or outside a plain
// alphabet is replaced by an id the server makes up.
func TestChangeRecordsOnlyWellFormedClientRequestIDs(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	edits := 0
	put := func(id string) string {
		edits++ // an edit that changes nothing writes no history row
		req := httptest.NewRequest("PUT", "/api/v1/clients/"+fx.ClientID,
			strings.NewReader(fmt.Sprintf(`{"insuranceNumber":"K98765432%d"}`, edits)))
		req.Header.Set("Authorization", "Bearer "+office)
		req.Header.Set("Content-Type", "application/json")
		if id != "" {
			req.Header.Set("X-Request-Id", id)
		}
		rec := httptest.NewRecorder()
		e.handler.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("PUT client: %d %s", rec.Code, rec.Body)
		}
		return e.newestChange(t, fx.ID, "client").RequestID
	}

	if got := put("req-7.a_b:1"); got == "req-7.a_b:1" || got == "" {
		// ':' is outside the alphabet, so the id must have been replaced.
		t.Fatalf("id with a colon kept as %q", got)
	}
	if got := put("Client-Req_1.2"); got != "Client-Req_1.2" {
		t.Fatalf("well-formed id recorded as %q", got)
	}
	long := strings.Repeat("a", 64)
	if got := put(long); got != long {
		t.Fatalf("64 character id recorded as %q", got)
	}
	for name, bad := range map[string]string{
		"too long":    strings.Repeat("a", 65),
		"newline":     "abc\ndef",
		"log forging": "x\" level=ERROR msg=forged",
		"markup":      "<script>alert(1)</script>",
		"unicode":     "anfrage-\u00e4",
	} {
		got := put(bad)
		if got == bad || got == "" || len(got) > 128 {
			t.Errorf("%s: id %q recorded as %q, want a server generated id", name, bad, got)
		}
	}
}
