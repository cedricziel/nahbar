package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"matthias/api/internal/db"
	"matthias/api/internal/webhooks"
)

// dispatch runs the dispatcher the way the server's worker does: it turns the
// changes committed so far into deliveries.
func (e *itEnv) dispatch(t *testing.T) {
	t.Helper()
	if _, err := webhooks.NewDispatcher(e.app, 0).RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// deliveredTypes lists the event types of the subscription's deliveries.
func (e *itEnv) deliveredTypes(t *testing.T, token, webhookID string) []string {
	t.Helper()
	var types []string
	for _, item := range e.deliveries(t, token, webhookID, "") {
		types = append(types, item.(map[string]any)["eventType"].(string))
	}
	return types
}

// changeClient is an ordinary committed change that every fan-out test can use
// as its control: it must always produce exactly one client.updated.
func (e *itEnv) changeClient(t *testing.T, fx tenantFx, city string) {
	t.Helper()
	e.expect(t, http.StatusOK, "PUT", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"],
		map[string]any{"city": city})
}

func allEventTypes() []string {
	var types []string
	for _, et := range webhooks.Catalog() {
		types = append(types, et.Type)
	}
	return types
}

// Story: webhooks: Internes Ereignis
func TestWebhookFanOutSkipsInternalEvents(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	hook := e.createWebhook(t, office, "https://erp.example.org/hook", allEventTypes()...)["id"].(string)

	e.expect(t, http.StatusOK, "POST", "/api/v1/auth/password", fx.Tokens["client"],
		map[string]string{"currentPassword": testPassword, "newPassword": newPassword})
	if e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='user' AND op='update'`, fx.ID) == "0" ||
		e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action='change_password'`, fx.ID) != "1" {
		t.Fatal("the password change left no history, so the test proves nothing")
	}
	e.dispatch(t)
	if got := e.deliveredTypes(t, office, hook); len(got) != 0 {
		t.Fatalf("the password change produced %v", got)
	}

	e.changeClient(t, fx, "Neuss")
	e.dispatch(t)
	if got := e.deliveredTypes(t, office, hook); len(got) != 1 || got[0] != "client.updated" {
		t.Errorf("control change produced %v, want one client.updated", got)
	}
}

// Story: webhooks: Zurückgerollte Änderung
func TestWebhookFanOutSkipsRolledBackChanges(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	hook := e.createWebhook(t, office, "https://erp.example.org/hook", "client.updated", "invoice.paid")["id"].(string)

	ctx := context.Background()
	tx, err := e.app.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.WithActor(ctx, tx, db.Actor{TenantID: fx.ID, Channel: "system", Job: "Test"}); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE clients SET city='Rollback' WHERE tenant_id=$1 AND id=$2`, fx.ID, fx.ClientID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO audit_log (tenant_id, action, entity, entity_id) VALUES ($1,'pay','invoice',$2)`,
		fx.ID, fx.ClientID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}

	e.dispatch(t)
	if got := e.deliveredTypes(t, office, hook); len(got) != 0 {
		t.Fatalf("the rolled-back transaction produced %v", got)
	}

	e.changeClient(t, fx, "Neuss")
	e.dispatch(t)
	if got := e.deliveredTypes(t, office, hook); len(got) != 1 {
		t.Errorf("control change produced %v, want exactly one", got)
	}
}

// Story: webhooks: Nicht abonnierter Typ
func TestWebhookFanOutSkipsUnsubscribedTypes(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	hook := e.createWebhook(t, office, "https://erp.example.org/hook", "visit.checked_in")["id"].(string)

	invoice := e.addInvoice(t, fx, fx.EmployeeID, "issued", 5000)
	e.expect(t, http.StatusOK, "POST", "/api/v1/invoices/"+invoice+"/pay", office, nil)
	if e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action='pay' AND entity='invoice'`, fx.ID) != "1" {
		t.Fatal("the payment left no business event, so the test proves nothing")
	}
	e.dispatch(t)
	if got := e.deliveredTypes(t, office, hook); len(got) != 0 {
		t.Fatalf("the payment produced %v", got)
	}

	visit := e.plannedVisit(t, fx, fx.ClientID, "2026-12-01T06:00:00Z")
	e.expect(t, http.StatusOK, "POST", "/api/v1/visits/"+visit+"/checkin", fx.Tokens["field"], nil)
	e.dispatch(t)
	if got := e.deliveredTypes(t, office, hook); len(got) != 1 || got[0] != "visit.checked_in" {
		t.Errorf("control check-in produced %v", got)
	}
}

// Story: webhooks: Pausiertes Abonnement
func TestWebhookFanOutSkipsEventsOfAPausedSubscriptionAfterResume(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	hook := e.createWebhook(t, office, "https://erp.example.org/hook", "client.updated")["id"].(string)
	patch := func(active bool) {
		e.expect(t, http.StatusOK, "PATCH", "/api/v1/webhooks/"+hook, office, map[string]any{"active": active})
	}

	patch(false)
	e.changeClient(t, fx, "Pausiert")
	patch(true)
	// The change happened during the pause, but nothing had dispatched it yet:
	// resuming must not make it count.
	e.dispatch(t)
	if got := e.deliveredTypes(t, office, hook); len(got) != 0 {
		t.Fatalf("the change made during the pause produced %v", got)
	}

	e.changeClient(t, fx, "Fortgesetzt")
	e.dispatch(t)
	if got := e.deliveredTypes(t, office, hook); len(got) != 1 {
		t.Errorf("the change after the resume produced %v, want one", got)
	}
}

// A dispatcher that dies after queueing but before the cursor moves repeats its
// window; the receiver must not get the event twice.
func TestWebhookFanOutQueuesAnEventOnceWhenAWindowRepeats(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	hook := e.createWebhook(t, office, "https://erp.example.org/hook", "client.updated")["id"].(string)

	cursor := e.scalar(t, `SELECT next_tx::text FROM webhook_dispatch_cursor`)
	e.changeClient(t, fx, "Neuss")
	e.dispatch(t)
	e.exec(t, `UPDATE webhook_dispatch_cursor SET next_tx=$1::text::xid8`, cursor)
	e.dispatch(t)

	if got := e.deliveredTypes(t, office, hook); len(got) != 1 {
		t.Errorf("the repeated window produced %v, want one delivery", got)
	}
}

// fanOut runs both workers of the server: the dispatcher turns the changes
// committed so far into deliveries and the engine sends them to the receiver.
func (e *itEnv) fanOut(t *testing.T, rcv *hookReceiver, tenantID string) {
	t.Helper()
	e.dispatch(t)
	if _, err := e.engineFor(rcv).RunTenant(context.Background(), tenantID); err != nil {
		t.Fatalf("engine: %v", err)
	}
}

// validSignature checks the Standard Webhooks signature of a received request.
func validSignature(secret string, r receivedHook) bool {
	key, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, "whsec_"))
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(r.header.Get("webhook-id") + "." + r.header.Get("webhook-timestamp") + "." + r.body))
	return r.header.Get("webhook-signature") == "v1,"+base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// Story: webhooks: Zustellung
func TestWebhookFanOutDeliversACheckInSignedWithoutCoordinates(t *testing.T) {
	e := newWebhookEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	rcv := newHookReceiver(t, 200)
	created := e.createWebhook(t, office, rcv.URL, "visit.checked_in")
	hook, secret := created["id"].(string), created["secret"].(string)

	visit := e.plannedVisit(t, fx, fx.ClientID, "2026-12-01T06:00:00Z")
	e.expect(t, http.StatusOK, "POST", "/api/v1/visits/"+visit+"/checkin", fx.Tokens["field"],
		map[string]any{"lat": 51.2277, "lng": 6.7735, "accuracy": 12})
	e.fanOut(t, rcv, fx.ID)

	got := rcv.requests()
	if len(got) != 1 {
		t.Fatalf("the receiver got %d requests, want 1", len(got))
	}
	if !validSignature(secret, got[0]) {
		t.Errorf("signature %q is not valid for the body", got[0].header.Get("webhook-signature"))
	}
	for _, location := range []string{"start_lat", "start_lng", "start_accuracy", "51.2277", "6.7735"} {
		if strings.Contains(got[0].body, location) {
			t.Errorf("the payload carries location data (%s): %s", location, got[0].body)
		}
	}
	var event struct {
		Type string `json:"type"`
		Data struct {
			ID, Entity, EntityID string
			Seq                  int64
			Actor                struct{ UserID string }
			Object               map[string]any
		}
	}
	if err := json.Unmarshal([]byte(got[0].body), &event); err != nil {
		t.Fatal(err)
	}
	fieldUser := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='field'`, fx.ID)
	if event.Type != "visit.checked_in" || event.Data.Entity != "visit" || event.Data.EntityID != visit ||
		event.Data.Object["status"] != "in_progress" || event.Data.Seq == 0 || event.Data.Actor.UserID != fieldUser ||
		event.Data.ID != got[0].header.Get("webhook-id") {
		t.Errorf("event %s", got[0].body)
	}
	if items := e.deliveries(t, office, hook, ""); len(items) != 1 || items[0].(map[string]any)["status"] != "succeeded" {
		t.Errorf("log %v", items)
	}
}

// Story: webhooks: Späte Transaktion
func TestWebhookFanOutDeliversATransactionThatEndsLate(t *testing.T) {
	e := newWebhookEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	rcv := newHookReceiver(t, 200)
	hook := e.createWebhook(t, office, rcv.URL, "client.updated", "payer.updated")["id"].(string)

	ctx := context.Background()
	slow, err := e.app.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = slow.Rollback(ctx) })
	if err := db.WithActor(ctx, slow, db.Actor{TenantID: fx.ID, Channel: "system", Job: "Test"}); err != nil {
		t.Fatal(err)
	}
	if _, err := slow.Exec(ctx, `UPDATE clients SET city='Spät' WHERE tenant_id=$1 AND id=$2`, fx.ID, fx.ClientID); err != nil {
		t.Fatal(err)
	}
	// A transaction with a larger number ends first and is dispatched meanwhile.
	e.exec(t, `UPDATE payers SET name='Schnell' WHERE id=$1`, fx.PayerID)
	e.fanOut(t, rcv, fx.ID)
	if err := slow.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	e.fanOut(t, rcv, fx.ID)

	if e.scalar(t, `SELECT ((SELECT max(seq) FROM entity_changes WHERE tenant_id=$1 AND entity='client' AND op='update') <
		(SELECT max(seq) FROM entity_changes WHERE tenant_id=$1 AND entity='payer' AND op='update'))::text`, fx.ID) != "true" {
		t.Fatal("the late transaction does not hold the smaller number, so the test proves nothing")
	}
	got := e.deliveredTypes(t, office, hook)
	slices.Sort(got)
	if !slices.Equal(got, []string{"client.updated", "payer.updated"}) {
		t.Fatalf("deliveries %v, want one of each", got)
	}
	if n := len(rcv.requests()); n != 2 {
		t.Errorf("the receiver got %d requests, want 2", n)
	}
}
