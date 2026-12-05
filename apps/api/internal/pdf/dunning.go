package pdf

import (
	"bytes"
	"strings"
)

// Dunning is one dunning letter. FeeCents is the sum of the fees charged up to
// and including this level. A public payer (Pflegekasse, Sozialamt) gets
// payment reminders instead of dunning letters.
type Dunning struct {
	Level                                  int
	Number                                 string
	InvoiceDate, DueDate, SentAt, Deadline string
	InvoiceCents, FeeCents                 int
	PublicPayer                            bool
	// PaidCents and CutCents were already booked against the invoice.
	PaidCents, CutCents int
}

const lastDunningLevel = 3

var dunningTitles = [...]string{"", "Zahlungserinnerung", "1. Mahnung", "2. Mahnung"}

var dunningIntros = [...]string{
	"",
	"bei der Durchsicht unserer Buchhaltung ist uns aufgefallen, dass die unten genannte Rechnung noch nicht beglichen wurde. Möglicherweise haben Sie die Zahlung übersehen.",
	"trotz unserer Zahlungserinnerung konnten wir für die unten genannte Rechnung bisher keinen Zahlungseingang feststellen.",
	"trotz Zahlungserinnerung und 1. Mahnung konnten wir für die unten genannte Rechnung bisher keinen Zahlungseingang feststellen.",
}

var reminderTitles = [...]string{"", "Zahlungserinnerung", "2. Zahlungserinnerung", "3. Zahlungserinnerung"}

var reminderIntros = [...]string{
	"",
	dunningIntros[1],
	"wir hatten Sie bereits an die unten genannte Rechnung erinnert, konnten bisher aber keinen Zahlungseingang feststellen.",
	"trotz unserer bisherigen Zahlungserinnerungen konnten wir für die unten genannte Rechnung noch keinen Zahlungseingang feststellen. Bitte teilen Sie uns mit, falls Ihnen für die Bearbeitung Unterlagen fehlen.",
}

func DunningPDF(p Provider, r Recipient, d Dunning) ([]byte, error) {
	title, intro := dunningTitles[d.Level], dunningIntros[d.Level]
	if d.PublicPayer {
		title, intro = reminderTitles[d.Level], reminderIntros[d.Level]
	}
	doc := newDocument(title+" "+d.Number, p.Name, 24)

	const width = 170.0
	set := func(style string, size float64) { doc.SetFont(fontFamily, style, size) }
	line := func(w, h float64, s, align string, ln int) {
		doc.CellFormat(w, h, s, "", ln, align, false, 0, "")
	}
	paragraph := func(s string) { doc.MultiCell(width, 5, s, "", "L", false) }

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
	paragraph(intro)
	doc.Ln(4)

	row := func(label, value string, bold bool) {
		style := ""
		if bold {
			style = "B"
		}
		set(style, 10)
		line(70, 6.5, label, "L", 0)
		line(30, 6.5, value, "R", 0)
		line(15, 6.5, "€", "L", 1)
	}
	row("Rechnungsbetrag", formatMoney(d.InvoiceCents), false)
	if d.PaidCents > 0 {
		row("Bereits gezahlt", formatMoney(-d.PaidCents), false)
	}
	if d.CutCents > 0 {
		row("Gekürzt", formatMoney(-d.CutCents), false)
	}
	if d.FeeCents > 0 {
		row("Mahngebühren", formatMoney(d.FeeCents), false)
	}
	row("Offener Betrag", formatMoney(d.InvoiceCents-d.PaidCents-d.CutCents+d.FeeCents), true)
	doc.Ln(2)
	set("", 10)
	line(70, 6, "Ursprünglich fällig am", "L", 0)
	line(100, 6, d.DueDate, "L", 1)
	doc.Ln(4)

	set("", 10)
	paragraph("Bitte überweisen Sie den offenen Betrag bis zum " + d.Deadline + " unter Angabe der Rechnungsnummer.")
	if d.Level == lastDunningLevel && !d.PublicPayer {
		doc.Ln(3)
		paragraph("Sollte der Betrag bis dahin nicht bei uns eingehen, behalten wir uns weitere Schritte vor.")
	}
	doc.Ln(3)
	writeBankDetails(doc, p, width)
	doc.Ln(3)
	paragraph("Sollten Sie die Zahlung bereits veranlasst haben, betrachten Sie dieses Schreiben bitte als gegenstandslos.")
	doc.Ln(6)
	paragraph("Mit freundlichen Grüßen")
	doc.Ln(2)
	paragraph(p.Name)

	writePageFooter(doc, p, width)

	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
