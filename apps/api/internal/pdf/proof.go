package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
)

// ProofVisit is one completed visit on a Leistungsnachweis. Signature holds
// the PNG the client signed at check-out, empty when nobody signed. Manual
// and Corrected say the office entered the visit or set its times. Outage
// marks a visit the client cancelled on the day: it took place on no clock
// time and nobody signs it. DoubleStaffed marks a visit two carers served
// together; each of them has a row of their own.
type ProofVisit struct {
	Date, Start, End  string
	Minutes           int
	Service, Employee string
	Manual, Corrected bool
	Outage            bool
	DoubleStaffed     bool
	Signature         []byte

	// PairKey is the same for the visits of one double-staffed pair, which the
	// Monatsblatt shows as one entry. BilledMinutes is what the invoice bills
	// for the visit, zero when the quarter hour rule decides. Travel counts the
	// Anfahrtspauschalen billed for the visit.
	PairKey       string
	BilledMinutes int
	Travel        int

	// AgreedService and AgreedCents name the add-on and the amount the client
	// agreed on, when the Anfahrtspauschale of the visit was billed at it.
	AgreedService string
	AgreedCents   int

	// Category is the service type's category; it decides the Vertragsgrundlage.
	// Private marks a visit billed to the client herself.
	Category string
	Private  bool
}

// serviceText is the service with a note when the office set the times or the
// visit was an outage.
func (v ProofVisit) serviceText() string {
	switch {
	case v.Outage:
		return fmt.Sprintf("%s, Ausfall (%d Minuten)", v.Service, billedMinutes(v))
	case v.Manual:
		return v.Service + " (nachgetragen)"
	case v.Corrected:
		return v.Service + " (korrigiert)"
	}
	return v.Service
}

// ServiceProof is the Leistungsnachweis a payer needs for reimbursement under
// § 45b SGB XI: every visit with date, time, duration, service and signature.
type ServiceProof struct {
	Insured       Insured
	PayerName     string
	Period        string
	InvoiceNumber string
	Visits        []ProofVisit

	// From and To are the first and last day of the period. They give the
	// Monatsblatt its day columns; without them the month of the first visit.
	From, To time.Time

	// MonthSignedOn and PaperNoteOn are the days the client signed the whole
	// month or the office noted the signature on paper; zero when neither.
	MonthSignedOn, PaperNoteOn time.Time

	// Assignments are the names of the assignments the client chose with the
	// month's signature; empty when she chose none or was not asked.
	Assignments []string
}

var proofColumns = []struct {
	title string
	width float64
	align string
}{
	{"Datum", 19, "L"}, {"Beginn", 13, "C"}, {"Ende", 13, "C"}, {"Dauer", 14, "R"},
	{"Leistung", 39, "L"}, {"Mitarbeitende", 34, "L"}, {"Unterschrift", 38, "C"},
}

const (
	colDuration  = 3
	colService   = 4
	colEmployee  = 5
	colSignature = 6
)

const (
	proofRowHeight    = 12.0
	proofBottomMargin = 20.0
)

func ServiceProofPDF(p Provider, proof ServiceProof) ([]byte, error) {
	doc := newBlankDocument("Leistungsnachweis "+proof.Insured.Name, p.Name, proofBottomMargin, "L")
	if sheet, ok := newProofSheet(proof); ok {
		doc.SetMargins(sheetMargin, sheetMargin, sheetMargin)
		doc.AddPage()
		doc.SetAutoPageBreak(false, 0)
		drawProofSheet(doc, p, proof, sheet)
		doc.SetAutoPageBreak(true, proofBottomMargin)
		doc.SetMargins(20, 18, 20)
	}
	doc.AddPageFormat("P", fpdf.SizeType{Wd: 210, Ht: 297})
	const width = 170.0
	cell := func(w, h float64, s, border string, ln int, align string, fill bool) {
		doc.CellFormat(w, h, s, border, ln, align, fill, 0, "")
	}

	doc.SetFont(fontFamily, "B", 16)
	cell(width, 9, p.Name, "", 1, "L", false)
	doc.SetFont(fontFamily, "", 9)
	cell(width, 5, p.Street, "", 1, "L", false)
	cell(width, 5, strings.TrimSpace(p.Zip+" "+p.City), "", 1, "L", false)
	cell(width, 5, "IK-Nummer: "+p.IKNumber, "", 1, "L", false)
	doc.Ln(6)

	doc.SetFont(fontFamily, "B", 15)
	cell(width, 9, "Leistungsnachweis", "", 1, "L", false)
	doc.Ln(2)
	in := proof.Insured
	meta := [][2]string{
		{"Versicherte Person", in.Name},
		{"Geburtsdatum", in.BirthDate},
		{"Versichertennummer", in.InsuranceNumber},
		{"Pflegegrad", careLevelText(in.CareLevel)},
		{"Kostenträger", proof.PayerName},
		{"Zeitraum", proof.Period},
		{"Rechnung", proof.InvoiceNumber},
	}
	for _, m := range meta {
		if m[1] == "" {
			continue
		}
		doc.SetFont(fontFamily, "", 9)
		cell(42, 5.5, m[0], "", 0, "L", false)
		doc.SetFont(fontFamily, "B", 9)
		cell(width-42, 5.5, m[1], "", 1, "L", false)
	}
	doc.Ln(5)

	header := func() {
		doc.SetFont(fontFamily, "B", 9)
		doc.SetFillColor(238, 242, 241)
		for _, c := range proofColumns {
			cell(c.width, 7, c.title, "1", 0, c.align, true)
		}
		doc.Ln(-1)
		doc.SetFont(fontFamily, "", 8.5)
	}
	header()
	if len(proof.Visits) == 0 {
		cell(width, 8, "Keine abgeschlossenen Einsätze im Zeitraum.", "1", 1, "C", false)
	}
	total := 0
	_, pageHeight := doc.GetPageSize()
	for i, v := range proof.Visits {
		// The signature is drawn at absolute coordinates, so the page break
		// must happen before the row starts, not inside it.
		if doc.GetY()+proofRowHeight > pageHeight-proofBottomMargin {
			doc.AddPage()
			header()
		}
		total += v.Minutes
		values := []string{v.Date, v.Start, v.End, formatDuration(v.Minutes)}
		for j, s := range values {
			cell(proofColumns[j].width, proofRowHeight, s, "1", 0, proofColumns[j].align, false)
		}
		wrappedCell(doc, proofColumns[colService].width, v.serviceText())
		employeeCell(doc, proofColumns[colEmployee].width, v.Employee, v.DoubleStaffed)
		sig := proofColumns[colSignature]
		x, y := doc.GetX(), doc.GetY()
		label := "–"
		if !v.Outage {
			label = signatureCell(doc, v.Signature, fmt.Sprintf("sig%d", i), x, y, sig.width)
		}
		cell(sig.width, proofRowHeight, label, "1", 1, sig.align, false)
	}
	doc.SetFont(fontFamily, "B", 9)
	// The total sits under the duration column.
	labelWidth := 0.0
	for _, c := range proofColumns[:colDuration] {
		labelWidth += c.width
	}
	durationWidth := proofColumns[colDuration].width
	cell(labelWidth, 8, Einsaetze(len(proof.Visits)), "1", 0, "L", false)
	cell(durationWidth, 8, formatDuration(total), "1", 0, "R", false)
	cell(width-labelWidth-durationWidth, 8, "", "1", 1, "L", false)
	doc.Ln(10)

	// Room for one signature on paper covering the whole period.
	if doc.GetY()+38 > pageHeight-proofBottomMargin {
		doc.AddPage()
	}
	doc.SetFont(fontFamily, "", 9)
	doc.MultiCell(width, 5, "Hiermit bestätige ich, dass die oben aufgeführten Leistungen erbracht wurden.", "", "L", false)
	doc.Ln(14)
	y := doc.GetY()
	doc.Line(20, y, 95, y)
	doc.Line(115, y, 190, y)
	doc.SetFont(fontFamily, "", 8)
	cell(95, 5, "Ort, Datum, Unterschrift versicherte Person", "", 0, "L", false)
	cell(75, 5, "Ort, Datum, Unterschrift Leistungserbringer", "", 1, "L", false)
	cell(95, 4, "oder bevollmächtigte Person", "", 1, "L", false)

	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// wrappedCell prints s on up to two lines in a bordered row cell and moves
// right, like CellFormat with ln 0.
func wrappedCell(doc *fpdf.Fpdf, width float64, s string) {
	drawCell(doc, width, fitLines(doc, width, s, 2))
}

// employeeCell is the carer's name, followed by a line of its own when a
// colleague served the visit too, so a long name cannot push the note out.
func employeeCell(doc *fpdf.Fpdf, width float64, name string, doubleStaffed bool) {
	if !doubleStaffed {
		wrappedCell(doc, width, name)
		return
	}
	drawCell(doc, width, append(fitLines(doc, width, name, 2), "Doppelbesetzung"))
}

// fitLines wraps s to width and cuts it to max lines, the last one ending in an ellipsis.
func fitLines(doc *fpdf.Fpdf, width float64, s string, max int) []string {
	const pad = 1.0
	lines := doc.SplitText(s, width-2*pad)
	if len(lines) > max {
		cut := []rune(strings.TrimSpace(lines[max-1]))
		for len(cut) > 0 && doc.GetStringWidth(string(cut)+"…") > width-2*pad {
			cut = cut[:len(cut)-1]
		}
		lines = append(lines[:max-1:max-1], string(cut)+"…")
	}
	return lines
}

// drawCell frames a cell of the proof's row height and centres lines in it.
func drawCell(doc *fpdf.Fpdf, width float64, lines []string) {
	const lineHeight = 4.0
	x, y := doc.GetX(), doc.GetY()
	doc.Rect(x, y, width, proofRowHeight, "D")
	top := y + (proofRowHeight-lineHeight*float64(len(lines)))/2
	for i, l := range lines {
		doc.SetXY(x, top+lineHeight*float64(i))
		doc.CellFormat(width, lineHeight, l, "", 0, "L", false, 0, "")
	}
	doc.SetXY(x+width, y)
}

// signatureCell draws the signature inside the cell at x, y and returns the
// text the cell shows instead, if any.
func signatureCell(doc *fpdf.Fpdf, signature []byte, name string, x, y, width float64) string {
	if len(signature) == 0 {
		return "nicht unterschrieben"
	}
	b, ok := registerSignature(doc, signature, name)
	if !ok {
		return "Unterschrift nicht lesbar"
	}
	const pad = 1.0
	drawSignature(doc, name, b, x+pad, y+pad, width-2*pad, proofRowHeight-2*pad)
	return ""
}

// registerSignature makes the PNG known to the document under name and
// returns its size. Re-encoding drops what fpdf cannot read, such as
// interlacing.
func registerSignature(doc *fpdf.Fpdf, signature []byte, name string) (image.Rectangle, bool) {
	img, err := png.Decode(bytes.NewReader(signature))
	if err != nil {
		return image.Rectangle{}, false
	}
	var clean bytes.Buffer
	if err := png.Encode(&clean, img); err != nil {
		return image.Rectangle{}, false
	}
	doc.RegisterImageOptionsReader(name, fpdf.ImageOptions{ImageType: "PNG"}, &clean)
	if doc.Err() {
		doc.ClearError()
		return image.Rectangle{}, false
	}
	return img.Bounds(), true
}

// drawSignature fits the registered image into a box centred on x, y.
func drawSignature(doc *fpdf.Fpdf, name string, b image.Rectangle, x, y, boxW, boxH float64) {
	w, h := boxW, boxW*float64(b.Dy())/float64(b.Dx())
	if h > boxH {
		w, h = boxH*float64(b.Dx())/float64(b.Dy()), boxH
	}
	doc.ImageOptions(name, x+(boxW-w)/2, y+(boxH-h)/2, w, h, false, fpdf.ImageOptions{ImageType: "PNG"}, 0, "")
}

func formatDuration(minutes int) string {
	return fmt.Sprintf("%d:%02d", minutes/60, minutes%60)
}

// Einsaetze counts visits in German: "1 Einsatz", "2 Einsätze".
func Einsaetze(n int) string {
	if n == 1 {
		return "1 Einsatz"
	}
	return fmt.Sprintf("%d Einsätze", n)
}

func careLevelText(level int) string {
	if level == 0 {
		return ""
	}
	return fmt.Sprint(level)
}
