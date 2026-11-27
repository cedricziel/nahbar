// Package pdf renders invoice documents. The prototype uses fpdf with the
// built-in core fonts, so all text is transliterated to cp1252-safe ASCII.
package pdf

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/go-pdf/fpdf"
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
}

type Recipient struct {
	Name   string
	Street string
	Zip    string
	City   string
}

type Line struct {
	Description    string
	Hours          float64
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
}

func InvoicePDF(p Provider, r Recipient, inv Invoice) ([]byte, error) {
	doc := fpdf.New("P", "mm", "A4", "")
	tr := doc.UnicodeTranslatorFromDescriptor("")
	sanitize := func(v string) string { return tr(clean(v)) }
	doc.SetMargins(20, 18, 20)
	doc.SetAutoPageBreak(true, 24)
	doc.SetTitle("Rechnung "+sanitize(inv.Number), true)
	doc.SetAuthor(sanitize(p.Name), true)
	doc.SetCreator("Matthias API", true)
	doc.AddPage()

	width := 170.0
	set := func(style string, size float64) {
		doc.SetFont("Helvetica", style, size)
	}
	text := func(w, h float64, s, align string, ln int) {
		doc.CellFormat(w, h, sanitize(s), "", ln, align, false, 0, "")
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
	doc.Ln(9)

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
		doc.SetFont("Helvetica", "", 9)
		doc.CellFormat(42, 5.5, sanitize(m[0]), "", 0, "L", false, 0, "")
		doc.SetFont("Helvetica", "B", 9)
		doc.CellFormat(width-42, 5.5, sanitize(m[1]), "", 1, "L", false, 0, "")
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
		desc := sanitize(l.Description)
		if len(desc) > 46 {
			desc = desc[:46]
		}
		doc.CellFormat(12, 7, fmt.Sprintf("%d", i+1), "LR", 0, "C", false, 0, "")
		doc.CellFormat(84, 7, desc, "LR", 0, "L", false, 0, "")
		doc.CellFormat(24, 7, formatHours(l.Hours), "LR", 0, "R", false, 0, "")
		doc.CellFormat(25, 7, formatMoney(l.UnitPriceCents)+" / Std.", "LR", 0, "R", false, 0, "")
		doc.CellFormat(25, 7, formatMoney(l.AmountCents), "LR", 1, "R", false, 0, "")
	}
	set("B", 10)
	doc.CellFormat(120, 8, "Gesamtbetrag", "LRB", 0, "R", false, 0, "")
	doc.CellFormat(25, 8, "EUR", "LRB", 0, "R", false, 0, "")
	doc.CellFormat(25, 8, formatMoney(inv.TotalCents), "LRB", 1, "R", false, 0, "")
	doc.Ln(2)
	doc.CellFormat(0, 7, sanitize("Gesamtbetrag: "+formatMoney(inv.TotalCents)+" EUR"), "", 1, "R", false, 0, "")
	doc.Ln(5)

	set("", 9)
	if inv.Note != "" {
		doc.MultiCell(width, 5, sanitize(inv.Note), "", "L", false)
		doc.Ln(2)
	}
	doc.MultiCell(width, 5, sanitize("Zahlbar innerhalb von 14 Tagen nach Rechnungsdatum ohne Abzug"+
		dueSuffix(inv.DueDate)+"."), "", "L", false)
	doc.Ln(3)
	doc.MultiCell(width, 5, sanitize("Bankverbindung: Musterbank Düsseldorf · IBAN DE00 0000 0000 0000 0000 00 · BIC XXXXXXXX"), "", "L", false)
	doc.Ln(3)
	doc.MultiCell(width, 5, sanitize("Hinweis: Die Leistungen sind gemäß § 4 Nr. 16g UStG von der Umsatzsteuer befreit."), "", "L", false)

	doc.SetAutoPageBreak(false, 0)
	doc.SetY(-25)
	set("", 8)
	doc.SetTextColor(110, 110, 110)
	doc.CellFormat(0, 5, sanitize(fmt.Sprintf("%s · %s · %s · Steuernummer %s", p.Name, p.Street, strings.TrimSpace(p.Zip+" "+p.City), p.TaxID)), "", 0, "L", false, 0, "")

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
	return fmt.Sprintf("%.2f", h)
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

// clean keeps the document inside the cp1252 core font range by folding
// common typographic characters and German umlauts to ASCII.
func clean(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case 'ä':
			b.WriteString("ae")
		case 'ö':
			b.WriteString("oe")
		case 'ü':
			b.WriteString("ue")
		case 'Ä':
			b.WriteString("Ae")
		case 'Ö':
			b.WriteString("Oe")
		case 'Ü':
			b.WriteString("Ue")
		case 'ß':
			b.WriteString("ss")
		case '€':
			b.WriteString("EUR")
		case '–', '—', '−':
			b.WriteByte('-')
		case '„', '“', '”', '‚', '‘', '’':
			b.WriteByte('"')
		case '…':
			b.WriteString("...")
		case '\u00a0', '\u202f':
			b.WriteByte(' ')
		default:
			if r == '\n' || r == '\t' || (r >= 32 && r <= 126) {
				b.WriteRune(r)
			} else if r >= 160 && r <= 255 {
				b.WriteRune(r)
			} else {
				b.WriteByte('?')
			}
		}
	}
	return b.String()
}
