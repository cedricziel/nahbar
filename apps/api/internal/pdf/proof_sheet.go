package pdf

import (
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/go-pdf/fpdf"
)

// The Monatsblatt is the first part of every Leistungsnachweis: a landscape
// grid with one column per calendar day, as the payers know it from the old
// paper form. The visit list with the signatures follows as the second part.
const (
	sheetMargin = 10.0
	sheetLabelW = 36.0
	sheetSumW   = 14.0
	sheetHeadH  = 6.0
	sheetLineH  = 3.2
	sheetPad    = 0.9
	sheetFont   = 6.5
	sheetTop    = 56.0
)

// sheetEntry is what one cell line of a day shows: one visit, or the two
// visits of a double-staffed pair as one.
type sheetEntry struct {
	service    string
	outage     bool
	minutes    int
	billed     int
	travel     int
	start, end string
	initials   string
}

// sheetRow is one line of the grid: its label, what an entry shows in it and
// the sum column.
type sheetRow struct {
	label string
	value func(sheetEntry) string
	sum   func([]sheetEntry) string
}

// proofSheet is the grid of a proof: the days and their entries in time order.
type proofSheet struct {
	days    []time.Time
	entries [][]sheetEntry
	rows    []sheetRow
	lines   int // stacked lines in the busiest cell
}

func (s proofSheet) dayW() float64 {
	return (297 - 2*sheetMargin - sheetLabelW - sheetSumW) / float64(len(s.days))
}

func (s proofSheet) dayX(i int) float64 { return sheetMargin + sheetLabelW + float64(i)*s.dayW() }

func (s proofSheet) sumX() float64 { return s.dayX(len(s.days)) }

func (s proofSheet) rowH() float64 { return 2*sheetPad + float64(s.lines)*sheetLineH }

// rowTop is the top edge of grid row i; row 0 is the header with the days.
func (s proofSheet) rowTop(i int) float64 {
	if i == 0 {
		return sheetTop
	}
	return sheetTop + sheetHeadH + float64(i-1)*s.rowH()
}

func (s proofSheet) bottom() float64 { return s.rowTop(len(s.rows) + 1) }

// newProofSheet lays the visits of the proof out on its days. It returns false
// when the proof has no days: no period given and no visit to take one from.
func newProofSheet(proof ServiceProof) (proofSheet, bool) {
	from, to := proof.From, proof.To
	if from.IsZero() || to.IsZero() {
		for _, v := range proof.Visits {
			if day, ok := v.day(); ok {
				from = time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
				to = from.AddDate(0, 1, -1)
				break
			}
		}
	}
	if from.IsZero() || to.Before(from) {
		return proofSheet{}, false
	}
	var sh proofSheet
	index := map[time.Time]int{}
	for d := dateOnly(from); !d.After(dateOnly(to)); d = d.AddDate(0, 0, 1) {
		index[d] = len(sh.days)
		sh.days = append(sh.days, d)
	}
	sh.entries = make([][]sheetEntry, len(sh.days))
	type slot struct{ day, entry int }
	paired := map[string]slot{}
	for _, v := range proof.Visits {
		day, ok := v.day()
		i, inside := index[day]
		if !ok || !inside {
			continue
		}
		if v.PairKey != "" {
			if at, ok := paired[v.PairKey]; ok && at.day == i {
				e := &sh.entries[at.day][at.entry]
				e.minutes += v.Minutes
				e.billed += billedMinutes(v)
				e.travel += v.Travel
				e.initials += "/" + initials(v.Employee)
				continue
			}
		}
		sh.entries[i] = append(sh.entries[i], sheetEntry{
			service: v.Service, outage: v.Outage, minutes: v.Minutes, billed: billedMinutes(v), travel: v.Travel,
			start: v.Start, end: v.End, initials: initials(v.Employee),
		})
		if v.PairKey != "" {
			paired[v.PairKey] = slot{i, len(sh.entries[i]) - 1}
		}
	}
	for i := range sh.entries {
		sort.SliceStable(sh.entries[i], func(a, b int) bool { return sh.entries[i][a].start < sh.entries[i][b].start })
		sh.lines = max(sh.lines, len(sh.entries[i]))
	}
	sh.lines = max(sh.lines, 1)
	sh.rows = sheetRows(sh.entries)
	return sh, true
}

func sheetRows(days [][]sheetEntry) []sheetRow {
	var rows []sheetRow
	services := map[string]bool{}
	travel := false
	for _, day := range days {
		for _, e := range day {
			services[e.service] = true
			travel = travel || e.travel > 0
		}
	}
	if travel {
		rows = append(rows, sheetRow{
			label: "Anfahrt",
			value: func(e sheetEntry) string { return countText(e.travel) },
			sum: func(all []sheetEntry) string {
				n := 0
				for _, e := range all {
					n += e.travel
				}
				return countText(n)
			},
		})
	}
	names := make([]string, 0, len(services))
	for name := range services {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		rows = append(rows, sheetRow{
			label: name,
			value: func(e sheetEntry) string {
				switch {
				case e.service != name:
					return ""
				case e.outage:
					return "Ausfall"
				}
				return strconv.Itoa(e.minutes)
			},
			sum: func(all []sheetEntry) string {
				n := 0
				for _, e := range all {
					if e.service == name && !e.outage {
						n += e.minutes
					}
				}
				return strconv.Itoa(n)
			},
		})
	}
	return append(rows,
		sheetRow{label: "Uhrzeit Beginn", value: func(e sheetEntry) string { return e.start }},
		sheetRow{label: "Uhrzeit Ende", value: func(e sheetEntry) string { return e.end }},
		sheetRow{label: "Handzeichen", value: func(e sheetEntry) string { return e.initials }},
	)
}

// drawProofSheet writes the Monatsblatt onto the current landscape page.
func drawProofSheet(doc *fpdf.Fpdf, p Provider, proof ServiceProof, sh proofSheet) {
	text := func(x, y, w float64, s string, bold bool, size float64, align string) {
		style := ""
		if bold {
			style = "B"
		}
		doc.SetFont(fontFamily, style, size)
		for doc.GetStringWidth(s) > w && size > 5 {
			size -= 0.25
			doc.SetFont(fontFamily, style, size)
		}
		doc.SetXY(x, y)
		doc.CellFormat(w, size*0.45, s, "", 0, align, false, 0, "")
	}
	text(sheetMargin, 10, 120, "Leistungsnachweis – Monatsblatt", true, 13, "L")
	text(sheetMargin, 19, 100, p.Name, true, 9, "L")
	text(sheetMargin, 24, 100, p.Street, false, 8, "L")
	text(sheetMargin, 28, 100, strings.TrimSpace(p.Zip+" "+p.City), false, 8, "L")
	text(sheetMargin, 32, 100, "IK-Nummer: "+p.IKNumber, false, 8, "L")

	in := proof.Insured
	meta := [][2]string{
		{"Versicherte Person", in.Name},
		{"Geburtsdatum", in.BirthDate},
		{"Versichertennummer", in.InsuranceNumber},
		{"Pflegegrad", careLevelText(in.CareLevel)},
		{"Kostenträger", payerContract(proof)},
		{"Zeitraum", proof.Period},
		{"Rechnung", proof.InvoiceNumber},
	}
	y := 15.0
	for _, m := range meta {
		if m[1] == "" {
			continue
		}
		text(150, y, 32, m[0], false, 8, "L")
		text(182, y, 105, m[1], true, 8, "L")
		y += 4.4
	}

	doc.SetDrawColor(0, 0, 0)
	doc.SetFillColor(238, 242, 241)
	doc.SetFont(fontFamily, "B", sheetFont)
	cell := func(x, top, w, h float64, s string, fill bool, align string) {
		doc.SetXY(x, top)
		doc.CellFormat(w, h, "", "1", 0, "", fill, 0, "")
		doc.SetXY(x, top+(h-sheetLineH)/2)
		doc.CellFormat(w, sheetLineH, s, "", 0, align, false, 0, "")
	}
	cell(sheetMargin, sh.rowTop(0), sheetLabelW, sheetHeadH, "Tag", true, "L")
	for i, d := range sh.days {
		cell(sh.dayX(i), sh.rowTop(0), sh.dayW(), sheetHeadH, strconv.Itoa(d.Day()), true, "C")
	}
	cell(sh.sumX(), sh.rowTop(0), sheetSumW, sheetHeadH, "Summe", true, "C")

	doc.SetFont(fontFamily, "", sheetFont)
	var all []sheetEntry
	for _, day := range sh.entries {
		all = append(all, day...)
	}
	for r, row := range sh.rows {
		top := sh.rowTop(r + 1)
		doc.SetFont(fontFamily, "", sheetFont)
		doc.SetXY(sheetMargin, top)
		doc.CellFormat(sheetLabelW, sh.rowH(), "", "1", 0, "", false, 0, "")
		lines := fitLines(doc, sheetLabelW, row.label, 2)
		for i, l := range lines {
			doc.SetXY(sheetMargin, top+sheetPad+float64(i)*sheetLineH)
			doc.CellFormat(sheetLabelW, sheetLineH, l, "", 0, "L", false, 0, "")
		}
		for i, day := range sh.entries {
			doc.SetXY(sh.dayX(i), top)
			doc.CellFormat(sh.dayW(), sh.rowH(), "", "1", 0, "", false, 0, "")
			for j, e := range day {
				doc.SetXY(sh.dayX(i), top+sheetPad+float64(j)*sheetLineH)
				doc.CellFormat(sh.dayW(), sheetLineH, row.value(e), "", 0, "C", false, 0, "")
			}
		}
		doc.SetXY(sh.sumX(), top)
		doc.CellFormat(sheetSumW, sh.rowH(), "", "1", 0, "", false, 0, "")
		if row.sum != nil {
			doc.SetFont(fontFamily, "B", sheetFont)
			doc.SetXY(sh.sumX(), top+sheetPad)
			doc.CellFormat(sheetSumW, sheetLineH, row.sum(all), "", 0, "C", false, 0, "")
		}
	}

	visits, outages, actual, billed := 0, 0, 0, 0
	for _, e := range all {
		billed += e.billed
		if e.outage {
			outages++
			continue
		}
		visits++
		actual += e.minutes
	}
	doc.SetFont(fontFamily, "B", 8)
	x, base := sheetMargin, sh.bottom()+4
	for _, s := range []string{
		Einsaetze(visits),
		"tatsächlich: " + formatDuration(actual) + " Std.",
		"abgerechnet: " + formatDuration(billed) + " Std.",
	} {
		w := doc.GetStringWidth(s) + 8
		doc.SetXY(x, base)
		doc.CellFormat(w, 4, s, "", 0, "L", false, 0, "")
		x += w
	}
	if outages > 0 {
		doc.SetXY(x, base)
		doc.CellFormat(40, 4, Ausfaelle(outages), "", 0, "L", false, 0, "")
	}
	doc.SetFont(fontFamily, "", 8)
	notes := releaseNotes(proof)
	if perService := billedPerService(all); perService != "" {
		notes = append([]string{perService}, notes...)
	}
	for i, note := range notes {
		doc.SetXY(sheetMargin, base+6+float64(i)*4.2)
		doc.CellFormat(120, 4, note, "", 0, "L", false, 0, "")
	}
}

// billedPerService is the billed time of each service when the month has more
// than one, in the order of the grid rows.
func billedPerService(all []sheetEntry) string {
	billed := map[string]int{}
	for _, e := range all {
		billed[e.service] += e.billed
	}
	if len(billed) < 2 {
		return ""
	}
	names := make([]string, 0, len(billed))
	for name := range billed {
		names = append(names, name)
	}
	sort.Strings(names)
	parts := make([]string, len(names))
	for i, name := range names {
		parts[i] = name + " " + formatDuration(billed[name]) + " Std."
	}
	return "abgerechnet je Leistung: " + strings.Join(parts, ", ")
}

const (
	contractEntlastung   = "§ 45b SGB XI"
	contractVerhinderung = "Verhinderungspflege § 39 SGB XI"
	contractPrivate      = "Privat"
)

// How the proof names the assignments a client chooses with the month's signature.
const (
	AssignmentEntlastung   = "Entlastungsbetrag (§ 45b SGB XI)"
	AssignmentVerhinderung = "Verhinderungspflege (§ 39 SGB XI)"
)

// ContractBasis names the Vertragsgrundlage of a document: "Privat" when the
// recipient is the client herself; otherwise Verhinderungspflege as its own
// and every other service category under § 45b SGB XI, in that order. The
// result is empty for a payer without any service.
func ContractBasis(recipientPrivate bool, categories []string) []string {
	if recipientPrivate {
		return []string{contractPrivate}
	}
	entlastung, verhinderung := false, false
	for _, c := range categories {
		if c == "verhinderungspflege" {
			verhinderung = true
		} else {
			entlastung = true
		}
	}
	var basis []string
	if entlastung {
		basis = append(basis, contractEntlastung)
	}
	if verhinderung {
		basis = append(basis, contractVerhinderung)
	}
	return basis
}

// contractBasisOf is the Vertragsgrundlage of all visits of a proof: the
// grounds of the visits billed to a payer, then "Privat" when any visit is
// billed to the client.
func contractBasisOf(visits []ProofVisit) string {
	var payerCategories []string
	private := false
	for _, v := range visits {
		if v.Private {
			private = true
		} else {
			payerCategories = append(payerCategories, v.Category)
		}
	}
	basis := ContractBasis(false, payerCategories)
	if private {
		basis = append(basis, contractPrivate)
	}
	return strings.Join(basis, ", ")
}

// payerContract is the Kostenträger line of the header: the payer with the
// Vertragsgrundlage, or the Vertragsgrundlage alone when no payer is known.
func payerContract(proof ServiceProof) string {
	contract := contractBasisOf(proof.Visits)
	switch {
	case proof.PayerName == "":
		return contract
	case contract == "":
		return proof.PayerName
	}
	return proof.PayerName + " – " + contract
}

// agreementNotes name each amount the client agreed on for an add-on that the
// visits of the proof were billed at, once per service and amount.
func agreementNotes(proof ServiceProof) []string {
	type agreement struct {
		service string
		cents   int
	}
	seen := map[agreement]bool{}
	var found []agreement
	for _, v := range proof.Visits {
		a := agreement{v.AgreedService, v.AgreedCents}
		if v.Travel > 0 && v.AgreedService != "" && !seen[a] {
			seen[a] = true
			found = append(found, a)
		}
	}
	sort.Slice(found, func(i, j int) bool {
		if found[i].service != found[j].service {
			return found[i].service < found[j].service
		}
		return found[i].cents < found[j].cents
	})
	notes := make([]string, 0, len(found))
	for _, a := range found {
		notes = append(notes, a.service+" abweichend vereinbart: "+formatMoney(a.cents)+" € je Einsatz")
	}
	return notes
}

// releaseNotes are the lines under the grid: the add-on agreements, then how
// the month was released: the client's signatures, the month's signature with
// the assignments chosen with it, the paper note.
func releaseNotes(proof ServiceProof) []string {
	notes := agreementNotes(proof)
	signed, counted := 0, 0
	for _, v := range proof.Visits {
		if v.Outage {
			continue
		}
		counted++
		if len(v.Signature) > 0 {
			signed++
		}
	}
	if counted > 0 && signed == counted {
		notes = append(notes, "Alle Einsätze unterschrieben")
	}
	if !proof.MonthSignedOn.IsZero() {
		notes = append(notes, "Monatsunterschrift vom "+proof.MonthSignedOn.Format("02.01.2006"))
	}
	if len(proof.Assignments) > 0 {
		notes = append(notes, "Abtretung: "+strings.Join(proof.Assignments, ", "))
	}
	if !proof.PaperNoteOn.IsZero() {
		notes = append(notes, "Unterschrift auf Papier vermerkt am "+proof.PaperNoteOn.Format("02.01.2006"))
	}
	return notes
}

// day is the calendar day of the visit, read from its Date.
func (v ProofVisit) day() (time.Time, bool) {
	t, err := time.Parse("02.01.2006", v.Date)
	return t, err == nil
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// billedMinutes is what the visit bills: the stated minutes, or its duration
// up to the started quarter hour.
func billedMinutes(v ProofVisit) int {
	switch {
	case v.BilledMinutes > 0:
		return v.BilledMinutes
	case v.Minutes <= 0:
		return 0
	}
	return (v.Minutes + 14) / 15 * 15
}

// initials are the first letters of the first and the last name.
func initials(name string) string {
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return ""
	}
	first := []rune(parts[0])
	last := []rune(parts[len(parts)-1])
	out := string(unicode.ToUpper(first[0]))
	if len(parts) > 1 {
		out += string(unicode.ToUpper(last[0]))
	}
	return out
}

func countText(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}

// Ausfaelle counts outages in German: "1 Ausfall", "2 Ausfälle".
func Ausfaelle(n int) string {
	if n == 1 {
		return "1 Ausfall"
	}
	return strconv.Itoa(n) + " Ausfälle"
}
