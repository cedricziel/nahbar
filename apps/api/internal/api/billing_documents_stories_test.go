package api

import (
	"strings"
	"testing"
)

// Story: kundenverwaltung: Privatrechnung
func TestPrivateClientInvoiceIsAddressedToTheClient(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	e.exec(t, `UPDATE clients SET billing_mode='private', payer_id=NULL, street='Rosenweg 3', zip='40210', city='Düsseldorf' WHERE id=$1`, fx.ClientID)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)

	inv := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))
	if inv["payerId"] != nil && inv["payerId"] != "" {
		t.Fatalf("invoice names the payer %v, want none for a private client", inv["payerId"])
	}
	text := e.pdfText(t, "/api/v1/invoices/"+inv["id"].(string)+"/pdf", office)
	for _, want := range []string{"Rechnungsempfänger", "Karl Kunde", "Rosenweg 3", "40210 Düsseldorf"} {
		if !strings.Contains(text, want) {
			t.Errorf("private invoice PDF is missing %q\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"Kasse", "Versicherte Person"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("private invoice PDF mentions %q\n%s", unwanted, text)
		}
	}
}

// Story: rechnungsstellung: Leistungsnachweis für einen Monat
func TestClientServiceProofListsBilledVisitsToo(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	e.addVisit(t, fx, fx.ClientID, "completed", march.AddDate(0, 0, 7), 90)
	path := "/api/v1/clients/" + fx.ClientID + "/proof.pdf?month=2026-03"

	unbilled := e.pdfText(t, path, office)
	id := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/invoices/"+id+"/issue", office, nil)
	billed := e.pdfText(t, path, office)

	for name, text := range map[string]string{"before billing": unbilled, "after billing": billed} {
		for _, want := range []string{"02.03.2026", "09.03.2026", "2 Einsätze", "2:30"} {
			if !strings.Contains(text, want) {
				t.Errorf("proof %s is missing %q\n%s", name, want, text)
			}
		}
	}
}

// Story: fahrtkosten: Rechnung ohne Fahrtkosten
func TestInvoiceHasNoTravelCostPosition(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.setBankDetails(t, fx.ID)
	office := fx.Tokens["office"]
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)
	e.addTrip(t, fx, "2026-03-02", "Büro", "Karl Kunde", 4.2, 126)
	e.addTrip(t, fx, "2026-03-02", "Karl Kunde", "Büro", 4.2, 126)

	inv := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))
	lines := e.expect(t, 200, "GET", "/api/v1/invoices/"+inv["id"].(string), office, nil)["lines"].([]any)
	if len(lines) != 1 || inv["totalCents"] != 3000.0 {
		t.Fatalf("invoice has %d lines and %v cents, want only the visit's 30,00 €: %v", len(lines), inv["totalCents"], lines)
	}
	if desc := lines[0].(map[string]any)["description"].(string); strings.Contains(strings.ToLower(desc), "fahrt") {
		t.Fatalf("line %q is a travel cost position", desc)
	}
	text := e.pdfText(t, "/api/v1/invoices/"+inv["id"].(string)+"/pdf", office)
	if strings.Contains(text, "Fahrtkosten") || strings.Contains(text, "Kilometer") {
		t.Fatalf("invoice PDF mentions travel costs\n%s", text)
	}
}
