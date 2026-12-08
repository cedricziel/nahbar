package api

import (
	"context"
	"net/http"
	"testing"

	"matthias/api/internal/db"
	"matthias/api/internal/webhooks"
)

// dispatch runs the dispatcher the way the server's worker does: it turns the
// changes committed so far into deliveries.
func (e *itEnv) dispatch(t *testing.T) {
	t.Helper()
	if _, err := webhooks.NewDispatcher(e.app).RunOnce(context.Background()); err != nil {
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
