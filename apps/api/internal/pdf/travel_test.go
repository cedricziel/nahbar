package pdf

import (
	"bytes"
	"matthias/api/internal/pdf/pdftest"
	"strings"
	"testing"
)

// Story: fahrtkosten: PDF einer Abrechnung
func TestTravelStatementPDF(t *testing.T) {
	out, err := TravelStatementPDF(
		Provider{Name: "Lebensnah Betreuung", Street: "Hauptstr. 1", Zip: "40213", City: "Düsseldorf"},
		TravelStatement{
			Employee: "Erika Müller", CostCenter: "Team A", Period: "01.05.2030 - 31.05.2030",
			ApprovedAt: "03.06.2030", RateCents: 30, TotalKm: 12.5, TotalCents: 375,
			Trips: []TravelTrip{
				{Date: "06.05.2030", From: "Büro", To: "Karl Kunde", Km: 4.2, AmountCents: 126},
				{Date: "06.05.2030", From: "Karl Kunde", To: "Büro", Km: 8.3, AmountCents: 249},
			},
		})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF")) {
		t.Fatalf("not a PDF: %q", out[:8])
	}
	text := pdftest.Text(out)
	for _, want := range []string{"Fahrtkostenabrechnung", "Erika Müller", "Büro", "Team A", "01.05.2030 - 31.05.2030",
		"03.06.2030", "0,30", "12,5", "3,75", "Karl Kunde", "4,2", "Düsseldorf", "Interne Erstattung an Mitarbeitende"} {
		if !strings.Contains(text, want) {
			t.Errorf("PDF text is missing %q", want)
		}
	}
}
