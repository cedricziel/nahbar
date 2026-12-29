package pdf

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/go-pdf/fpdf"
)

type TravelTrip struct {
	Date, From, To string
	Km             float64
	AmountCents    int
}

// NoRate is the RateCents of a statement without reimbursed kilometres.
const NoRate = -1

// TravelStatement is an approved monthly travel cost statement. RateCents is
// zero when the trips use different rates.
type TravelStatement struct {
	Employee, CostCenter, Period, ApprovedAt string
	RateCents                                int
	TotalKm                                  float64
	TotalCents                               int
	Trips                                    []TravelTrip
	// Signature is the PNG the employee signed with and SignedAt the day,
	// both empty before the signature.
	Signature []byte
	SignedAt  string
}

func TravelStatementPDF(p Provider, st TravelStatement) ([]byte, error) {
	doc := newDocument("Fahrtkostenabrechnung "+st.Employee, p.Name, 20)

	const width = 170.0
	cell := func(w, h float64, s, border string, ln int, align string, fill bool) {
		doc.CellFormat(w, h, s, border, ln, align, fill, 0, "")
	}

	doc.SetFont(fontFamily, "B", 16)
	cell(width, 9, p.Name, "", 1, "L", false)
	doc.SetFont(fontFamily, "", 9)
	cell(width, 5, p.Street, "", 1, "L", false)
	cell(width, 5, strings.TrimSpace(p.Zip+" "+p.City), "", 1, "L", false)
	doc.Ln(8)

	doc.SetFont(fontFamily, "B", 15)
	cell(width, 9, "Fahrtkostenabrechnung", "", 1, "L", false)
	doc.Ln(2)
	meta := [][2]string{
		{"Mitarbeiter", st.Employee},
		{"Kostenstelle", st.CostCenter},
		{"Zeitraum", st.Period},
		{"Kilometersatz", rateText(st.RateCents)},
		{"Freigabedatum", st.ApprovedAt},
	}
	for _, m := range meta {
		doc.SetFont(fontFamily, "", 9)
		cell(42, 5.5, m[0], "", 0, "L", false)
		doc.SetFont(fontFamily, "B", 9)
		cell(width-42, 5.5, m[1], "", 1, "L", false)
	}
	doc.Ln(5)

	columns := []struct {
		title string
		width float64
		align string
	}{{"Datum", 24, "L"}, {"Von", 51, "L"}, {"Nach", 51, "L"}, {"km", 18, "R"}, {"Betrag", 26, "R"}}
	doc.SetFont(fontFamily, "B", 9)
	doc.SetFillColor(238, 242, 241)
	for _, c := range columns {
		cell(c.width, 7, c.title, "1", 0, c.align, true)
	}
	doc.Ln(-1)
	doc.SetFont(fontFamily, "", 9)
	for _, t := range st.Trips {
		for i, v := range []string{t.Date, truncate(t.From, 28), truncate(t.To, 28), formatKm(t.Km), formatMoney(t.AmountCents)} {
			cell(columns[i].width, 6.5, v, "LR", 0, columns[i].align, false)
		}
		doc.Ln(-1)
	}
	doc.SetFont(fontFamily, "B", 10)
	cell(126, 8, "Summe", "LRTB", 0, "R", false)
	cell(18, 8, formatKm(st.TotalKm), "LRTB", 0, "R", false)
	cell(26, 8, formatMoney(st.TotalCents)+" €", "LRTB", 1, "R", false)
	doc.Ln(8)
	travelConfirmation(doc, st, width)
	doc.Ln(8)
	doc.SetFont(fontFamily, "", 8)
	doc.MultiCell(width, 4.5, "Interne Erstattung an Mitarbeitende, nicht auf Kunden- oder Kostenträgerrechnungen umlegbar.", "", "L", false)

	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// travelConfirmation is the employee's confirmation under the totals: her
// signature with name and date, or an empty line to sign on paper.
func travelConfirmation(doc *fpdf.Fpdf, st TravelStatement, width float64) {
	const (
		signatureHeight = 18.0
		blockHeight     = 12 + signatureHeight + 12
		bottomMargin    = 20.0
	)
	if _, pageHeight := doc.GetPageSize(); doc.GetY()+blockHeight > pageHeight-bottomMargin {
		doc.AddPage()
	}
	doc.SetFont(fontFamily, "", 9)
	doc.MultiCell(width, 5, "Ich bestätige, dass ich die aufgeführten Fahrten dienstlich durchgeführt habe.", "", "L", false)
	doc.Ln(2)
	x, y := doc.GetX(), doc.GetY()
	caption := "Unterschrift der Mitarbeiterin / des Mitarbeiters"
	if st.SignedAt != "" {
		caption = st.Employee + ", " + st.SignedAt
		if len(st.Signature) == 0 {
			// The image was erased with the employee's data; the date stays.
		} else if b, ok := registerSignature(doc, st.Signature, "travelSignature"); ok {
			drawSignature(doc, "travelSignature", b, x, y, 75, signatureHeight)
		} else {
			doc.SetFont(fontFamily, "", 9)
			doc.CellFormat(75, signatureHeight, "Unterschrift nicht lesbar", "", 0, "L", false, 0, "")
		}
	}
	doc.Line(x, y+signatureHeight, x+75, y+signatureHeight)
	doc.SetXY(x, y+signatureHeight+1)
	doc.SetFont(fontFamily, "", 8)
	doc.CellFormat(width, 5, caption, "", 1, "L", false, 0, "")
}

func rateText(cents int) string {
	switch cents {
	case 0:
		return "gemischt"
	case NoRate:
		return "–"
	}
	return formatMoney(cents) + " € / km"
}

func formatKm(km float64) string {
	return strings.ReplaceAll(fmt.Sprintf("%.1f", km), ".", ",")
}

func truncate(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}
