package pdf

import (
	"strings"

	"github.com/go-pdf/fpdf"
)

// HasBankDetails reports whether the provider can print a usable bank line.
func (p Provider) HasBankDetails() bool {
	return p.IBAN != "" && p.AccountHolder != ""
}

// formatIBAN groups an IBAN in blocks of four characters for reading.
func formatIBAN(iban string) string {
	var b strings.Builder
	for i, c := range iban {
		if i > 0 && i%4 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(c)
	}
	return b.String()
}

// bankLines lists the lines of the bank block, or a single notice when the
// tenant has not entered bank details yet.
func bankLines(p Provider) []string {
	if !p.HasBankDetails() {
		return []string{"Bankverbindung nicht hinterlegt."}
	}
	lines := []string{"Bankverbindung", "Kontoinhaber: " + p.AccountHolder}
	if p.BankName != "" {
		lines = append(lines, "Bank: "+p.BankName)
	}
	lines = append(lines, "IBAN: "+formatIBAN(p.IBAN))
	if p.BIC != "" {
		lines = append(lines, "BIC: "+p.BIC)
	}
	return lines
}

func writeBankDetails(doc *fpdf.Fpdf, p Provider, width float64) {
	for _, l := range bankLines(p) {
		doc.CellFormat(width, 5, l, "", 1, "L", false, 0, "")
	}
}

// writePageFooter prints the letterhead line and the tenant's footer text at
// the bottom of the current page.
func writePageFooter(doc *fpdf.Fpdf, p Provider, width float64) {
	doc.SetAutoPageBreak(false, 0)
	doc.SetY(-25)
	doc.SetFont(fontFamily, "", 8)
	doc.SetTextColor(110, 110, 110)
	doc.CellFormat(width, 5, p.Name+" · "+p.Street+" · "+strings.TrimSpace(p.Zip+" "+p.City)+" · Steuernummer "+p.TaxID, "", 1, "L", false, 0, "")
	if p.InvoiceFooter != "" {
		doc.MultiCell(width, 3.6, p.InvoiceFooter, "", "L", false)
	}
}
