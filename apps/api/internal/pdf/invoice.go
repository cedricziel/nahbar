// Package pdf renders invoice, dunning and travel cost documents with fpdf and
// an embedded UTF-8 font.
package pdf

import (
	"bytes"
	"fmt"
	"strings"
)

type Provider struct {
	Name     string
	Street   string
	Zip      string
	City     string
	Phone    string
	Email    string
	TaxID    string
	IKNumber string

	AccountHolder string
	IBAN          string // stored without spaces
	BIC           string
	BankName      string
	InvoiceFooter string
}

type Recipient struct {
	Name   string
	Street string
	Zip    string
	City   string
}

// Insured is the client a payer is billed for under § 45b SGB XI.
type Insured struct {
	Name            string
	BirthDate       string
	InsuranceNumber string
	CareLevel       int
}

type Line struct {
	Description string
	Hours       float64
	// Visits is the count of a flat line, billed per visit; the line shows it
	// instead of hours. Flat marks such a line.
	Visits         int
	Flat           bool
	UnitPriceCents int
	AmountCents    int
}

type Invoice struct {
	Number      string
	Status      string
	Date        string
	DueDate     string
	PeriodStart string
	PeriodEnd   string
	Lines       []Line
	TotalCents  int
	Note        string
	Insured     *Insured // nil on private invoices
	// ContractBasis is the Vertragsgrundlage, see ContractBasis; the invoice
	// shows it when it is set.
	ContractBasis []string
}

func InvoicePDF(p Provider, r Recipient, inv Invoice) ([]byte, error) {
	doc := newDocument("Rechnung "+inv.Number, p.Name, 24)

	width := 170.0
	set := func(style string, size float64) {
		doc.SetFont(fontFamily, style, size)
	}
	text := func(w, h float64, s, align string, ln int) {
		doc.CellFormat(w, h, s, "", ln, align, false, 0, "")
	}

	set("B", 16)
	text(width, 9, p.Name, "L", 1)
	set("", 9)
	text(width, 5, p.Street, "L", 1)
	text(width, 5, strings.TrimSpace(p.Zip+" "+p.City), "L", 1)
	text(width, 5, strings.TrimSpace(p.Phone), "L", 1)
	text(width, 5, strings.TrimSpace(p.Email), "L", 1)
	doc.Ln(6)

	set("B", 10)
	text(width, 6, "Rechnungsempfänger", "L", 1)
	set("", 10)
	text(width, 5, r.Name, "L", 1)
	text(width, 5, r.Street, "L", 1)
	text(width, 5, strings.TrimSpace(r.Zip+" "+r.City), "L", 1)
	basis := strings.Join(inv.ContractBasis, ", ")
	if inv.Insured == nil && basis != "" {
		set("", 9)
		text(width, 5, "Vertragsgrundlage: "+basis, "L", 1)
	}
	doc.Ln(9)

	if in := inv.Insured; in != nil {
		set("B", 10)
		text(width, 6, "Versicherte Person", "L", 1)
		set("", 10)
		text(width, 5, in.Name+", geb. "+in.BirthDate, "L", 1)
		text(width, 5, "Versichertennummer: "+in.InsuranceNumber, "L", 1)
		text(width, 5, fmt.Sprintf("Pflegegrad %d", in.CareLevel), "L", 1)
		set("", 9)
		if basis != "" {
			text(width, 5, "Vertragsgrundlage: "+basis, "L", 1)
		}
		text(width, 5, "Abrechnung aufgrund Abtretungserklärung", "L", 1)
		doc.Ln(6)
	}

	set("B", 15)
	title := "Rechnung"
	if inv.Status == "draft" {
		title = "Rechnungsentwurf"
	}
	text(width, 9, title, "L", 1)
	if inv.Number != "" {
		set("B", 11)
		text(width, 6, "Nummer: "+inv.Number, "L", 1)
	}
	doc.Ln(3)

	set("", 9)
	meta := [][2]string{
		{"Rechnungsdatum", inv.Date},
		{"Leistungszeitraum", strings.TrimSpace(inv.PeriodStart + " – " + inv.PeriodEnd)},
		{"Steuernummer", p.TaxID},
		{"IK-Nummer", p.IKNumber},
		{"Zahlungsziel", inv.DueDate},
	}
	for _, m := range meta {
		set("", 9)
		doc.CellFormat(42, 5.5, m[0], "", 0, "L", false, 0, "")
		set("B", 9)
		doc.CellFormat(width-42, 5.5, m[1], "", 1, "L", false, 0, "")
	}
	doc.Ln(5)

	// Line table
	set("B", 9)
	doc.SetFillColor(238, 242, 241)
	doc.CellFormat(12, 7, "Pos", "1", 0, "C", true, 0, "")
	doc.CellFormat(84, 7, "Leistung", "1", 0, "L", true, 0, "")
	doc.CellFormat(24, 7, "Menge", "1", 0, "R", true, 0, "")
	doc.CellFormat(25, 7, "Satz", "1", 0, "R", true, 0, "")
	doc.CellFormat(25, 7, "Betrag", "1", 1, "R", true, 0, "")

	set("", 9)
	for i, l := range inv.Lines {
		desc := truncate(l.Description, 46)
		doc.CellFormat(12, 7, fmt.Sprintf("%d", i+1), "LR", 0, "C", false, 0, "")
		doc.CellFormat(84, 7, desc, "LR", 0, "L", false, 0, "")
		quantity, unit := formatHours(l.Hours), " € / Std."
		if l.Flat {
			quantity, unit = Einsaetze(l.Visits), " € / Einsatz"
		}
		doc.CellFormat(24, 7, quantity, "LR", 0, "R", false, 0, "")
		doc.CellFormat(25, 7, formatMoney(l.UnitPriceCents)+unit, "LR", 0, "R", false, 0, "")
		doc.CellFormat(25, 7, formatMoney(l.AmountCents), "LR", 1, "R", false, 0, "")
	}
	set("B", 10)
	doc.CellFormat(120, 8, "Gesamtbetrag", "LRB", 0, "R", false, 0, "")
	doc.CellFormat(25, 8, "€", "LRB", 0, "R", false, 0, "")
	doc.CellFormat(25, 8, formatMoney(inv.TotalCents), "LRB", 1, "R", false, 0, "")
	doc.Ln(2)
	doc.CellFormat(0, 7, "Gesamtbetrag: "+formatMoney(inv.TotalCents)+" €", "", 1, "R", false, 0, "")
	doc.Ln(5)

	set("", 9)
	if inv.Note != "" {
		doc.MultiCell(width, 5, inv.Note, "", "L", false)
		doc.Ln(2)
	}
	doc.MultiCell(width, 5, "Zahlbar innerhalb von 14 Tagen nach Rechnungsdatum ohne Abzug"+
		dueSuffix(inv.DueDate)+".", "", "L", false)
	doc.Ln(3)
	writeBankDetails(doc, p, width)
	doc.Ln(3)
	doc.MultiCell(width, 5, "Hinweis: Die Leistungen sind gemäß § 4 Nr. 16g UStG von der Umsatzsteuer befreit.", "", "L", false)

	writePageFooter(doc, p, width)

	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func dueSuffix(due string) string {
	if due == "" {
		return ""
	}
	return ", fällig bis " + due
}

func formatHours(h float64) string {
	return strings.Replace(fmt.Sprintf("%.2f", h), ".", ",", 1)
}

func formatMoney(cents int) string {
	neg := cents < 0
	if neg {
		cents = -cents
	}
	whole := cents / 100
	frac := cents % 100
	digits := fmt.Sprintf("%d", whole)
	var b strings.Builder
	start := len(digits) % 3
	if start == 0 {
		start = 3
	}
	for i := 0; i < len(digits); i++ {
		if i > 0 && (i-start)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteByte(digits[i])
	}
	out := b.String() + fmt.Sprintf(",%02d", frac)
	if neg {
		return "-" + out
	}
	return out
}
