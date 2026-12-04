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

// TravelStatement is an approved monthly travel cost statement. RateCents is
// zero when the trips use different rates.
type TravelStatement struct {
	Employee, CostCenter, Period, ApprovedAt string
	RateCents                                int
	TotalKm                                  float64
	TotalCents                               int
	Trips                                    []TravelTrip
}

func TravelStatementPDF(p Provider, st TravelStatement) ([]byte, error) {
	doc := fpdf.New("P", "mm", "A4", "")
	// Uncompressed so the text stays searchable in tests and by payroll tooling.
	doc.SetCompression(false)
	tr := doc.UnicodeTranslatorFromDescriptor("")
	sanitize := func(v string) string { return tr(clean(v)) }
	doc.SetMargins(20, 18, 20)
	doc.SetAutoPageBreak(true, 20)
	doc.SetTitle("Fahrtkostenabrechnung "+sanitize(st.Employee), true)
	doc.SetAuthor(sanitize(p.Name), true)
	doc.SetCreator("Matthias API", true)
	doc.AddPage()

	const width = 170.0
	cell := func(w, h float64, s, border string, ln int, align string, fill bool) {
		doc.CellFormat(w, h, sanitize(s), border, ln, align, fill, 0, "")
	}

	doc.SetFont("Helvetica", "B", 16)
	cell(width, 9, p.Name, "", 1, "L", false)
	doc.SetFont("Helvetica", "", 9)
	cell(width, 5, p.Street, "", 1, "L", false)
	cell(width, 5, strings.TrimSpace(p.Zip+" "+p.City), "", 1, "L", false)
	doc.Ln(8)

	doc.SetFont("Helvetica", "B", 15)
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
		doc.SetFont("Helvetica", "", 9)
		cell(42, 5.5, m[0], "", 0, "L", false)
		doc.SetFont("Helvetica", "B", 9)
		cell(width-42, 5.5, m[1], "", 1, "L", false)
	}
	doc.Ln(5)

	columns := []struct {
		title string
		width float64
		align string
	}{{"Datum", 24, "L"}, {"Von", 51, "L"}, {"Nach", 51, "L"}, {"km", 18, "R"}, {"Betrag", 26, "R"}}
	doc.SetFont("Helvetica", "B", 9)
	doc.SetFillColor(238, 242, 241)
	for _, c := range columns {
		cell(c.width, 7, c.title, "1", 0, c.align, true)
	}
	doc.Ln(-1)
	doc.SetFont("Helvetica", "", 9)
	for _, t := range st.Trips {
		for i, v := range []string{t.Date, truncate(t.From, 28), truncate(t.To, 28), formatKm(t.Km), formatMoney(t.AmountCents)} {
			cell(columns[i].width, 6.5, v, "LR", 0, columns[i].align, false)
		}
		doc.Ln(-1)
	}
	doc.SetFont("Helvetica", "B", 10)
	cell(126, 8, "Summe", "LRTB", 0, "R", false)
	cell(18, 8, formatKm(st.TotalKm), "LRTB", 0, "R", false)
	cell(26, 8, formatMoney(st.TotalCents)+" EUR", "LRTB", 1, "R", false)
	doc.Ln(5)
	doc.SetFont("Helvetica", "", 8)
	doc.MultiCell(width, 4.5, sanitize("Interne Erstattung an Mitarbeitende, nicht auf Kunden- oder Kostenträgerrechnungen umlegbar."), "", "L", false)

	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func rateText(cents int) string {
	if cents == 0 {
		return "gemischt"
	}
	return formatMoney(cents) + " EUR / km"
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
