package pdf

import (
	"bytes"
	"strings"

	"github.com/go-pdf/fpdf"
)

// Dunning is one dunning letter. FeeCents is the sum of the fees charged up to
// and including this level.
type Dunning struct {
	Level                                  int
	Number                                 string
	InvoiceDate, DueDate, SentAt, Deadline string
	InvoiceCents, FeeCents                 int
}

var dunningTitles = [...]string{"", "Zahlungserinnerung", "1. Mahnung", "2. Mahnung"}

var dunningIntros = [...]string{
	"",
	"bei der Durchsicht unserer Buchhaltung ist uns aufgefallen, dass die unten genannte Rechnung noch nicht beglichen wurde. Möglicherweise haben Sie die Zahlung übersehen.",
	"trotz unserer Zahlungserinnerung konnten wir für die unten genannte Rechnung bisher keinen Zahlungseingang feststellen.",
	"trotz Zahlungserinnerung und 1. Mahnung konnten wir für die unten genannte Rechnung bisher keinen Zahlungseingang feststellen.",
}

// DunningTitle is the heading of the letter for a level, empty outside 1..3.
func DunningTitle(level int) string {
	if level < 1 || level >= len(dunningTitles) {
		return ""
	}
	return dunningTitles[level]
}

func DunningPDF(p Provider, r Recipient, d Dunning) ([]byte, error) {
	doc := fpdf.New("P", "mm", "A4", "")
	// Uncompressed so the text stays searchable in tests and archives.
	doc.SetCompression(false)
	tr := doc.UnicodeTranslatorFromDescriptor("")
	sanitize := func(v string) string { return tr(clean(v)) }
	doc.SetMargins(20, 18, 20)
	doc.SetAutoPageBreak(true, 24)
	title := DunningTitle(d.Level)
	doc.SetTitle(sanitize(title+" "+d.Number), true)
	doc.SetAuthor(sanitize(p.Name), true)
	doc.SetCreator("Matthias API", true)
	doc.AddPage()

	const width = 170.0
	set := func(style string, size float64) { doc.SetFont("Helvetica", style, size) }
	line := func(w, h float64, s, align string, ln int) {
		doc.CellFormat(w, h, sanitize(s), "", ln, align, false, 0, "")
	}
	paragraph := func(s string) { doc.MultiCell(width, 5, sanitize(s), "", "L", false) }

	set("B", 16)
	line(width, 9, p.Name, "L", 1)
	set("", 9)
	line(width, 5, p.Street, "L", 1)
	line(width, 5, strings.TrimSpace(p.Zip+" "+p.City), "L", 1)
	line(width, 5, p.Phone, "L", 1)
	line(width, 5, p.Email, "L", 1)
	doc.Ln(8)

	set("", 10)
	line(width, 5, r.Name, "L", 1)
	line(width, 5, r.Street, "L", 1)
	line(width, 5, strings.TrimSpace(r.Zip+" "+r.City), "L", 1)
	doc.Ln(8)
	line(width, 5, strings.TrimSpace(p.City+", "+d.SentAt), "R", 1)
	doc.Ln(6)

	set("B", 15)
	line(width, 9, title, "L", 1)
	set("B", 11)
	line(width, 6, "zur Rechnung "+d.Number+" vom "+d.InvoiceDate, "L", 1)
	doc.Ln(5)

	set("", 10)
	paragraph("Sehr geehrte Damen und Herren,")
	doc.Ln(3)
	paragraph(dunningIntros[d.Level])
	doc.Ln(4)

	row := func(label, value string, bold bool) {
		style := ""
		if bold {
			style = "B"
		}
		set(style, 10)
		line(70, 6.5, label, "L", 0)
		line(30, 6.5, value, "R", 0)
		line(15, 6.5, "EUR", "L", 1)
	}
	row("Rechnungsbetrag", formatMoney(d.InvoiceCents), false)
	if d.FeeCents > 0 {
		row("Mahngebühren", formatMoney(d.FeeCents), false)
	}
	row("Offener Betrag", formatMoney(d.InvoiceCents+d.FeeCents), true)
	doc.Ln(2)
	set("", 10)
	line(70, 6, "Ursprünglich fällig am", "L", 0)
	line(100, 6, d.DueDate, "L", 1)
	doc.Ln(4)

	set("", 10)
	paragraph("Bitte überweisen Sie den offenen Betrag bis zum " + d.Deadline + " unter Angabe der Rechnungsnummer.")
	if d.Level == len(dunningTitles)-1 {
		doc.Ln(3)
		paragraph("Sollte der Betrag bis dahin nicht bei uns eingehen, behalten wir uns weitere Schritte vor.")
	}
	doc.Ln(3)
	paragraph("Sollten Sie die Zahlung bereits veranlasst haben, betrachten Sie dieses Schreiben bitte als gegenstandslos.")
	doc.Ln(6)
	paragraph("Mit freundlichen Grüßen")
	doc.Ln(2)
	paragraph(p.Name)

	doc.SetAutoPageBreak(false, 0)
	doc.SetY(-25)
	set("", 8)
	doc.SetTextColor(110, 110, 110)
	line(0, 5, p.Name+" · "+p.Street+" · "+strings.TrimSpace(p.Zip+" "+p.City)+" · Steuernummer "+p.TaxID, "L", 0)

	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
