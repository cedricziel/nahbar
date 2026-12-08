package api

import (
	"testing"
	"time"
)

// Story: rechnungsstellung-kundensicht: Liste ohne Entwürfe
// Story: rechnungsstellung-kundensicht: Entwurf direkt aufrufen
func TestClientSeesNoDraftInvoices(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, client := fx.Tokens["office"], fx.Tokens["client"]

	issuedVisit := e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	issued := e.addIssuedInvoice(t, fx, fx.ClientID, issuedVisit, march, 3000)
	e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 1, 0), 60)
	draft := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office,
		map[string]string{"clientId": fx.ClientID, "periodStart": "2026-04-01", "periodEnd": "2026-04-30"})["id"].(string)
	e.addVisit(t, fx, fx.ClientID, "completed", time.Now().AddDate(0, 0, -3), 60)

	items := e.expect(t, 200, "GET", "/api/v1/invoices", client, nil)["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["id"] != issued {
		t.Fatalf("client list = %v, want only the issued invoice", items)
	}
	if got := e.expect(t, 200, "GET", "/api/v1/invoices?status=draft", client, nil)["items"].([]any); len(got) != 0 {
		t.Fatalf("status=draft filter leaks %d drafts to the client", len(got))
	}

	for _, path := range []string{"", "/pdf", "/proof.pdf"} {
		if code, _ := e.call(t, "GET", "/api/v1/invoices/"+draft+path, client, nil); code != 404 {
			t.Errorf("GET draft invoice%s as client: %d, want 404", path, code)
		}
		if code, _ := e.call(t, "GET", "/api/v1/invoices/"+draft+path, office, nil); code != 200 {
			t.Errorf("GET draft invoice%s as office: %d, want 200", path, code)
		}
	}
	e.expect(t, 200, "GET", "/api/v1/invoices/"+issued, client, nil)
}

// Story: rechnungsstellung-kundensicht: Ausgestellte Rechnung bleibt sichtbar
func TestIssuedDraftAppearsForTheClient(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office, client := fx.Tokens["office"], fx.Tokens["client"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	if items := e.expect(t, 200, "GET", "/api/v1/invoices", client, nil)["items"].([]any); len(items) != 0 {
		t.Fatalf("client list before issuing = %v, want it empty", items)
	}

	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)

	items := e.expect(t, 200, "GET", "/api/v1/invoices", client, nil)["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["id"] != id {
		t.Fatalf("client list after issuing = %v, want the invoice", items)
	}
	e.expect(t, 200, "GET", "/api/v1/invoices/"+id, client, nil)
}
