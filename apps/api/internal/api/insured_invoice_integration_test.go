package api

import (
	"strings"
	"testing"
)

func TestClientInsuranceNumberIsValidatedAndNormalized(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	path := "/api/v1/clients/" + fx.ClientID

	for _, bad := range []string{"123456789", "A12345678", "AB23456789", "A1234567890"} {
		out := e.expect(t, 422, "PUT", path, office, map[string]any{"insuranceNumber": bad})
		if out["fields"].(map[string]any)["insuranceNumber"] != "invalid" {
			t.Errorf("%q: %v", bad, out)
		}
	}
	if got := e.expect(t, 200, "PUT", path, office, map[string]any{"insuranceNumber": " a123456780 "}); got["insuranceNumber"] != "A123456780" {
		t.Fatalf("stored %v", got["insuranceNumber"])
	}
	// Self-payers need none.
	private := clientBody()
	if got := e.expect(t, 201, "POST", "/api/v1/clients", office, private); got["insuranceNumber"] != "" {
		t.Fatalf("private client: %v", got)
	}
}

// Story: rechnungsstellung: Rechnung an die Pflegekasse
// Story: rechnungsstellung: Versichertennummer fehlt
func TestPayerInvoiceNeedsAndNamesTheInsuredPerson(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	e.exec(t, `UPDATE clients SET insurance_number='' WHERE id=$1`, fx.ClientID)
	e.exec(t, `UPDATE client_care_levels SET care_level=3 WHERE client_id=$1`, fx.ClientID)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)

	out := e.expect(t, 422, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)
	if out["reason"] != "insurance_number_missing" || out["fields"].(map[string]any)["insuranceNumber"] != "required" ||
		!strings.Contains(out["error"].(string), "Versichertennummer") {
		t.Fatalf("missing insurance number: %v", out)
	}

	e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID, office, map[string]any{"insuranceNumber": "K987654321"})
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)
	text := e.pdfText(t, "/api/v1/invoices/"+id+"/pdf", office)
	for _, want := range []string{"Kasse", "Versicherte Person", "Karl Kunde", "01.01.1940", "K987654321",
		"Pflegegrad 3", "Vertragsgrundlage: § 45b SGB XI", "Abrechnung aufgrund Abtretungserklärung"} {
		if !strings.Contains(text, want) {
			t.Errorf("PDF text is missing %q\n%s", want, text)
		}
	}
}

// Story: rechnungsstellung: Privatrechnung
func TestPrivateInvoiceNeedsNoInsuranceNumber(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	e.exec(t, `UPDATE clients SET payer_id=NULL, billing_mode='private', insurance_number='' WHERE id=$1`, fx.ClientID)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)
	text := e.pdfText(t, "/api/v1/invoices/"+id+"/pdf", office)
	if strings.Contains(text, "Versicherte Person") {
		t.Fatalf("private invoice names an insured person:\n%s", text)
	}
	if !strings.Contains(text, "Karl Kunde") || strings.Contains(text, "Kasse") {
		t.Fatalf("private invoice must be addressed to the client, not the payer:\n%s", text)
	}
}
