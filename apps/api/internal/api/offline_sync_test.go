package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

const syncDay = "2030-06-10"

// keyed posts like the offline queue does: with an Idempotency-Key header.
func (e *itEnv) keyed(t *testing.T, path, token, key string, body any) (int, map[string]any, http.Header) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", path, bytes.NewReader(raw))
	req.Header.Set("Authorization", "Bearer "+token)
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out, rec.Header()
}

func (e *itEnv) invoice(t *testing.T, fx tenantFx, visitID string) {
	t.Helper()
	id := e.scalar(t, `INSERT INTO invoices (tenant_id, client_id, period_start, period_end, status)
		VALUES ($1,$2,'2030-06-01','2030-06-30','issued') RETURNING id::text`, fx.ID, fx.ClientID)
	e.exec(t, `UPDATE visits SET invoice_id=$2 WHERE id=$1`, visitID, id)
}

func (e *itEnv) auditCount(t *testing.T, action, visitID string) string {
	return e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE action=$1 AND entity_id=$2`, action, visitID)
}

func TestOfflineCheckInAndOutAreProcessedOncePerKey(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T06:00:00Z")
	in := "/api/v1/visits/" + visit + "/checkin"
	out := "/api/v1/visits/" + visit + "/checkout"
	field := fx.Tokens["field"]

	status, first, _ := e.keyed(t, in, field, "in-1", map[string]any{"timestamp": syncDay + "T06:05:00Z", "lat": 51.2, "lng": 6.8, "accuracy": 12})
	if status != 200 || first["status"] != "in_progress" {
		t.Fatalf("check-in: %d %v", status, first)
	}
	if got := e.scalar(t, `SELECT to_char(actual_start AT TIME ZONE 'UTC','HH24:MI') FROM visits WHERE id=$1`, visit); got != "06:05" {
		t.Fatalf("offline timestamp not kept: %s", got)
	}

	status, again, header := e.keyed(t, in, field, "in-1", map[string]any{"timestamp": syncDay + "T06:05:00Z"})
	if status != 200 || again["actualStart"] != first["actualStart"] || header.Get("Idempotent-Replayed") != "true" {
		t.Fatalf("duplicate check-in not replayed: %d %v %v", status, again, header)
	}
	if got := e.auditCount(t, "checkin", visit); got != "1" {
		t.Fatalf("check-in processed %s times", got)
	}

	body := map[string]any{"timestamp": syncDay + "T06:50:00Z", "notes": "Spaziergang", "signatureData": "data:image/png;base64,AAAA"}
	status, done, _ := e.keyed(t, out, field, "out-1", body)
	if status != 200 || done["status"] != "completed" {
		t.Fatalf("check-out: %d %v", status, done)
	}
	e.invoice(t, fx, visit)
	status, replay, _ := e.keyed(t, out, field, "out-1", body)
	if status != 200 || replay["status"] != "completed" || replay["notes"] != "Spaziergang" {
		t.Fatalf("a retry after invoicing must replay the original answer: %d %v", status, replay)
	}
	if got := e.auditCount(t, "checkout", visit); got != "1" {
		t.Fatalf("check-out processed %s times", got)
	}
}

func TestIdempotencyKeysAreScopedToUserAndRequest(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	v1 := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T06:00:00Z")
	v2 := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T09:00:00Z")

	if status, _, _ := e.keyed(t, "/api/v1/visits/"+v1+"/checkin", fx.Tokens["field"], "shared", map[string]any{}); status != 200 {
		t.Fatalf("status %d", status)
	}
	status, _, _ := e.keyed(t, "/api/v1/visits/"+v2+"/checkin", fx.Tokens["field"], "shared", map[string]any{})
	if status != http.StatusUnprocessableEntity {
		t.Fatalf("a key reused for another visit must be refused, got %d", status)
	}
	status, out, header := e.keyed(t, "/api/v1/visits/"+v2+"/checkin", fx.Tokens["office"], "shared", map[string]any{})
	if status != 200 || header.Get("Idempotent-Replayed") != "" || out["status"] != "in_progress" {
		t.Fatalf("another user's key must not collide: %d %v", status, out)
	}
	if status, _, _ := e.keyed(t, "/api/v1/visits/"+v2+"/checkout", fx.Tokens["office"], string(make([]byte, 200)), map[string]any{}); status != http.StatusBadRequest {
		t.Fatalf("oversized key: %d", status)
	}
}

func TestSimultaneousRetriesOfOneKeyRunTheHandlerOnce(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.plannedVisit(t, fx, fx.ClientID, syncDay+"T06:00:00Z")

	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if status, _, _ := e.keyed(t, "/api/v1/visits/"+visit+"/checkin", fx.Tokens["field"], "burst", map[string]any{}); status != 200 {
				t.Errorf("status %d", status)
			}
		})
	}
	wg.Wait()
	if got := e.auditCount(t, "checkin", visit); got != "1" {
		t.Fatalf("check-in processed %s times", got)
	}
}
