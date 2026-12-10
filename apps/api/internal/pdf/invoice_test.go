package pdf

import (
	"bytes"
	"matthias/api/internal/pdf/pdftest"
	"strings"
	"testing"
)

func invoiceFixture() (Provider, Recipient, Invoice) {
	return Provider{
		Name: "Lebensnah Betreuung GmbH", Street: "Königsallee 1", Zip: "40212", City: "Düsseldorf",
		Phone: "0211 123", Email: "info@lebensnah.test", TaxID: "103/5700/1234", IKNumber: "460512345",
	}, Recipient{
		Name: "AOK Rheinland/Hamburg", Street: "Kasernenstraße 61", Zip: "40213", City: "Düsseldorf",
	}, Invoice{
		Number: "RE-2030-0007", Status: "issued", Date: "01.06.2030", DueDate: "15.06.2030",
		PeriodStart: "01.05.2030", PeriodEnd: "31.05.2030", TotalCents: 128000,
		Lines: []Line{
			{Description: "Hauswirtschaftliche Versorgung", Hours: 10, UnitPriceCents: 3200, AmountCents: 32000},
			{Description: "Betreuung & Begleitung für Frau Müller", Hours: 24, UnitPriceCents: 4000, AmountCents: 96000},
		},
	}
}

// Story: rechnungsstellung: PDF herunterladen
func TestInvoicePDFRendersMandatoryFieldsWithUmlauts(t *testing.T) {
	p, r, inv := invoiceFixture()
	out, err := InvoicePDF(p, r, inv)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF")) {
		t.Fatalf("not a PDF: %q", out[:8])
	}
	text := pdftest.Text(out)
	for _, want := range []string{
		"Lebensnah Betreuung GmbH", "Königsallee 1", "40212 Düsseldorf", // Leistungserbringer
		"Rechnungsempfänger", "AOK Rheinland/Hamburg", "Kasernenstraße 61", // Empfänger
		"103/5700/1234", "460512345", // Steuernummer, IK-Nummer
		"RE-2030-0007", "01.06.2030", // Nummer, Datum
		"01.05.2030 – 31.05.2030",                                                  // Leistungszeitraum
		"Hauswirtschaftliche Versorgung", "Betreuung & Begleitung für Frau Müller", // Positionen
		"10,00", "32,00", "320,00", "24,00", "960,00", "1.280,00", // Menge, Preis, Betrag, Gesamt
		"€", "fällig bis 15.06.2030", "Bankverbindung",
		"gemäß § 4 Nr. 16g UStG von der Umsatzsteuer befreit",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("PDF text is missing %q\n%s", want, text)
		}
	}
	for _, bad := range []string{"Rechnungsempfaenger", "faellig", "gemaess", "Duesseldorf"} {
		if strings.Contains(text, bad) {
			t.Errorf("PDF text still transliterates: %q", bad)
		}
	}
}

func TestInvoicePDFDraftKeepsTitleAndLongDescriptionsIntact(t *testing.T) {
	p, r, inv := invoiceFixture()
	inv.Status, inv.Number = "draft", ""
	inv.Lines[0].Description = strings.Repeat("Ä", 60)
	out, err := InvoicePDF(p, r, inv)
	if err != nil {
		t.Fatal(err)
	}
	text := pdftest.Text(out)
	if !strings.Contains(text, "Rechnungsentwurf") {
		t.Error("draft title is missing")
	}
	if !strings.Contains(text, strings.Repeat("Ä", 46)) || strings.Contains(text, strings.Repeat("Ä", 47)) {
		t.Errorf("description must be cut at 46 characters, not bytes:\n%s", text)
	}
}

func TestInvoicePDFNamesTheInsuredPersonForPayers(t *testing.T) {
	p, r, inv := invoiceFixture()
	inv.Insured = &Insured{Name: "Maria Fischer", BirthDate: "17.05.1938", InsuranceNumber: "M123456789", CareLevel: 3}
	inv.ContractBasis = []string{"§ 45b SGB XI"}
	out, err := InvoicePDF(p, r, inv)
	if err != nil {
		t.Fatal(err)
	}
	text := pdftest.Text(out)
	for _, want := range []string{
		"Versicherte Person", "Maria Fischer", "17.05.1938", "M123456789", "Pflegegrad 3",
		"Vertragsgrundlage: § 45b SGB XI", "Abrechnung aufgrund Abtretungserklärung",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("PDF text is missing %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "Abrechnung nach § 45b") {
		t.Errorf("PDF carries the fixed § 45b sentence\n%s", text)
	}
}

func TestInvoicePDFNamesEveryContractBasisOfAPayerInvoice(t *testing.T) {
	p, r, inv := invoiceFixture()
	inv.Insured = &Insured{Name: "Maria Fischer", BirthDate: "17.05.1938", InsuranceNumber: "M123456789", CareLevel: 3}
	inv.ContractBasis = []string{"§ 45b SGB XI", "Verhinderungspflege § 39 SGB XI"}
	out, err := InvoicePDF(p, r, inv)
	if err != nil {
		t.Fatal(err)
	}
	if text := pdftest.Text(out); !strings.Contains(text, "Vertragsgrundlage: § 45b SGB XI, Verhinderungspflege § 39 SGB XI") {
		t.Errorf("PDF lacks both bases\n%s", text)
	}
}

func TestInvoicePDFNamesPrivateUnderTheAddress(t *testing.T) {
	p, r, inv := invoiceFixture()
	inv.ContractBasis = []string{"Privat"}
	out, err := InvoicePDF(p, r, inv)
	if err != nil {
		t.Fatal(err)
	}
	text := pdftest.Text(out)
	if !strings.Contains(text, "Vertragsgrundlage: Privat") || strings.Contains(text, "Abtretungserklärung") || strings.Contains(text, "§ 45b") {
		t.Errorf("private invoice\n%s", text)
	}
}

func TestInvoicePDFWithoutContractBasisHasNoLine(t *testing.T) {
	p, r, inv := invoiceFixture()
	out, err := InvoicePDF(p, r, inv)
	if err != nil {
		t.Fatal(err)
	}
	if text := pdftest.Text(out); strings.Contains(text, "Vertragsgrundlage") {
		t.Errorf("an invoice without a basis names one\n%s", text)
	}
}

func TestInvoicePDFWithoutInsuredOmitsTheBlock(t *testing.T) {
	p, r, inv := invoiceFixture()
	out, err := InvoicePDF(p, r, inv)
	if err != nil {
		t.Fatal(err)
	}
	if text := pdftest.Text(out); strings.Contains(text, "Versicherte Person") || strings.Contains(text, "§ 45b") {
		t.Errorf("private invoice shows the insured block:\n%s", text)
	}
}
