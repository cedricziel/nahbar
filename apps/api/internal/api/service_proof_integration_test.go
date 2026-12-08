package api

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func (e *itEnv) unsign(t *testing.T, visitID string) {
	e.exec(t, `UPDATE visits SET signature_data='' WHERE id=$1`, visitID)
}

func clock(t time.Time) string { return t.In(time.Local).Format("15:04") }

// Story: rechnungsstellung: Leistungsnachweis zur Rechnung
func TestInvoiceServiceProofListsVisitsAndSignatures(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.exec(t, `UPDATE tenants SET ik_number='461234567' WHERE id=$1`, fx.ID)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 90)
	e.unsign(t, e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 0, 7), 60))
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	path := "/api/v1/invoices/" + id + "/proof.pdf"

	rec := e.raw("GET", path, office)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/pdf" ||
		!strings.Contains(rec.Header().Get("Content-Disposition"), "Leistungsnachweis") {
		t.Fatalf("GET %s: %d %v", path, rec.Code, rec.Header())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("/Subtype /Image")) {
		t.Error("the captured signature is not embedded")
	}
	text := e.pdfText(t, path, office)
	for _, want := range []string{
		"Leistungsnachweis", "461234567", "Karl Kunde", "01.01.1940", "A123456780", "Kasse",
		"01.03.2026 – 31.03.2026", "02.03.2026", clock(march), clock(march.Add(90 * time.Minute)), "1:30",
		"09.03.2026", "1:00", "Einzelbetreuung", "Erika Muster", "nicht unterschrieben", "2 Einsätze", "2:30",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("proof is missing %q\n%s", want, text)
		}
	}

	e.exec(t, `UPDATE invoices SET status='issued' WHERE id=$1`, id) // clients only see issued invoices
	e.expect(t, 200, "GET", "/api/v1/invoices/"+id, fx.Tokens["client"], nil)
	if got := e.raw("GET", path, fx.Tokens["client"]).Code; got != 200 {
		t.Errorf("own client: status %d", got)
	}
	for _, role := range []string{"teamlead", "field"} {
		if got := e.raw("GET", path, fx.Tokens[role]).Code; got != 403 {
			t.Errorf("%s: status %d, want 403", role, got)
		}
	}
	other := e.newTenant(t)
	if got := e.raw("GET", path, other.Tokens["office"]).Code; got != 404 {
		t.Errorf("other tenant: status %d, want 404", got)
	}
}

// Story: rechnungsstellung: Fremder Leistungsnachweis
func TestInvoiceServiceProofIsHiddenFromOtherClients(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	otherClient := e.addClient(t, fx)
	e.addVisit(t, fx, otherClient, "completed", march, 60)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(otherClient))["id"].(string)
	if got := e.raw("GET", "/api/v1/invoices/"+id+"/proof.pdf", fx.Tokens["client"]).Code; got != 404 {
		t.Errorf("another client's proof: status %d, want 404", got)
	}
}

// Story: rechnungsstellung: Fremder Leistungsnachweis
func TestClientServiceProofCoversTheMonth(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 1, 0), 45) // April
	e.addVisit(t, fx, fx.ClientID, "planned", march.AddDate(0, 0, 3), 30)
	path := "/api/v1/clients/" + fx.ClientID + "/proof.pdf?month=2026-03"

	text := e.pdfText(t, path, office)
	for _, want := range []string{"Karl Kunde", "A123456780", "01.03.2026 – 31.03.2026", "02.03.2026", "1 Einsatz", "1:00"} {
		if !strings.Contains(text, want) {
			t.Errorf("proof is missing %q\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"02.04.2026", "05.03.2026", "nicht unterschrieben"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("proof lists %q\n%s", unwanted, text)
		}
	}

	for _, bad := range []string{"", "?month=2026-13", "?month=März"} {
		e.expect(t, 400, "GET", "/api/v1/clients/"+fx.ClientID+"/proof.pdf"+bad, office, nil)
	}
	if got := e.raw("GET", path, fx.Tokens["client"]).Code; got != 200 {
		t.Errorf("own client: status %d", got)
	}
	otherClient := e.addClient(t, fx)
	if got := e.raw("GET", "/api/v1/clients/"+otherClient+"/proof.pdf?month=2026-03", fx.Tokens["client"]).Code; got != 404 {
		t.Errorf("another client's proof: status %d, want 404", got)
	}
	if got := e.raw("GET", path, fx.Tokens["teamlead"]).Code; got != 403 {
		t.Errorf("teamlead: status %d, want 403", got)
	}
	other := e.newTenant(t)
	for _, probe := range []string{path, "/api/v1/clients/" + fx.ClientID + "/proof.pdf"} {
		if got := e.raw("GET", probe, other.Tokens["office"]).Code; got != 404 {
			t.Errorf("other tenant %s: status %d, want 404", probe, got)
		}
	}
}

func TestIssuingInvoiceWithUnsignedVisitsNeedsConfirmation(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	e.unsign(t, e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 0, 1), 60))
	e.unsign(t, e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 0, 2), 60))

	preview := e.expect(t, 200, "GET", "/api/v1/invoices/billable?clientId="+fx.ClientID+
		"&periodStart=2026-03-01&periodEnd=2026-03-31", office, nil)
	if preview["unsignedVisitCount"] != 2.0 {
		t.Errorf("preview: %v", preview)
	}
	draft := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))
	id := draft["id"].(string)
	if draft["unsignedVisitCount"] != 2.0 {
		t.Errorf("draft: %v", draft)
	}
	if got := e.expect(t, 200, "GET", "/api/v1/invoices/"+id, office, nil); got["unsignedVisitCount"] != 2.0 {
		t.Errorf("invoice: %v", got)
	}

	issue := "/api/v1/invoices/" + id + "/issue"
	refused := e.expect(t, 409, "POST", issue, office, nil)
	if refused["reason"] != "unsigned_visits" || refused["unsignedCount"] != 2.0 ||
		!strings.Contains(refused["error"].(string), "2 Einsätze ohne Unterschrift") {
		t.Fatalf("unexpected refusal: %v", refused)
	}
	e.expect(t, 200, "POST", issue, office, map[string]any{"confirmUnsigned": true})
	after := e.scalar(t, `SELECT after::text FROM audit_log WHERE tenant_id=$1 AND entity_id=$2 AND action='issue'`, fx.ID, id)
	if !strings.Contains(after, `"unsignedVisits": 2`) {
		t.Errorf("audit entry %s does not record the unsigned visits", after)
	}
}
