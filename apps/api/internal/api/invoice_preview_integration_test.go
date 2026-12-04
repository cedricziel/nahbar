package api

import (
	"net/url"
	"testing"
)

func previewPath(clientID string) string {
	q := url.Values{"clientId": {clientID}, "periodStart": {"2026-03-01"}, "periodEnd": {"2026-03-31"}}
	return "/api/v1/invoices/billable?" + q.Encode()
}

func TestBillablePreviewListsCompletedVisitsWithoutBillingThem(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 0, 1), 90)
	e.addVisit(t, fx, fx.ClientID, "planned", march.AddDate(0, 0, 2), 60)
	e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 1, 0), 60) // April
	billed := e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 0, 3), 60)
	e.exec(t, `INSERT INTO invoices (tenant_id, client_id, period_start, period_end, status, subtotal_cents, total_cents)
		VALUES ($1,$2,'2026-03-01','2026-03-31','draft',0,0)`, fx.ID, fx.ClientID)
	e.exec(t, `UPDATE visits SET invoice_id=(SELECT id FROM invoices WHERE client_id=$1) WHERE id=$2`, fx.ClientID, billed)

	preview := e.expect(t, 200, "GET", previewPath(fx.ClientID), office, nil)
	if preview["visitCount"] != 2.0 || preview["totalCents"] != 7500.0 || preview["payerId"] != fx.PayerID {
		t.Fatalf("unexpected preview: %v", preview)
	}
	lines := preview["lines"].([]any)
	line := lines[0].(map[string]any)
	if len(lines) != 1 || line["description"] != "Einzelbetreuung" || line["quantityMinutes"] != 150.0 ||
		line["unitPriceCents"] != 3000.0 || line["amountCents"] != 7500.0 || line["visitCount"] != 2.0 {
		t.Fatalf("unexpected lines: %v", lines)
	}

	// Nothing was consumed: the same visits are still billable and a draft matches the preview.
	draft := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))
	if draft["totalCents"] != preview["totalCents"] {
		t.Fatalf("draft %v differs from preview %v", draft["totalCents"], preview["totalCents"])
	}
	empty := e.expect(t, 200, "GET", previewPath(fx.ClientID), office, nil)
	if empty["visitCount"] != 0.0 || empty["totalCents"] != 0.0 || len(empty["lines"].([]any)) != 0 {
		t.Fatalf("billed visits must not show up again: %v", empty)
	}
}

func TestBillablePreviewValidatesAndScopes(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.newTenant(t)
	office := fx.Tokens["office"]

	e.expect(t, 400, "GET", "/api/v1/invoices/billable?periodStart=2026-03-01&periodEnd=2026-03-31", office, nil)
	e.expect(t, 400, "GET", "/api/v1/invoices/billable?clientId="+fx.ClientID+"&periodStart=2026-03-31&periodEnd=2026-03-01", office, nil)
	e.expect(t, 404, "GET", previewPath(other.ClientID), office, nil) // another tenant's client
	for _, role := range []string{"field", "teamlead", "client"} {
		e.expect(t, 403, "GET", previewPath(fx.ClientID), fx.Tokens[role], nil)
	}
	e.expect(t, 200, "GET", previewPath(fx.ClientID), fx.Tokens["pdl"], nil)
}
