package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"matthias/api/internal/pdf/pdftest"
)

func signaturePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 300, 120))
	for x := 20; x < 280; x++ {
		img.Set(x, 60+x%20, color.NRGBA{A: 255})
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func proofFixture(t *testing.T) (Provider, ServiceProof) {
	p, _, _ := invoiceFixture()
	return p, ServiceProof{
		Insured:       Insured{Name: "Maria Fischer", BirthDate: "17.05.1938", InsuranceNumber: "M123456789", CareLevel: 3},
		PayerName:     "AOK Rheinland/Hamburg",
		Period:        "01.05.2030 – 31.05.2030",
		InvoiceNumber: "RE-2030-0007",
		Visits: []ProofVisit{
			{Date: "02.05.2030", Start: "09:00", End: "10:30", Minutes: 90, Service: "Einzelbetreuung",
				Employee: "Jürgen Weiß", Signature: signaturePNG(t)},
			{Date: "09.05.2030", Start: "14:00", End: "15:00", Minutes: 60, Service: "Hauswirtschaftliche Versorgung und Begleitung",
				Employee: "Erika Muster"},
		},
	}
}

func TestProofPDFListsVisitsWithSignatures(t *testing.T) {
	p, proof := proofFixture(t)
	out, err := ServiceProofPDF(p, proof)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF")) {
		t.Fatalf("not a PDF: %q", out[:8])
	}
	text := pdftest.Text(out)
	for _, want := range []string{
		"Lebensnah Betreuung GmbH", "IK-Nummer", "460512345", // Träger
		"Leistungsnachweis", "Maria Fischer", "17.05.1938", "M123456789", "Pflegegrad\n3", // versicherte Person
		"AOK Rheinland/Hamburg", "01.05.2030 – 31.05.2030", "RE-2030-0007",
		"02.05.2030", "09:00", "10:30", "1:30", "Einzelbetreuung", "Jürgen Weiß",
		"09.05.2030", "14:00", "15:00", "1:00", "Hauswirtschaftliche", "Versorgung und…", "Erika Muster",
		"nicht unterschrieben", "2 Einsätze", "2:30",
		"Unterschrift versicherte Person", // Sammelunterschrift auf Papier
	} {
		if !strings.Contains(text, want) {
			t.Errorf("PDF text is missing %q\n%s", want, text)
		}
	}
	if !bytes.Contains(out, []byte("/Subtype /Image")) {
		t.Error("PDF does not embed the captured signature")
	}
}

func TestProofPDFMarksUnreadableSignatures(t *testing.T) {
	p, proof := proofFixture(t)
	proof.Visits[0].Signature = []byte("not a png")
	out, err := ServiceProofPDF(p, proof)
	if err != nil {
		t.Fatal(err)
	}
	if text := pdftest.Text(out); !strings.Contains(text, "Unterschrift nicht lesbar") {
		t.Errorf("unreadable signature is not marked:\n%s", text)
	}
	if bytes.Contains(out, []byte("/Subtype /Image")) {
		t.Error("PDF embeds an unreadable signature")
	}
}

func TestProofPDFBreaksLongMonthsOntoMorePages(t *testing.T) {
	p, proof := proofFixture(t)
	sig := signaturePNG(t)
	proof.Visits = nil
	for day := 1; day <= 40; day++ {
		proof.Visits = append(proof.Visits, ProofVisit{
			Date: fmt.Sprintf("%02d.05.2030", day%31+1), Start: "09:00", End: "10:00", Minutes: 60,
			Service: "Einzelbetreuung", Employee: "Erika Muster", Signature: sig,
		})
	}
	out, err := ServiceProofPDF(p, proof)
	if err != nil {
		t.Fatal(err)
	}
	if pages := bytes.Count(out, []byte("/Type /Page\n")); pages < 2 {
		t.Errorf("40 visits fit on %d page(s)", pages)
	}
	text := pdftest.Text(out)
	if strings.Count(text, "Mitarbeitende") < 2 {
		t.Error("the table header is not repeated on the next page")
	}
	if !strings.Contains(text, "40 Einsätze") || !strings.Contains(text, "40:00") {
		t.Errorf("totals are wrong:\n%s", text)
	}
}

func TestProofPDFShowsAnOutageInsteadOfTimes(t *testing.T) {
	p, proof := proofFixture(t)
	proof.Visits = []ProofVisit{{Date: "02.05.2030", Start: "–", End: "–", Minutes: 90, Service: "Einzelbetreuung",
		Employee: "Jürgen Weiß", Outage: true}}
	out, err := ServiceProofPDF(p, proof)
	if err != nil {
		t.Fatal(err)
	}
	text := pdftest.Text(out)
	for _, want := range []string{"02.05.2030", "1:30", "Einzelbetreuung, Ausfall", "(90 Minuten)", "1 Einsatz"} {
		if !strings.Contains(text, want) {
			t.Errorf("PDF text is missing %q\n%s", want, text)
		}
	}
	if strings.Contains(text, "nicht unterschrieben") {
		t.Errorf("an outage is listed as unsigned:\n%s", text)
	}
}

func TestProofPDFWithoutVisitsSaysSo(t *testing.T) {
	p, proof := proofFixture(t)
	proof.Visits = nil
	proof.InvoiceNumber = ""
	out, err := ServiceProofPDF(p, proof)
	if err != nil {
		t.Fatal(err)
	}
	if text := pdftest.Text(out); !strings.Contains(text, "Keine abgeschlossenen Einsätze im Zeitraum") {
		t.Errorf("empty proof has no hint:\n%s", text)
	}
}

func TestProofPDFMarksBothCarersOfADoubleStaffedVisit(t *testing.T) {
	p, proof := proofFixture(t)
	proof.Visits = []ProofVisit{
		{Date: "04.01.2027", Start: "10:00", End: "12:00", Minutes: 120, Service: "Einzelbetreuung", Employee: "Petra Müller", DoubleStaffed: true},
		{Date: "04.01.2027", Start: "10:00", End: "12:00", Minutes: 120, Service: "Einzelbetreuung", Employee: "Sandra Schmidt", DoubleStaffed: true},
		{Date: "05.01.2027", Start: "10:00", End: "11:00", Minutes: 60, Service: "Einzelbetreuung", Employee: "Petra Müller"},
	}
	out, err := ServiceProofPDF(p, proof)
	if err != nil {
		t.Fatal(err)
	}
	text := pdftest.Text(out)
	if n := strings.Count(text, "Doppelbesetzung"); n != 2 {
		t.Errorf("the proof says Doppelbesetzung %d times, want once per carer of the pair:\n%s", n, text)
	}
	for _, want := range []string{"Petra Müller", "Sandra Schmidt", "3 Einsätze", "5:00"} {
		if !strings.Contains(text, want) {
			t.Errorf("PDF text is missing %q\n%s", want, text)
		}
	}
}
