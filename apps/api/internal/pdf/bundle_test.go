package pdf

import (
	"bytes"
	"fmt"
	"math"
	"regexp"
	"strings"
	"testing"

	"matthias/api/internal/pdf/pdftest"

	"github.com/go-pdf/fpdf"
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

// A proof has a landscape and a portrait page; each keeps its own format, and
// each document its own text however many there are.
func TestBundleKeepsMixedPageFormats(t *testing.T) {
	mixed := func(name string) []byte {
		doc := fpdf.New("P", "mm", "A4", "")
		doc.AddUTF8FontFromBytes(fontFamily, "", fontRegular)
		doc.SetFont(fontFamily, "", 12)
		for _, orientation := range []string{"L", "P"} {
			doc.AddPageFormat(orientation, fpdf.SizeType{Wd: 210, Ht: 297})
			doc.Text(20, 15, name+" "+orientation)
		}
		var buf bytes.Buffer
		if err := doc.Output(&buf); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	var parts []Part
	var want []pdftest.Item
	for i := range 30 {
		data := mixed(fmt.Sprintf("Person %d", i))
		parts = append(parts, Part{Title: "Leistungsnachweis", ContentType: "application/pdf", Data: data})
		for _, item := range pdftest.Placed(data) {
			item.Page += 2 * i
			want = append(want, item)
		}
	}
	out, err := Bundle(parts)
	if err != nil {
		t.Fatal(err)
	}
	got := pdftest.Placed(out)
	if len(got) != len(want) {
		t.Fatalf("bundle shows %d texts, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].Text != want[i].Text || got[i].Page != want[i].Page ||
			math.Abs(got[i].X-want[i].X) > 0.1 || math.Abs(got[i].Y-want[i].Y) > 0.1 {
			t.Fatalf("text %d is %+v, want %+v", i, got[i], want[i])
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
