package pdf

import (
	"bytes"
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
		for _, want := range []string{tc.title, "Lebensnah Betreuung", "Hauptstr. 1", "Karl Kunde", "Lindenweg 3",
			"R-2030-0042", "01.05.2030", "15.05.2030", "27.05.2030", "1.280,00", "15,00", "1.295,00"} {
			if !strings.Contains(string(out), want) {
				t.Errorf("level %d: PDF text is missing %q", tc.level, want)
			}
		}
	}
}

func TestDunningPDFLevelsUseDistinctWording(t *testing.T) {
	titles := map[string]bool{}
	for level := 1; level <= 3; level++ {
		titles[DunningTitle(level)] = true
	}
	if len(titles) != 3 || DunningTitle(0) != "" || DunningTitle(4) != "" {
		t.Fatalf("titles: %v", titles)
	}
}

func TestDunningPDFWithoutFee(t *testing.T) {
	d := dunningFixture(1)
	d.FeeCents = 0
	out, err := DunningPDF(Provider{Name: "Lebensnah"}, Recipient{Name: "Karl Kunde"}, d)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "Mahngebuehr") {
		t.Error("a letter without fees must not list a fee line")
	}
	if !strings.Contains(string(out), "1.280,00") {
		t.Error("open amount is missing")
	}
}
