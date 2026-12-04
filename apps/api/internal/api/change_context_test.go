package api

import (
	"context"
	"net/http"
	"net/http/httptest"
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
			claims := &auth.Claims{UserID: officeUser, TenantID: fx.ID, Role: "office"}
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
