package pdf

import (
	"bytes"
)

// SheetSection is one block of the personnel sheet: a title and its
// label/value pairs, in the order they are printed.
type SheetSection struct {
	Title  string
	Fields [][2]string
}

// SheetWage is one row of the wage history table; the cells are printed as given.
type SheetWage struct {
	ValidFrom, Hourly, Allowance, Total, Monthly string
}

// PersonnelSheet is the personnel sheet of one employee for the tax adviser.
// AsOf is the day of the export.
type PersonnelSheet struct {
	Employee, AsOf string
	Sections       []SheetSection
	Wages          []SheetWage
}

// PersonnelSheetPDF renders the sheet. The sections are printed as they come;
// the wage history follows them.
func PersonnelSheetPDF(p Provider, s PersonnelSheet) ([]byte, error) {
	doc := newDocument("Personalbogen "+s.Employee, p.Name, 20)

	const width = 170.0
	cell := func(w, h float64, text, border string, ln int, align string, fill bool) {
		doc.CellFormat(w, h, text, border, ln, align, fill, 0, "")
	}

	doc.SetFont(fontFamily, "B", 16)
	cell(width, 9, p.Name, "", 1, "L", false)
	doc.Ln(4)
	doc.SetFont(fontFamily, "B", 15)
	cell(width, 9, "Personalbogen", "", 1, "L", false)
	doc.SetFont(fontFamily, "", 10)
	cell(width, 6, s.Employee+", Stand "+s.AsOf, "", 1, "L", false)
	doc.Ln(4)

	for _, section := range s.Sections {
		doc.SetFont(fontFamily, "B", 11)
		doc.SetFillColor(238, 242, 241)
		cell(width, 7, section.Title, "", 1, "L", true)
		doc.Ln(1)
		for _, f := range section.Fields {
			doc.SetFont(fontFamily, "", 9)
			cell(62, 5.5, f[0], "", 0, "L", false)
			doc.SetFont(fontFamily, "B", 9)
			cell(width-62, 5.5, truncate(f[1], 60), "", 1, "L", false)
		}
		doc.Ln(4)
	}

	if len(s.Wages) > 0 {
		columns := []struct {
			title string
			width float64
		}{{"Gültig ab", 28}, {"Grundlohn", 36}, {"Zulage § 45b", 36}, {"Gesamtstundenlohn", 40}, {"Monatsgehalt", 30}}
		doc.SetFont(fontFamily, "B", 9)
		doc.SetFillColor(238, 242, 241)
		for _, c := range columns {
			cell(c.width, 7, c.title, "1", 0, "L", true)
		}
		doc.Ln(-1)
		doc.SetFont(fontFamily, "", 9)
		for _, w := range s.Wages {
			for i, v := range []string{w.ValidFrom, w.Hourly, w.Allowance, w.Total, w.Monthly} {
				cell(columns[i].width, 6.5, v, "LRB", 0, "L", false)
			}
			doc.Ln(-1)
		}
	}

	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
