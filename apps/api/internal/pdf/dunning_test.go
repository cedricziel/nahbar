package pdf

import (
	"bytes"
	"matthias/api/internal/pdf/pdftest"
	"strings"
	"testing"
)

func dunningFixture(level int) Dunning {
	return Dunning{
		Level: level, Number: "R-2030-0042", InvoiceDate: "01.05.2030", DueDate: "15.05.2030",
		SentAt: "20.05.2030", Deadline: "27.05.2030", InvoiceCents: 128000, FeeCents: 1500,
	}
}

func TestDunningPDF(t *testing.T) {
	provider := Provider{Name: "Lebensnah Betreuung", Street: "Hauptstr. 1", Zip: "40213", City: "Düsseldorf", Phone: "0211 123", Email: "info@lebensnah.test"}
	recipient := Recipient{Name: "Karl Kunde", Street: "Lindenweg 3", Zip: "40210", City: "Düsseldorf"}

	for _, tc := range []struct {
		level int
		title string
	}{{1, "Zahlungserinnerung"}, {2, "1. Mahnung"}, {3, "2. Mahnung"}} {
		out, err := DunningPDF(provider, recipient, dunningFixture(tc.level))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.HasPrefix(out, []byte("%PDF")) {
			t.Fatalf("level %d: not a PDF: %q", tc.level, out[:8])
		}
		text := pdftest.Text(out)
		for _, want := range []string{tc.title, "Lebensnah Betreuung", "Hauptstr. 1", "Karl Kunde", "Lindenweg 3",
			"R-2030-0042", "01.05.2030", "15.05.2030", "27.05.2030", "1.280,00", "15,00", "1.295,00",
			"Düsseldorf", "Mahngebühren", "Ursprünglich fällig am", "Mit freundlichen Grüßen"} {
			if !strings.Contains(text, want) {
				t.Errorf("level %d: PDF text is missing %q", tc.level, want)
			}
		}
	}
}

func TestDunningPDFWithoutFee(t *testing.T) {
	d := dunningFixture(1)
	d.FeeCents = 0
	out, err := DunningPDF(Provider{Name: "Lebensnah"}, Recipient{Name: "Karl Kunde"}, d)
	if err != nil {
		t.Fatal(err)
	}
	text := pdftest.Text(out)
	if strings.Contains(text, "Mahngebühren") {
		t.Error("a letter without fees must not list a fee line")
	}
	if !strings.Contains(text, "1.280,00") {
		t.Error("open amount is missing")
	}
}

func TestDunningPDFToPublicPayer(t *testing.T) {
	for level, title := range []string{"Zahlungserinnerung", "2. Zahlungserinnerung", "3. Zahlungserinnerung"} {
		d := dunningFixture(level + 1)
		d.FeeCents = 0
		d.PublicPayer = true
		out, err := DunningPDF(Provider{Name: "Lebensnah"}, Recipient{Name: "Pflegekasse"}, d)
		if err != nil {
			t.Fatal(err)
		}
		text := pdftest.Text(out)
		if !strings.Contains(text, title) || !strings.Contains(text, "1.280,00") {
			t.Errorf("level %d: missing %q or the open amount", level+1, title)
		}
		for _, banned := range []string{"Mahnung", "Mahngebühr", "weitere Schritte"} {
			if strings.Contains(text, banned) {
				t.Errorf("level %d: reminder to a public payer mentions %q", level+1, banned)
			}
		}
	}
}
