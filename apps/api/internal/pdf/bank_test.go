package pdf

import (
	"strings"
	"testing"

	"matthias/api/internal/pdf/pdftest"
)

func withBank(p Provider) Provider {
	p.AccountHolder = "Lebensnah Betreuung GmbH"
	p.IBAN = "DE89370400440532013000"
	p.BIC = "COBADEFFXXX"
	p.BankName = "Commerzbank Köln"
	p.InvoiceFooter = "Geschäftsführung: Erika Muster · Amtsgericht Düsseldorf HRB 12345"
	return p
}

func TestFormatIBANGroupsByFour(t *testing.T) {
	if got := formatIBAN("DE89370400440532013000"); got != "DE89 3704 0044 0532 0130 00" {
		t.Errorf("formatIBAN = %q", got)
	}
}

func TestPDFsPrintTheTenantsBankDetails(t *testing.T) {
	p, r, inv := invoiceFixture()
	invoice, err := InvoicePDF(withBank(p), r, inv)
	if err != nil {
		t.Fatal(err)
	}
	letter, err := DunningPDF(withBank(p), r, dunningFixture(2))
	if err != nil {
		t.Fatal(err)
	}
	for name, doc := range map[string][]byte{"invoice": invoice, "dunning letter": letter} {
		text := pdftest.Text(doc)
		for _, want := range []string{
			"Lebensnah Betreuung GmbH", "DE89 3704 0044 0532 0130 00", "COBADEFFXXX", "Commerzbank Köln",
			"Amtsgericht Düsseldorf HRB 12345",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("%s is missing %q\n%s", name, want, text)
			}
		}
		for _, fake := range []string{"Musterbank", "DE00", "XXXXXXXX "} {
			if strings.Contains(text, fake) {
				t.Errorf("%s still prints placeholder %q", name, fake)
			}
		}
	}
}

func TestPDFsAdmitMissingBankDetails(t *testing.T) {
	p, r, inv := invoiceFixture()
	invoice, err := InvoicePDF(p, r, inv)
	if err != nil {
		t.Fatal(err)
	}
	letter, err := DunningPDF(p, r, dunningFixture(1))
	if err != nil {
		t.Fatal(err)
	}
	for name, doc := range map[string][]byte{"invoice": invoice, "dunning letter": letter} {
		text := pdftest.Text(doc)
		if !strings.Contains(text, "Bankverbindung nicht hinterlegt") {
			t.Errorf("%s must say that the bank details are missing\n%s", name, text)
		}
		if strings.Contains(text, "Musterbank") || strings.Contains(text, "IBAN") {
			t.Errorf("%s shows bank data that does not exist", name)
		}
	}
}
