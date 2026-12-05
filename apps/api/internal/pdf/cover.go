package pdf

import (
	"bytes"
	"fmt"
	"strings"
)

// BillingCover is the first page of a payer's monthly bundle.
type BillingCover struct {
	Payer  Recipient
	Period string
	Items  []CoverItem
}

type CoverItem struct {
	Number          string
	Client          string
	InsuranceNumber string
	AmountCents     int
}

// BillingCoverPDF lists the invoices a bundle holds and their total.
func BillingCoverPDF(p Provider, c BillingCover) ([]byte, error) {
	doc := newDocument("Sammelabrechnung "+c.Period, p.Name, 24)
	const width = 170.0
	set := func(style string, size float64) { doc.SetFont(fontFamily, style, size) }
	text := func(w, h float64, s, align string, ln int) { doc.CellFormat(w, h, s, "", ln, align, false, 0, "") }

	set("B", 14)
	text(width, 8, p.Name, "L", 1)
	set("", 9)
	text(width, 5, strings.TrimSpace(p.Street+", "+p.Zip+" "+p.City), "L", 1)
	if p.IKNumber != "" {
		text(width, 5, "IK-Nummer: "+p.IKNumber, "L", 1)
	}
	doc.Ln(8)

	set("", 10)
	text(width, 5, c.Payer.Name, "L", 1)
	text(width, 5, c.Payer.Street, "L", 1)
	text(width, 5, strings.TrimSpace(c.Payer.Zip+" "+c.Payer.City), "L", 1)
	doc.Ln(10)

	set("B", 15)
	text(width, 9, "Sammelabrechnung "+c.Period, "L", 1)
	set("", 10)
	total := 0
	for _, it := range c.Items {
		total += it.AmountCents
	}
	count := fmt.Sprintf("%d Rechnungen", len(c.Items))
	if len(c.Items) == 1 {
		count = "1 Rechnung"
	}
	text(width, 6, count+" mit Leistungsnachweisen nach § 45b SGB XI", "L", 1)
	doc.Ln(4)

	set("B", 9)
	doc.SetFillColor(238, 242, 241)
	doc.CellFormat(35, 7, "Rechnung", "1", 0, "L", true, 0, "")
	doc.CellFormat(70, 7, "Versicherte Person", "1", 0, "L", true, 0, "")
	doc.CellFormat(35, 7, "Versichertennr.", "1", 0, "L", true, 0, "")
	doc.CellFormat(30, 7, "Betrag", "1", 1, "R", true, 0, "")
	set("", 9)
	for _, it := range c.Items {
		doc.CellFormat(35, 7, it.Number, "1", 0, "L", false, 0, "")
		doc.CellFormat(70, 7, truncate(it.Client, 38), "1", 0, "L", false, 0, "")
		doc.CellFormat(35, 7, it.InsuranceNumber, "1", 0, "L", false, 0, "")
		doc.CellFormat(30, 7, formatMoney(it.AmountCents)+" €", "1", 1, "R", false, 0, "")
	}
	set("B", 10)
	doc.CellFormat(140, 8, "Gesamtbetrag", "1", 0, "R", false, 0, "")
	doc.CellFormat(30, 8, formatMoney(total)+" €", "1", 1, "R", false, 0, "")

	writePageFooter(doc, p, width)
	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
