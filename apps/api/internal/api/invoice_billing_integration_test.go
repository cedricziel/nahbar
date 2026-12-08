package api

import (
	"net/http"
	"strings"
	"testing"

	"matthias/api/internal/pdf/pdftest"
)

// setBankDetails gives a fixture tenant the demo bank account invoices need.
func (e *itEnv) setBankDetails(t *testing.T, tenantID string) {
	t.Helper()
	e.exec(t, `UPDATE tenants SET account_holder='Nahbar Betreuung GmbH', iban=$2, bic='COBADEFFXXX',
		bank_name='Commerzbank Köln', invoice_footer='Amtsgericht Düsseldorf HRB 12345' WHERE id=$1`, tenantID, demoIBAN)
}

func (e *itEnv) pdfText(t *testing.T, path, token string) string {
	t.Helper()
	rec := e.raw(http.MethodGet, path, token)
	if rec.Code != 200 {
		t.Fatalf("GET %s: %d %s", path, rec.Code, rec.Body.String())
	}
	return pdftest.Text(rec.Body.Bytes())
}

// Story: rechnungsstellung: Entwurf ohne Bankverbindung
// Story: rechnungsstellung: Ausstellen ohne Bankverbindung
func TestIssueInvoiceNeedsBankDetails(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)

	// Drafts and their PDF work without bank details and say so.
	if text := e.pdfText(t, "/api/v1/invoices/"+id+"/pdf", office); !strings.Contains(text, "Bankverbindung nicht hinterlegt") {
		t.Errorf("draft PDF must note the missing bank details\n%s", text)
	}

	for _, role := range []string{"office", "pdl"} {
		out := e.expect(t, 422, "POST", "/api/v1/invoices/"+id+"/issue", fx.Tokens[role], nil)
		if msg, _ := out["error"].(string); !strings.Contains(msg, "Bankverbindung") || !strings.Contains(msg, "Rechnungsdaten") {
			t.Errorf("%s: message %q should point to the missing bank details", role, msg)
		}
		if out["reason"] != "bank_details_missing" {
			t.Errorf("%s: reason = %v", role, out["reason"])
		}
	}
	if status := e.scalar(t, `SELECT status FROM invoices WHERE id=$1`, id); status != "draft" {
		t.Fatalf("a refused issue must leave the draft alone, status is %s", status)
	}

	e.expect(t, 200, "PUT", "/api/v1/tenant", office, billingBody())
	issued := e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)
	if issued["status"] != "issued" {
		t.Fatalf("invoice not issued after saving bank details: %v", issued)
	}
}

func TestIssuedInvoicePDFShowsTheTenantsIBAN(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 200, "PUT", "/api/v1/tenant", office, billingBody())
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)

	text := e.pdfText(t, "/api/v1/invoices/"+id+"/pdf", office)
	for _, want := range []string{"DE89 3704 0044 0532 0130 00", "COBADEFFXXX", "Nahbar Betreuung GmbH", "Commerzbank Köln", "Amtsgericht Düsseldorf HRB 12345"} {
		if !strings.Contains(text, want) {
			t.Errorf("invoice PDF is missing %q", want)
		}
	}
	if strings.Contains(text, "Musterbank") || strings.Contains(text, "nicht hinterlegt") {
		t.Error("invoice PDF still shows placeholder or missing-data text")
	}
}

func TestDunningLetterUsesTheTenantsBankDetails(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.overdueInvoice(t, fx, "issued", 10000, 20)
	e.expect(t, 201, "POST", "/api/v1/invoices/"+id+"/dunning", office, map[string]any{"fromLevel": 0})

	_, text := e.letter(office, id, 1)
	if !strings.Contains(text, "Bankverbindung nicht hinterlegt") {
		t.Errorf("letter must note the missing bank details\n%s", text)
	}

	e.expect(t, 200, "PUT", "/api/v1/tenant", office, billingBody())
	_, text = e.letter(office, id, 1)
	if !strings.Contains(text, "DE89 3704 0044 0532 0130 00") || strings.Contains(text, "nicht hinterlegt") {
		t.Errorf("letter must print the saved IBAN\n%s", text)
	}
}
