package api

import (
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"matthias/api/internal/webhooks"
)

// auditWebhook names webhook subscriptions in the audit trail.
const auditWebhook = "webhook_subscription"

// WebhookSubscription is a subscription as every response shows it: without
// the secret, which only create and rotate reveal.
type WebhookSubscription struct {
	ID                  string    `json:"id"`
	URL                 string    `json:"url"`
	EventTypes          []string  `json:"eventTypes"`
	Active              bool      `json:"active"`
	ConsecutiveFailures int       `json:"consecutiveFailures"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
}

// webhookWithSecret is the answer to create and rotate.
type webhookWithSecret struct {
	WebhookSubscription
	Secret string `json:"secret"`
}

// WebhookDelivery is one entry of a subscription's delivery log.
type WebhookDelivery struct {
	ID             string     `json:"id"`
	SubscriptionID string     `json:"subscriptionId"`
	EventType      string     `json:"eventType"`
	Status         string     `json:"status"`
	Attempts       int        `json:"attempts"`
	NextAttemptAt  *time.Time `json:"nextAttemptAt"`
	LastAttemptAt  *time.Time `json:"lastAttemptAt"`
	LastStatusCode *int       `json:"lastStatusCode"`
	LastResponse   string     `json:"lastResponse"`
	LastError      string     `json:"lastError"`
	CreatedAt      time.Time  `json:"createdAt"`
}

const webhookColumns = `id::text, url, event_types, active, consecutive_failures, created_at, updated_at`

const deliveryColumns = `id::text, subscription_id::text, event_type, status, attempts,
	CASE WHEN status='pending' THEN next_attempt_at END, last_attempt_at, last_status_code,
	COALESCE(last_response,''), COALESCE(last_error,''), created_at`

func scanWebhook(row pgx.Row) (WebhookSubscription, error) {
	var w WebhookSubscription
	err := row.Scan(&w.ID, &w.URL, &w.EventTypes, &w.Active, &w.ConsecutiveFailures, &w.CreatedAt, &w.UpdatedAt)
	return w, err
}

func scanDelivery(row pgx.Row) (WebhookDelivery, error) {
	var d WebhookDelivery
	err := row.Scan(&d.ID, &d.SubscriptionID, &d.EventType, &d.Status, &d.Attempts, &d.NextAttemptAt,
		&d.LastAttemptAt, &d.LastStatusCode, &d.LastResponse, &d.LastError, &d.CreatedAt)
	return d, err
}

func (s *Server) loadWebhook(r *http.Request, id string) (WebhookSubscription, error) {
	return scanWebhook(s.q(r).QueryRow(r.Context(), `SELECT `+webhookColumns+` FROM webhook_subscriptions
		WHERE tenant_id=$1 AND id=$2`, claimsFrom(r.Context()).TenantID, id))
}

// routeWebhook returns the subscription of the route when it belongs to the
// tenant and writes the refusal otherwise.
func (s *Server) routeWebhook(w http.ResponseWriter, r *http.Request) (WebhookSubscription, bool) {
	id := chi.URLParam(r, "id")
	if mustUUID(id) {
		if hook, err := s.loadWebhook(r, id); err == nil {
			return hook, true
		}
	}
	fail(w, http.StatusNotFound, "webhook not found")
	return WebhookSubscription{}, false
}

// refusePausedWebhook answers 409 for a paused subscription, whose deliveries
// would not be sent anyway.
func refusePausedWebhook(w http.ResponseWriter, hook WebhookSubscription) bool {
	if hook.Active {
		return false
	}
	fail(w, http.StatusConflict, "webhook is paused")
	return true
}

func (s *Server) webhookEventTypes(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": webhooks.Catalog()})
}

func (s *Server) listWebhooks(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q(r).Query(r.Context(), `SELECT `+webhookColumns+` FROM webhook_subscriptions
		WHERE tenant_id=$1 ORDER BY created_at, id`, claimsFrom(r.Context()).TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load webhooks")
		return
	}
	defer rows.Close()
	items := []WebhookSubscription{}
	for rows.Next() {
		hook, err := scanWebhook(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read webhook")
			return
		}
		items = append(items, hook)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) getWebhook(w http.ResponseWriter, r *http.Request) {
	if hook, ok := s.routeWebhook(w, r); ok {
		writeJSON(w, http.StatusOK, hook)
	}
}

// normalizeEventTypes checks the types against the catalog and drops duplicates.
func normalizeEventTypes(f fieldErrors, types []string) []string {
	out := make([]string, 0, len(types))
	for _, t := range types {
		if !webhooks.IsEventType(t) {
			f.add("eventTypes", "unknown_type")
		} else if !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		f.add("eventTypes", "required")
	}
	return out
}

func (s *Server) createWebhook(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL        string   `json:"url"`
		EventTypes []string `json:"eventTypes"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	f := fieldErrors{}
	target := strings.TrimSpace(req.URL)
	if webhooks.ValidateURL(target, s.cfg.WebhookAllowPrivateTargets) != nil {
		f.add("url", "invalid")
	}
	types := normalizeEventTypes(f, req.EventTypes)
	if len(f) > 0 {
		failValidation(w, f)
		return
	}
	c := claimsFrom(r.Context())
	secret := webhooks.NewSecret()
	hook, err := scanWebhook(s.q(r).QueryRow(r.Context(), `
		INSERT INTO webhook_subscriptions (tenant_id, url, event_types, secret, created_by)
		VALUES ($1,$2,$3,$4,$5) RETURNING `+webhookColumns,
		c.TenantID, target, types, secret, c.UserID))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create webhook")
		return
	}
	s.audit(r, "create", auditWebhook, hook.ID, nil, hook)
	writeJSON(w, http.StatusCreated, webhookWithSecret{hook, secret})
}

// updateWebhook changes the given fields and leaves the others to the
// database: the worker can pause the subscription meanwhile, and writing back
// a value read earlier would resume it. Pausing ends the pending deliveries;
// resuming clears the failure counter, so the subscription does not pause
// again at the next failure, and starts a new active period: events of the
// pause are not delivered, not even when they are dispatched after the resume.
func (s *Server) updateWebhook(w http.ResponseWriter, r *http.Request) {
	before, ok := s.routeWebhook(w, r)
	if !ok {
		return
	}
	var req struct {
		URL        *string   `json:"url"`
		EventTypes *[]string `json:"eventTypes"`
		Active     *bool     `json:"active"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	f := fieldErrors{}
	var target *string
	if req.URL != nil {
		trimmed := strings.TrimSpace(*req.URL)
		target = &trimmed
		if webhooks.ValidateURL(trimmed, s.cfg.WebhookAllowPrivateTargets) != nil {
			f.add("url", "invalid")
		}
	}
	var types []string
	if req.EventTypes != nil {
		types = normalizeEventTypes(f, *req.EventTypes)
	}
	if len(f) > 0 {
		failValidation(w, f)
		return
	}
	tenantID := claimsFrom(r.Context()).TenantID
	updated, err := scanWebhook(s.q(r).QueryRow(r.Context(), `
		UPDATE webhook_subscriptions
		SET url=COALESCE($3, url), event_types=COALESCE($4::text[], event_types),
		    consecutive_failures=CASE WHEN $5::boolean AND NOT active THEN 0 ELSE consecutive_failures END,
		    active_since=CASE WHEN $5::boolean AND NOT active THEN now() ELSE active_since END,
		    active=COALESCE($5, active), updated_at=now()
		WHERE tenant_id=$1 AND id=$2 RETURNING `+webhookColumns,
		tenantID, before.ID, target, types, req.Active))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not update webhook")
		return
	}
	if req.Active != nil && !*req.Active {
		if err := webhooks.FailPendingDeliveries(r.Context(), s.q(r), tenantID, before.ID, time.Now()); err != nil {
			fail(w, http.StatusInternalServerError, "could not update webhook")
			return
		}
	}
	s.audit(r, "update", auditWebhook, before.ID, before, updated)
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) deleteWebhook(w http.ResponseWriter, r *http.Request) {
	before, ok := s.routeWebhook(w, r)
	if !ok {
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `DELETE FROM webhook_subscriptions WHERE tenant_id=$1 AND id=$2`,
		claimsFrom(r.Context()).TenantID, before.ID); err != nil {
		fail(w, http.StatusInternalServerError, "could not delete webhook")
		return
	}
	s.audit(r, "delete", auditWebhook, before.ID, before, nil)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) rotateWebhookSecret(w http.ResponseWriter, r *http.Request) {
	hook, ok := s.routeWebhook(w, r)
	if !ok {
		return
	}
	secret := webhooks.NewSecret()
	hook, err := scanWebhook(s.q(r).QueryRow(r.Context(), `UPDATE webhook_subscriptions SET secret=$3, updated_at=now()
		WHERE tenant_id=$1 AND id=$2 RETURNING `+webhookColumns, claimsFrom(r.Context()).TenantID, hook.ID, secret))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not rotate secret")
		return
	}
	s.audit(r, "rotate_secret", auditWebhook, hook.ID, nil, nil)
	writeJSON(w, http.StatusOK, webhookWithSecret{hook, secret})
}

// testWebhook queues a webhook.test event; the worker sends it.
func (s *Server) testWebhook(w http.ResponseWriter, r *http.Request) {
	hook, ok := s.routeWebhook(w, r)
	if !ok || refusePausedWebhook(w, hook) {
		return
	}
	d, err := scanDelivery(s.q(r).QueryRow(r.Context(), `
		INSERT INTO webhook_deliveries (tenant_id, subscription_id, source, event_type)
		VALUES ($1,$2,$3,$4) RETURNING `+deliveryColumns,
		claimsFrom(r.Context()).TenantID, hook.ID, webhooks.SourceTest, webhooks.TestEventType))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not queue test event")
		return
	}
	writeJSON(w, http.StatusAccepted, d)
}

var deliveryStatuses = []string{"pending", "succeeded", "failed"}

func (s *Server) listWebhookDeliveries(w http.ResponseWriter, r *http.Request) {
	hook, ok := s.routeWebhook(w, r)
	if !ok {
		return
	}
	c := claimsFrom(r.Context())
	status := r.URL.Query().Get("status")
	if status != "" && !slices.Contains(deliveryStatuses, status) {
		failValidation(w, fieldErrors{"status": "invalid"})
		return
	}
	limit := 50
	if n := atoiSafe(r.URL.Query().Get("limit")); n > 0 && n <= 200 {
		limit = n
	}
	var total int
	if err := s.q(r).QueryRow(r.Context(), `SELECT count(*) FROM webhook_deliveries
		WHERE tenant_id=$1 AND subscription_id=$2 AND ($3='' OR status=$3)`, c.TenantID, hook.ID, status).Scan(&total); err != nil {
		fail(w, http.StatusInternalServerError, "could not count deliveries")
		return
	}
	rows, err := s.q(r).Query(r.Context(), `SELECT `+deliveryColumns+` FROM webhook_deliveries
		WHERE tenant_id=$1 AND subscription_id=$2 AND ($3='' OR status=$3)
		ORDER BY created_at DESC, id LIMIT $4`, c.TenantID, hook.ID, status, limit)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load deliveries")
		return
	}
	defer rows.Close()
	items := []WebhookDelivery{}
	for rows.Next() {
		d, err := scanDelivery(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read delivery")
			return
		}
		items = append(items, d)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

// retryWebhookDelivery puts a finished delivery back in the queue with its
// full set of attempts. The event ID stays, so receivers can recognise it.
func (s *Server) retryWebhookDelivery(w http.ResponseWriter, r *http.Request) {
	hook, ok := s.routeWebhook(w, r)
	if !ok || refusePausedWebhook(w, hook) {
		return
	}
	id := chi.URLParam(r, "deliveryId")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "delivery not found")
		return
	}
	c := claimsFrom(r.Context())
	d, err := scanDelivery(s.q(r).QueryRow(r.Context(), `
		UPDATE webhook_deliveries SET status='pending', attempts=0, next_attempt_at=now(), updated_at=now()
		WHERE tenant_id=$1 AND subscription_id=$2 AND id=$3 AND status <> 'pending'
		RETURNING `+deliveryColumns, c.TenantID, hook.ID, id))
	if err == nil {
		writeJSON(w, http.StatusOK, d)
		return
	}
	var exists bool
	_ = s.q(r).QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM webhook_deliveries
		WHERE tenant_id=$1 AND subscription_id=$2 AND id=$3)`, c.TenantID, hook.ID, id).Scan(&exists)
	if exists {
		fail(w, http.StatusConflict, "delivery is already pending")
		return
	}
	fail(w, http.StatusNotFound, "delivery not found")
}
