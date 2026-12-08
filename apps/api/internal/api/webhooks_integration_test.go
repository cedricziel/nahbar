package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"matthias/api/internal/config"
	"matthias/api/internal/webhooks"
)

// hookReceiver is the system of a tenant: it answers with the next status of
// its script (the last one repeats) and keeps what it receives.
type hookReceiver struct {
	*httptest.Server
	mu     sync.Mutex
	script []int
	seen   []receivedHook
}

type receivedHook struct {
	header http.Header
	body   string
}

func newHookReceiver(t *testing.T, script ...int) *hookReceiver {
	t.Helper()
	h := &hookReceiver{script: script}
	h.Server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		h.mu.Lock()
		i := len(h.seen)
		h.seen = append(h.seen, receivedHook{r.Header.Clone(), string(body)})
		code := h.script[min(i, len(h.script)-1)]
		h.mu.Unlock()
		w.WriteHeader(code)
	}))
	t.Cleanup(h.Close)
	return h
}

func (h *hookReceiver) requests() []receivedHook {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]receivedHook(nil), h.seen...)
}

// newWebhookEnv is an environment whose server accepts the receiver's loopback
// address; newEnv keeps the production rules.
func newWebhookEnv(t *testing.T) *itEnv {
	return newEnvWith(t, func(c *config.Config) { c.WebhookAllowPrivateTargets = true })
}

// engineFor returns the delivery engine as the server process would run it,
// trusting the receiver's certificate.
func (e *itEnv) engineFor(h *hookReceiver) *webhooks.Engine {
	pool := x509.NewCertPool()
	pool.AddCert(h.Certificate())
	return webhooks.NewEngine(e.app, webhooks.Options{AllowPrivateTargets: true, TLSConfig: &tls.Config{RootCAs: pool}})
}

func (e *itEnv) createWebhook(t *testing.T, token, target string, types ...string) map[string]any {
	t.Helper()
	return e.expect(t, http.StatusCreated, "POST", "/api/v1/webhooks", token,
		map[string]any{"url": target, "eventTypes": types})
}

func (e *itEnv) deliveries(t *testing.T, token, webhookID, query string) []any {
	t.Helper()
	out := e.expect(t, http.StatusOK, "GET", "/api/v1/webhooks/"+webhookID+"/deliveries"+query, token, nil)
	return out["items"].([]any)
}

// Story: webhooks: Abonnement anlegen
func TestWebhookLifecycle(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	created := e.createWebhook(t, office, "https://erp.example.org/hook", "invoice.issued", "invoice.paid", "invoice.issued")
	id := created["id"].(string)
	secret, _ := created["secret"].(string)
	if !strings.HasPrefix(secret, "whsec_") {
		t.Fatalf("create answered without a secret: %v", created)
	}
	if created["active"] != true || created["consecutiveFailures"] != float64(0) {
		t.Errorf("created %v", created)
	}
	if types := created["eventTypes"].([]any); len(types) != 2 {
		t.Errorf("eventTypes %v, want the duplicate dropped", types)
	}

	got := e.expect(t, 200, "GET", "/api/v1/webhooks/"+id, office, nil)
	if _, has := got["secret"]; has {
		t.Error("GET reveals the secret")
	}
	list := e.expect(t, 200, "GET", "/api/v1/webhooks", office, nil)
	if list["total"] != float64(1) || strings.Contains(mustJSON(t, list), "whsec_") {
		t.Errorf("list %v", list)
	}

	patched := e.expect(t, 200, "PATCH", "/api/v1/webhooks/"+id, office,
		map[string]any{"url": "https://erp.example.org/other", "eventTypes": []string{"visit.checked_in"}, "active": false})
	if patched["url"] != "https://erp.example.org/other" || patched["active"] != false || len(patched["eventTypes"].([]any)) != 1 {
		t.Errorf("patched %v", patched)
	}
	if _, has := patched["secret"]; has {
		t.Error("PATCH reveals the secret")
	}

	rotated := e.expect(t, 200, "POST", "/api/v1/webhooks/"+id+"/rotate-secret", office, nil)
	if next, _ := rotated["secret"].(string); !strings.HasPrefix(next, "whsec_") || next == secret {
		t.Errorf("rotate answered %v", rotated)
	}

	e.expect(t, http.StatusNoContent, "DELETE", "/api/v1/webhooks/"+id, office, nil)
	e.expect(t, http.StatusNotFound, "GET", "/api/v1/webhooks/"+id, office, nil)
}

// Story: webhooks: Unsichere oder interne URL
func TestWebhookValidation(t *testing.T) {
	e := newEnv(t)
	office := e.newTenant(t).Tokens["office"]
	bad := map[string]map[string]any{
		"http url":          {"url": "http://erp.example.org/hook", "eventTypes": []string{"invoice.issued"}},
		"private address":   {"url": "https://10.0.0.5/hook", "eventTypes": []string{"invoice.issued"}},
		"localhost":         {"url": "https://localhost/hook", "eventTypes": []string{"invoice.issued"}},
		"localhost domain":  {"url": "https://app.localhost/hook", "eventTypes": []string{"invoice.issued"}},
		"internal domain":   {"url": "https://db.internal/hook", "eventTypes": []string{"invoice.issued"}},
		"loopback":          {"url": "https://127.0.0.1/hook", "eventTypes": []string{"invoice.issued"}},
		"link-local":        {"url": "https://169.254.169.254/latest", "eventTypes": []string{"invoice.issued"}},
		"no url":            {"eventTypes": []string{"invoice.issued"}},
		"no event types":    {"url": "https://erp.example.org/hook", "eventTypes": []string{}},
		"unknown type":      {"url": "https://erp.example.org/hook", "eventTypes": []string{"invoice.exploded"}},
		"internal type":     {"url": "https://erp.example.org/hook", "eventTypes": []string{"user.created"}},
		"the test event":    {"url": "https://erp.example.org/hook", "eventTypes": []string{"webhook.test"}},
		"credentials":       {"url": "https://user:pw@erp.example.org/hook", "eventTypes": []string{"invoice.issued"}},
		"unknown field":     {"url": "https://erp.example.org/hook", "eventTypes": []string{"invoice.issued"}, "secret": "whsec_mine"},
		"wrong event shape": {"url": "https://erp.example.org/hook", "eventTypes": "invoice.issued"},
	}
	for name, body := range bad {
		if status, out := e.call(t, "POST", "/api/v1/webhooks", office, body); status != http.StatusUnprocessableEntity && status != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 422 or 400: %v", name, status, out)
		}
	}
	id := e.createWebhook(t, office, "https://erp.example.org/hook", "invoice.issued")["id"].(string)
	for name, body := range map[string]map[string]any{
		"patch to http":      {"url": "http://erp.example.org/hook"},
		"patch to localhost": {"url": "https://localhost/hook"},
		"patch to internal":  {"url": "https://printer.internal/hook"},
		"patch to nothing":   {"eventTypes": []string{}},
		"patch unknown type": {"eventTypes": []string{"nope"}},
	} {
		if status, out := e.call(t, "PATCH", "/api/v1/webhooks/"+id, office, body); status != http.StatusUnprocessableEntity {
			t.Errorf("%s: status %d, want 422: %v", name, status, out)
		}
	}
}

// Story: webhooks: Katalog abrufen
func TestWebhookEventTypes(t *testing.T) {
	e := newEnv(t)
	out := e.expect(t, 200, "GET", "/api/v1/webhooks/event-types", e.newTenant(t).Tokens["office"], nil)
	items := out["items"].([]any)
	if len(items) != len(webhooks.Catalog()) {
		t.Fatalf("%d types, want %d", len(items), len(webhooks.Catalog()))
	}
	seen := map[string]string{}
	for _, it := range items {
		m := it.(map[string]any)
		seen[m["type"].(string)] = m["description"].(string)
	}
	if seen["invoice.issued"] == "" {
		t.Error("invoice.issued is missing or has no description")
	}
	for name, description := range seen {
		if description == "" {
			t.Errorf("%s has no description", name)
		}
	}
	for name := range seen {
		if strings.HasPrefix(name, "user.") || strings.HasPrefix(name, "api_key.") {
			t.Errorf("catalog exposes %s", name)
		}
	}
}

// Story: webhooks: Unberechtigte Rolle
func TestWebhookRolesOtherThanOfficeAreRefused(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	id := e.createWebhook(t, fx.Tokens["office"], "https://erp.example.org/hook", "invoice.issued")["id"].(string)
	calls := []struct{ method, path string }{
		{"GET", "/api/v1/webhooks"}, {"POST", "/api/v1/webhooks"}, {"GET", "/api/v1/webhooks/event-types"},
		{"GET", "/api/v1/webhooks/" + id}, {"PATCH", "/api/v1/webhooks/" + id}, {"DELETE", "/api/v1/webhooks/" + id},
		{"POST", "/api/v1/webhooks/" + id + "/rotate-secret"}, {"POST", "/api/v1/webhooks/" + id + "/test"},
		{"GET", "/api/v1/webhooks/" + id + "/deliveries"},
	}
	for _, role := range []string{"pdl", "teamlead", "field", "client"} {
		for _, c := range calls {
			if status, _ := e.call(t, c.method, c.path, fx.Tokens[role], map[string]any{}); status != http.StatusForbidden {
				t.Errorf("%s %s as %s: status %d, want 403", c.method, c.path, role, status)
			}
		}
	}
	if e.scalar(t, `SELECT count(*)::text FROM webhook_subscriptions WHERE tenant_id=$1`, fx.ID) != "1" {
		t.Error("a refused call changed the subscriptions")
	}
}

// Story: webhooks: Anderer Mandant
func TestWebhookOfAnotherTenantDoesNotExist(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	id := e.createWebhook(t, b.Tokens["office"], "https://erp.example.org/hook", "invoice.issued")["id"].(string)
	delivery := e.expect(t, http.StatusAccepted, "POST", "/api/v1/webhooks/"+id+"/test", b.Tokens["office"], nil)["id"].(string)

	calls := []struct{ method, path string }{
		{"GET", "/api/v1/webhooks/" + id}, {"PATCH", "/api/v1/webhooks/" + id}, {"DELETE", "/api/v1/webhooks/" + id},
		{"POST", "/api/v1/webhooks/" + id + "/rotate-secret"}, {"POST", "/api/v1/webhooks/" + id + "/test"},
		{"GET", "/api/v1/webhooks/" + id + "/deliveries"},
		{"POST", "/api/v1/webhooks/" + id + "/deliveries/" + delivery + "/retry"},
		{"GET", "/api/v1/webhooks/not-a-uuid"},
	}
	for _, c := range calls {
		body := map[string]any{"active": false}
		if status, _ := e.call(t, c.method, c.path, a.Tokens["office"], body); status != http.StatusNotFound {
			t.Errorf("%s %s: status %d, want 404", c.method, c.path, status)
		}
	}
	if list := e.expect(t, 200, "GET", "/api/v1/webhooks", a.Tokens["office"], nil); list["total"] != float64(0) {
		t.Errorf("tenant A sees %v", list)
	}
	if got := e.expect(t, 200, "GET", "/api/v1/webhooks/"+id, b.Tokens["office"], nil); got["active"] != true {
		t.Errorf("tenant B's webhook changed: %v", got)
	}
	// The delivery of tenant B is no delivery of A's webhook either.
	own := e.createWebhook(t, a.Tokens["office"], "https://erp.example.org/a", "invoice.issued")["id"].(string)
	e.expect(t, http.StatusNotFound, "POST", "/api/v1/webhooks/"+own+"/deliveries/"+delivery+"/retry", a.Tokens["office"], nil)
}

func TestWebhookChangesAreAuditedWithoutTheSecret(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	created := e.createWebhook(t, office, "https://erp.example.org/hook", "invoice.issued")
	id := created["id"].(string)
	rotated := e.expect(t, 200, "POST", "/api/v1/webhooks/"+id+"/rotate-secret", office, nil)
	e.expect(t, 200, "PATCH", "/api/v1/webhooks/"+id, office, map[string]any{"active": false})
	e.expect(t, http.StatusNoContent, "DELETE", "/api/v1/webhooks/"+id, office, nil)

	rows := e.scalar(t, `SELECT string_agg(action, ',' ORDER BY created_at, action) FROM audit_log
		WHERE tenant_id=$1 AND entity='webhook_subscription' AND entity_id=$2`, fx.ID, id)
	for _, action := range []string{"create", "rotate_secret", "update", "delete"} {
		if !strings.Contains(rows, action) {
			t.Errorf("audit trail %q lacks %s", rows, action)
		}
	}
	dump := e.scalar(t, `SELECT COALESCE(string_agg(COALESCE(before::text,'') || COALESCE(after::text,''), ''), '') FROM audit_log WHERE tenant_id=$1`, fx.ID)
	for _, secret := range []string{created["secret"].(string), rotated["secret"].(string)} {
		if strings.Contains(dump, secret) || strings.Contains(dump, "whsec_") {
			t.Error("the audit trail contains a webhook secret")
		}
	}
}

// Story: webhooks: Testereignis
func TestWebhookTestEventIsDeliveredSigned(t *testing.T) {
	e := newWebhookEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	rcv := newHookReceiver(t, 200)
	created := e.createWebhook(t, office, rcv.URL+"/hook", "invoice.issued")
	id, secret := created["id"].(string), created["secret"].(string)

	queued := e.expect(t, http.StatusAccepted, "POST", "/api/v1/webhooks/"+id+"/test", office, nil)
	if queued["status"] != "pending" || queued["eventType"] != "webhook.test" {
		t.Fatalf("queued %v", queued)
	}
	if n, err := e.engineFor(rcv).RunTenant(context.Background(), fx.ID); err != nil || n != 1 {
		t.Fatalf("RunTenant = %d, %v", n, err)
	}

	got := rcv.requests()
	if len(got) != 1 {
		t.Fatalf("%d requests, want 1", len(got))
	}
	h := got[0].header
	key, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, "whsec_"))
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(h.Get("webhook-id") + "." + h.Get("webhook-timestamp") + "." + got[0].body))
	if want := "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil)); h.Get("webhook-signature") != want {
		t.Errorf("signature %q, want %q", h.Get("webhook-signature"), want)
	}
	if !strings.Contains(got[0].body, `"type":"webhook.test"`) {
		t.Errorf("body %s", got[0].body)
	}

	items := e.deliveries(t, office, id, "")
	d := items[0].(map[string]any)
	if len(items) != 1 || d["status"] != "succeeded" || d["attempts"] != float64(1) || d["lastStatusCode"] != float64(200) {
		t.Errorf("log %v", items)
	}
}

// Story: webhooks: Empfänger vorübergehend nicht erreichbar
func TestWebhookDeliveryRecoversAfterTwoFailures(t *testing.T) {
	e := newWebhookEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	rcv := newHookReceiver(t, 503, 503, 200)
	id := e.createWebhook(t, office, rcv.URL, "invoice.issued")["id"].(string)
	e.expect(t, http.StatusAccepted, "POST", "/api/v1/webhooks/"+id+"/test", office, nil)
	engine := e.engineFor(rcv)

	for attempt := 1; attempt <= 3; attempt++ {
		if n, err := engine.RunTenant(context.Background(), fx.ID); err != nil || n != 1 {
			t.Fatalf("attempt %d: %d, %v", attempt, n, err)
		}
		d := e.deliveries(t, office, id, "")[0].(map[string]any)
		if attempt < 3 && d["status"] != "pending" {
			t.Fatalf("attempt %d: %v", attempt, d)
		}
		e.exec(t, `UPDATE webhook_deliveries SET next_attempt_at=now() WHERE tenant_id=$1 AND status='pending'`, fx.ID)
	}
	d := e.deliveries(t, office, id, "")[0].(map[string]any)
	if d["status"] != "succeeded" || d["attempts"] != float64(3) {
		t.Errorf("after 503, 503, 200: %v", d)
	}
	if got := e.expect(t, 200, "GET", "/api/v1/webhooks/"+id, office, nil); got["consecutiveFailures"] != float64(0) {
		t.Errorf("subscription %v", got)
	}
}

// Story: webhooks: Erneut senden
func TestWebhookRetryResendsAFailedDelivery(t *testing.T) {
	e := newWebhookEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	rcv := newHookReceiver(t, 500, 200)
	id := e.createWebhook(t, office, rcv.URL, "invoice.issued")["id"].(string)
	delivery := e.expect(t, http.StatusAccepted, "POST", "/api/v1/webhooks/"+id+"/test", office, nil)["id"].(string)
	e.expect(t, http.StatusConflict, "POST", "/api/v1/webhooks/"+id+"/deliveries/"+delivery+"/retry", office, nil)

	e.exec(t, `UPDATE webhook_deliveries SET attempts=$2 WHERE id=$1`, delivery, webhooks.MaxAttempts-1)
	engine := e.engineFor(rcv)
	if _, err := engine.RunTenant(context.Background(), fx.ID); err != nil {
		t.Fatal(err)
	}
	if d := e.deliveries(t, office, id, "?status=failed"); len(d) != 1 {
		t.Fatalf("failed deliveries %v", d)
	}

	retried := e.expect(t, 200, "POST", "/api/v1/webhooks/"+id+"/deliveries/"+delivery+"/retry", office, nil)
	if retried["status"] != "pending" || retried["attempts"] != float64(0) {
		t.Fatalf("retried %v", retried)
	}
	if _, err := engine.RunTenant(context.Background(), fx.ID); err != nil {
		t.Fatal(err)
	}
	if d := e.deliveries(t, office, id, "?status=succeeded"); len(d) != 1 {
		t.Fatalf("succeeded deliveries %v", d)
	}
	seen := rcv.requests()
	if len(seen) != 2 || seen[0].header.Get("webhook-id") != seen[1].header.Get("webhook-id") {
		t.Errorf("the resend changed the webhook-id: %v", seen)
	}
}

func TestWebhookPausesAfter50FailedDeliveriesAndResumes(t *testing.T) {
	e := newWebhookEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	rcv := newHookReceiver(t, 500)
	id := e.createWebhook(t, office, rcv.URL, "invoice.issued")["id"].(string)
	e.exec(t, `UPDATE webhook_subscriptions SET consecutive_failures=$2 WHERE id=$1`, id, webhooks.FailureLimit-1)
	e.expect(t, http.StatusAccepted, "POST", "/api/v1/webhooks/"+id+"/test", office, nil)
	e.exec(t, `UPDATE webhook_deliveries SET attempts=$1 WHERE tenant_id=$2`, webhooks.MaxAttempts-1, fx.ID)

	if _, err := e.engineFor(rcv).RunTenant(context.Background(), fx.ID); err != nil {
		t.Fatal(err)
	}
	got := e.expect(t, 200, "GET", "/api/v1/webhooks/"+id, office, nil)
	if got["active"] != false || got["consecutiveFailures"] != float64(webhooks.FailureLimit) {
		t.Fatalf("subscription %v, want paused after 50 failures", got)
	}
	resumed := e.expect(t, 200, "PATCH", "/api/v1/webhooks/"+id, office, map[string]any{"active": true})
	if resumed["active"] != true || resumed["consecutiveFailures"] != float64(0) {
		t.Errorf("resumed %v, want the counter reset", resumed)
	}
}

func TestWebhookDeliveriesListFiltersAndLimits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.createWebhook(t, office, "https://erp.example.org/hook", "invoice.issued")["id"].(string)
	for i := 0; i < 3; i++ {
		e.expect(t, http.StatusAccepted, "POST", "/api/v1/webhooks/"+id+"/test", office, nil)
	}
	e.exec(t, `UPDATE webhook_deliveries SET status='failed' WHERE id=(SELECT id FROM webhook_deliveries WHERE tenant_id=$1 LIMIT 1)`, fx.ID)

	out := e.expect(t, 200, "GET", "/api/v1/webhooks/"+id+"/deliveries?limit=2", office, nil)
	if len(out["items"].([]any)) != 2 || out["total"] != float64(3) {
		t.Errorf("limit: %v", out)
	}
	if d := e.deliveries(t, office, id, "?status=failed"); len(d) != 1 {
		t.Errorf("status filter: %v", d)
	}
	if status, _ := e.call(t, "GET", "/api/v1/webhooks/"+id+"/deliveries?status=weird", office, nil); status != http.StatusUnprocessableEntity {
		t.Errorf("unknown status: %d, want 422", status)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestWebhookTestAndRetryAreRefusedWhilePaused(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.createWebhook(t, office, "https://erp.example.org/hook", "invoice.issued")["id"].(string)
	delivery := e.expect(t, http.StatusAccepted, "POST", "/api/v1/webhooks/"+id+"/test", office, nil)["id"].(string)
	e.exec(t, `UPDATE webhook_deliveries SET status='failed' WHERE id=$1`, delivery)
	e.expect(t, 200, "PATCH", "/api/v1/webhooks/"+id, office, map[string]any{"active": false})

	e.expect(t, http.StatusConflict, "POST", "/api/v1/webhooks/"+id+"/test", office, nil)
	e.expect(t, http.StatusConflict, "POST", "/api/v1/webhooks/"+id+"/deliveries/"+delivery+"/retry", office, nil)
	if got := e.scalar(t, `SELECT count(*)::text FROM webhook_deliveries WHERE subscription_id=$1`, id); got != "1" {
		t.Errorf("%s deliveries, want the refused test event not to be queued", got)
	}

	e.expect(t, 200, "PATCH", "/api/v1/webhooks/"+id, office, map[string]any{"active": true})
	e.expect(t, http.StatusAccepted, "POST", "/api/v1/webhooks/"+id+"/test", office, nil)
	e.expect(t, 200, "POST", "/api/v1/webhooks/"+id+"/deliveries/"+delivery+"/retry", office, nil)
}

// A PATCH that does not mention "active" must not undo a pause that happens
// between its read and its write, such as the automatic one after 50 failures.
func TestWebhookPatchKeepsAPauseThatHappensWhileItRuns(t *testing.T) {
	e := newEnv(t)
	office := e.newTenant(t).Tokens["office"]
	id := e.createWebhook(t, office, "https://erp.example.org/hook", "invoice.issued")["id"].(string)

	// The pause holds the row lock, so the PATCH can read the row but has to
	// wait to write it.
	pause, err := e.owner.Begin(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer pause.Rollback(context.Background())
	if _, err := pause.Exec(context.Background(),
		`UPDATE webhook_subscriptions SET active=false, consecutive_failures=$2 WHERE id=$1`, id, webhooks.FailureLimit); err != nil {
		t.Fatal(err)
	}
	type result struct {
		status int
		body   map[string]any
	}
	done := make(chan result)
	go func() {
		status, body := e.call(t, "PATCH", "/api/v1/webhooks/"+id, office, map[string]any{"url": "https://erp.example.org/other"})
		done <- result{status, body}
	}()
	time.Sleep(500 * time.Millisecond)
	if err := pause.Commit(context.Background()); err != nil {
		t.Fatal(err)
	}
	if res := <-done; res.status != http.StatusOK {
		t.Fatalf("PATCH answered %d: %v", res.status, res.body)
	}
	got := e.expect(t, 200, "GET", "/api/v1/webhooks/"+id, office, nil)
	if got["active"] != false || got["consecutiveFailures"] != float64(webhooks.FailureLimit) || got["url"] != "https://erp.example.org/other" {
		t.Errorf("subscription %v, want the url changed and the pause kept", got)
	}
}

func TestWebhookPausingByHandFailsThePendingDeliveries(t *testing.T) {
	e := newWebhookEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	rcv := newHookReceiver(t, 200)
	id := e.createWebhook(t, office, rcv.URL, "invoice.issued")["id"].(string)
	e.expect(t, http.StatusAccepted, "POST", "/api/v1/webhooks/"+id+"/test", office, nil)

	e.expect(t, 200, "PATCH", "/api/v1/webhooks/"+id, office, map[string]any{"active": false})
	d := e.deliveries(t, office, id, "")[0].(map[string]any)
	if d["status"] != "failed" || d["lastError"] != "Abonnement pausiert" {
		t.Fatalf("delivery %v, want failed with the pause as the reason", d)
	}
	if n, err := e.engineFor(rcv).RunTenant(context.Background(), fx.ID); err != nil || n != 0 || len(rcv.requests()) != 0 {
		t.Errorf("RunTenant = %d, %v with %d requests, want nothing sent", n, err, len(rcv.requests()))
	}

	e.expect(t, 200, "PATCH", "/api/v1/webhooks/"+id, office, map[string]any{"active": true})
	e.expect(t, 200, "POST", "/api/v1/webhooks/"+id+"/deliveries/"+d["id"].(string)+"/retry", office, nil)
	if _, err := e.engineFor(rcv).RunTenant(context.Background(), fx.ID); err != nil {
		t.Fatal(err)
	}
	if got := e.deliveries(t, office, id, "?status=succeeded"); len(got) != 1 {
		t.Errorf("succeeded deliveries %v, want the resend after the resume", got)
	}
}

func TestWebhookRotateAnswersWithTheUpdatedRow(t *testing.T) {
	e := newEnv(t)
	office := e.newTenant(t).Tokens["office"]
	created := e.createWebhook(t, office, "https://erp.example.org/hook", "invoice.issued")
	id := created["id"].(string)

	rotated := e.expect(t, 200, "POST", "/api/v1/webhooks/"+id+"/rotate-secret", office, nil)
	got := e.expect(t, 200, "GET", "/api/v1/webhooks/"+id, office, nil)
	if rotated["updatedAt"] != got["updatedAt"] || rotated["updatedAt"] == created["updatedAt"] {
		t.Errorf("rotate answered updatedAt %v, GET shows %v, create had %v", rotated["updatedAt"], got["updatedAt"], created["updatedAt"])
	}
}
