package pdf

import (
	"regexp"
	"strings"
	"testing"

	"matthias/api/internal/pdf/pdftest"
)

var pageObject = regexp.MustCompile(`/Type\s*/Page[^s]`)

func pageCount(doc []byte) int { return len(pageObject.FindAll(doc, -1)) }

func TestBundleKeepsEveryPageInOrder(t *testing.T) {
	p, r, inv := invoiceFixture()
	invoice, err := InvoicePDF(p, r, inv)
	if err != nil {
		t.Fatal(err)
	}
	_, proof := proofFixture(t)
	proofPDF, err := ServiceProofPDF(p, proof)
	if err != nil {
		t.Fatal(err)
	}
	scan := signaturePNG(t)

	out, err := Bundle([]Part{
		{Title: "Rechnung", ContentType: "application/pdf", Data: invoice},
		{Title: "Leistungsnachweis", ContentType: "application/pdf", Data: proofPDF},
		{Title: "Abtretungserklärung", ContentType: "image/png", Data: scan},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := pageCount(invoice) + pageCount(proofPDF) + 1
	if got := pageCount(out); got != want {
		t.Fatalf("bundle has %d pages, want %d", got, want)
	}
	text := pdftest.Text(out)
	for _, s := range []string{"RE-2030-0007", "Leistungsnachweis", "Maria Fischer"} {
		if !strings.Contains(text, s) {
			t.Errorf("bundle text lacks %q", s)
		}
	}
}

func TestBundleNamesAPartItCannotRead(t *testing.T) {
	out, err := Bundle([]Part{{Title: "Abtretungserklärung", ContentType: "application/pdf", Data: []byte("%PDF-1.4 broken")}})
	if err != nil {
		t.Fatal(err)
	}
	if pageCount(out) != 1 {
		t.Fatalf("want one placeholder page, got %d", pageCount(out))
	}
	if text := pdftest.Text(out); !strings.Contains(text, "Abtretungserklärung") || !strings.Contains(text, "ZIP") {
		t.Errorf("placeholder does not name the part and the ZIP: %q", text)
	}
}

func TestBillingCoverListsInvoicesAndTotal(t *testing.T) {
	p, _, _ := invoiceFixture()
	out, err := BillingCoverPDF(p, BillingCover{
		Payer:  Recipient{Name: "AOK Rheinland/Hamburg", Street: "Kasernenstraße 61", Zip: "40213", City: "Düsseldorf"},
		Period: "November 2030",
		Items: []CoverItem{
			{Number: "RE-2030-0007", Client: "Maria Fischer", InsuranceNumber: "M123456789", AmountCents: 12800},
			{Number: "RE-2030-0008", Client: "Jürgen Weiß", InsuranceNumber: "W987654321", AmountCents: 4550},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	text := pdftest.Text(out)
	for _, s := range []string{"AOK Rheinland/Hamburg", "November 2030", "RE-2030-0007", "Jürgen Weiß",
		"W987654321", "2 Rechnungen", "173,50 €"} {
		if !strings.Contains(text, s) {
			t.Errorf("cover lacks %q in %q", s, text)
		}
	}
}
