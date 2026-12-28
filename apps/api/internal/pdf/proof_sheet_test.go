package pdf

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/pdf/pdftest"
)

func march(t *testing.T, visits ...ProofVisit) (ServiceProof, Provider) {
	t.Helper()
	p, proof := proofFixture(t)
	proof.Period = "01.03.2026 – 31.03.2026"
	proof.From = time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	proof.To = time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC)
	proof.Visits = visits
	return proof, p
}

func marchVisit(day int, start, end string, minutes int, employee string) ProofVisit {
	return ProofVisit{
		Date: fmt.Sprintf("%02d.03.2026", day), Start: start, End: end, Minutes: minutes,
		Service: "Unterstützung im Alltag", Employee: employee,
	}
}

// sheetCell is what the Monatsblatt shows in the grid cell of day (1-based)
// and row, top to bottom. Row 0 is the day header.
func sheetCell(t *testing.T, out []byte, sh proofSheet, row, day int) []string {
	t.Helper()
	x0, x1 := sh.dayX(day-1), sh.dayX(day-1)+sh.dayW()
	top := sh.rowTop(row)
	bottom := top + sh.rowH()
	if row == 0 {
		bottom = top + sheetHeadH
	}
	var found []string
	for _, it := range pdftest.Placed(out) {
		if it.Page == 1 && it.X >= x0-0.01 && it.X < x1 && it.Y > top && it.Y <= bottom+0.5 {
			found = append(found, it.Text)
		}
	}
	return found
}

func sheetRowIndex(sh proofSheet, label string) int {
	for i, r := range sh.rows {
		if r.label == label {
			return i + 1
		}
	}
	return -1
}

func render(t *testing.T, proof ServiceProof, p Provider) ([]byte, proofSheet) {
	t.Helper()
	out, err := ServiceProofPDF(p, proof)
	if err != nil {
		t.Fatal(err)
	}
	sh, ok := newProofSheet(proof)
	if !ok {
		t.Fatal("the proof has no Monatsblatt")
	}
	return out, sh
}

// Story: leistungsnachweis-vordruck: Monatsblatt für März
func TestMonatsblattShowsADayColumnPerDay(t *testing.T) {
	proof, p := march(t,
		marchVisit(3, "09:00", "10:30", 90, "Petra Sommer"),
		marchVisit(10, "09:00", "10:30", 90, "Petra Sommer"),
		marchVisit(17, "09:00", "10:30", 90, "Petra Sommer"),
	)
	out, sh := render(t, proof, p)

	if len(sh.days) != 31 {
		t.Fatalf("%d day columns, want 31", len(sh.days))
	}
	for day := 1; day <= 31; day++ {
		if got := sheetCell(t, out, sh, 0, day); !slices.Equal(got, []string{fmt.Sprint(day)}) {
			t.Errorf("header of day %d: %q", day, got)
		}
	}
	service := sheetRowIndex(sh, "Unterstützung im Alltag")
	for day := 1; day <= 31; day++ {
		busy := day == 3 || day == 10 || day == 17
		want := map[bool][][]string{
			true:  {{"90"}, {"09:00"}, {"10:30"}, {"PS"}},
			false: {nil, nil, nil, nil},
		}[busy]
		rows := []int{service, sheetRowIndex(sh, "Uhrzeit Beginn"), sheetRowIndex(sh, "Uhrzeit Ende"), sheetRowIndex(sh, "Handzeichen")}
		for i, row := range rows {
			if got := sheetCell(t, out, sh, row, day); !slices.Equal(got, want[i]) {
				t.Errorf("day %d row %d: %q, want %q", day, row, got, want[i])
			}
		}
	}
	text := pdftest.Text(out)
	for _, want := range []string{"Summe", "270", "Uhrzeit Beginn", "Uhrzeit Ende", "Handzeichen", "3 Einsätze"} {
		if !strings.Contains(text, want) {
			t.Errorf("Monatsblatt lacks %q", want)
		}
	}
	if sheetRowIndex(sh, "Anfahrt") != -1 {
		t.Error("a row Anfahrt without a pauschale")
	}
}

func TestMonatsblattIsALandscapePageBeforeTheVisitList(t *testing.T) {
	proof, p := march(t, marchVisit(3, "09:00", "10:30", 90, "Petra Sommer"))
	out, _ := render(t, proof, p)

	pages := map[int][2]float64{}
	for _, it := range pdftest.Placed(out) {
		pages[it.Page] = [2]float64{it.PageWidth, it.PageHeight}
	}
	if first := pages[1]; first[0] < first[1] {
		t.Errorf("first page %v is not landscape", first)
	}
	if second := pages[2]; second[0] > second[1] {
		t.Errorf("second page %v is not portrait", second)
	}
	if text := pdftest.Text(out); !strings.Contains(text, "Hiermit bestätige ich") {
		t.Error("the visit list with the confirmation is gone")
	}
}

// Story: leistungsnachweis-vordruck: Zwei Einsätze an einem Tag
func TestMonatsblattStacksTwoVisitsOfADay(t *testing.T) {
	proof, p := march(t,
		marchVisit(12, "15:00", "16:30", 90, "Nina Berg"),
		marchVisit(12, "09:00", "10:00", 60, "Petra Sommer"),
	)
	out, sh := render(t, proof, p)

	for row, want := range map[string][]string{
		"Unterstützung im Alltag": {"60", "90"},
		"Uhrzeit Beginn":          {"09:00", "15:00"},
		"Uhrzeit Ende":            {"10:00", "16:30"},
		"Handzeichen":             {"PS", "NB"},
	} {
		if got := sheetCell(t, out, sh, sheetRowIndex(sh, row), 12); !slices.Equal(got, want) {
			t.Errorf("%s on day 12: %q, want %q", row, got, want)
		}
	}
	if text := pdftest.Text(out); !strings.Contains(text, "150") {
		t.Errorf("the sum column lacks 150 minutes:\n%s", text)
	}
}

// Story: leistungsnachweis-vordruck: Doppelbesetzung im Raster
func TestMonatsblattShowsADoublyStaffedVisitOnce(t *testing.T) {
	a := marchVisit(19, "09:00", "10:00", 60, "Petra Sommer")
	b := marchVisit(19, "09:00", "10:00", 60, "Nina Berg")
	a.PairKey, b.PairKey = "pair-1", "pair-1"
	a.DoubleStaffed, b.DoubleStaffed = true, true
	proof, p := march(t, a, b)
	out, sh := render(t, proof, p)

	for row, want := range map[string][]string{
		"Unterstützung im Alltag": {"120"},
		"Uhrzeit Beginn":          {"09:00"},
		"Handzeichen":             {"PS/NB"},
	} {
		if got := sheetCell(t, out, sh, sheetRowIndex(sh, row), 19); !slices.Equal(got, want) {
			t.Errorf("%s on day 19: %q, want %q", row, got, want)
		}
	}
	if text := pdftest.Text(out); !strings.Contains(text, "1 Einsatz") {
		t.Errorf("a pair of carers counts as one visit:\n%s", text)
	}
}

func TestMonatsblattMarksOutagesAndSumsBilledTime(t *testing.T) {
	outage := marchVisit(5, "–", "–", 60, "Petra Sommer")
	outage.Outage = true
	proof, p := march(t, marchVisit(4, "10:02", "10:40", 38, "Petra Sommer"), outage)
	out, sh := render(t, proof, p)

	if got := sheetCell(t, out, sh, sheetRowIndex(sh, "Unterstützung im Alltag"), 5); !slices.Equal(got, []string{"Ausfall"}) {
		t.Errorf("outage cell: %q", got)
	}
	text := pdftest.Text(out)
	for _, want := range []string{"tatsächlich: 0:38 Std.", "abgerechnet: 1:45 Std.", "1 Ausfall"} {
		if !strings.Contains(text, want) {
			t.Errorf("Monatsblatt lacks %q\n%s", want, text)
		}
	}
}

func headerOf(out []byte) string {
	var lines []string
	for _, it := range pdftest.Placed(out) {
		if it.Page == 1 && it.Y < sheetTop {
			lines = append(lines, it.Text)
		}
	}
	return strings.Join(lines, "\n")
}

// Story: leistungsnachweis-vordruck: Vertragsart nach § 45b
func TestMonatsblattHeaderNamesPayerAndContract(t *testing.T) {
	proof, p := march(t, marchVisit(3, "09:00", "10:30", 90, "Petra Sommer"))
	proof.PayerName = "AOK Musterland"
	proof.Insured.InsuranceNumber = "A123456789"
	out, _ := render(t, proof, p)

	head := headerOf(out)
	for _, want := range []string{
		"Lebensnah Betreuung GmbH", "Königsallee 1", "40212 Düsseldorf", "IK-Nummer: 460512345", // Einrichtung
		"Maria Fischer", "17.05.1938", "A123456789", "Pflegegrad", // versicherte Person
		"AOK Musterland – § 45b SGB XI", "01.03.2026 – 31.03.2026",
	} {
		if !strings.Contains(head, want) {
			t.Errorf("header lacks %q\n%s", want, head)
		}
	}
	if strings.Contains(head, "Verhinderungspflege") {
		t.Errorf("header names a contract nobody used:\n%s", head)
	}
}

// Story: leistungsnachweis-vordruck: Verhinderungspflege im selben Monat
func TestMonatsblattNamesBothContractsAndOneRowPerService(t *testing.T) {
	care := marchVisit(3, "09:00", "10:30", 90, "Petra Sommer")
	care.Category = "entlastung"
	respite := marchVisit(10, "09:00", "11:00", 120, "Petra Sommer")
	respite.Service, respite.Category = "Verhinderungspflege", "verhinderungspflege"
	proof, p := march(t, care, respite)
	proof.PayerName = "AOK Musterland"
	out, sh := render(t, proof, p)

	if head := headerOf(out); !strings.Contains(head, "AOK Musterland – § 45b SGB XI, Verhinderungspflege § 39 SGB XI") {
		t.Errorf("header lacks both contracts:\n%s", head)
	}
	for service, want := range map[string]struct {
		day     int
		minutes string
	}{
		"Unterstützung im Alltag": {3, "90"},
		"Verhinderungspflege":     {10, "120"},
	} {
		row := sheetRowIndex(sh, service)
		if row < 0 {
			t.Fatalf("no row for %s", service)
		}
		if got := sheetCell(t, out, sh, row, want.day); !slices.Equal(got, []string{want.minutes}) {
			t.Errorf("%s on day %d: %q", service, want.day, got)
		}
	}
}

func TestContractBasis(t *testing.T) {
	for _, c := range []struct {
		name       string
		private    bool
		categories []string
		want       []string
	}{
		{"Kasse, Entlastung", false, []string{"entlastung"}, []string{"§ 45b SGB XI"}},
		{"Kasse, jede andere Kategorie", false, []string{"begleitung", "pflege"}, []string{"§ 45b SGB XI"}},
		{"Kasse, nur Verhinderungspflege", false, []string{"verhinderungspflege"}, []string{"Verhinderungspflege § 39 SGB XI"}},
		{"Kasse, beides in fester Reihenfolge", false, []string{"verhinderungspflege", "begleitung"}, []string{"§ 45b SGB XI", "Verhinderungspflege § 39 SGB XI"}},
		{"privat", true, []string{"begleitung", "verhinderungspflege"}, []string{"Privat"}},
		{"ohne Leistung", false, nil, nil},
	} {
		if got := ContractBasis(c.private, c.categories); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// Story: leistungsnachweis-vordruck: Kein Selbstzahler bei Versicherten
func TestMonatsblattNamesPrivateInsteadOfThe45bContract(t *testing.T) {
	visit := marchVisit(3, "09:00", "10:30", 90, "Petra Sommer")
	visit.Private = true
	proof, p := march(t, visit)
	proof.PayerName = "AOK Musterland"
	proof.Insured.InsuranceNumber = "A123456789"
	out, _ := render(t, proof, p)

	head := headerOf(out)
	if !strings.Contains(head, "AOK Musterland – Privat") || strings.Contains(head, "Selbstzahler") || strings.Contains(head, "§ 45b") {
		t.Errorf("header of a private month:\n%s", head)
	}
}

func TestMonatsblattNamesTheContractsOfPayerAndPrivateVisits(t *testing.T) {
	kasse := marchVisit(3, "09:00", "10:30", 90, "Petra Sommer")
	private := marchVisit(10, "09:00", "10:30", 90, "Petra Sommer")
	private.Private = true
	respite := marchVisit(17, "09:00", "11:00", 120, "Petra Sommer")
	respite.Service, respite.Category = "Verhinderungspflege", "verhinderungspflege"
	proof, p := march(t, kasse, private, respite)
	proof.PayerName = "AOK Musterland"
	out, _ := render(t, proof, p)

	want := "AOK Musterland – § 45b SGB XI, Verhinderungspflege § 39 SGB XI, Privat"
	if head := headerOf(out); !strings.Contains(head, want) {
		t.Errorf("header lacks %q:\n%s", want, head)
	}
}

// Story: leistungsnachweis-vordruck: Anfahrt im Raster
func TestMonatsblattCountsTravelFeesPerDay(t *testing.T) {
	var visits []ProofVisit
	for _, day := range []int{3, 10, 17} {
		v := marchVisit(day, "09:00", "10:30", 90, "Petra Sommer")
		v.Travel = 1
		visits = append(visits, v)
	}
	proof, p := march(t, visits...)
	out, sh := render(t, proof, p)

	row := sheetRowIndex(sh, "Anfahrt")
	if row != 1 {
		t.Fatalf("Anfahrt is row %d, want the first row below the days", row)
	}
	for day := 1; day <= 31; day++ {
		want := []string(nil)
		if day == 3 || day == 10 || day == 17 {
			want = []string{"1"}
		}
		if got := sheetCell(t, out, sh, row, day); !slices.Equal(got, want) {
			t.Errorf("Anfahrt on day %d: %q, want %q", day, got, want)
		}
	}
	sum := pdftest.Placed(out)
	var found bool
	for _, it := range sum {
		if it.Page == 1 && it.X >= sh.sumX() && it.Y > sh.rowTop(row) && it.Y <= sh.rowTop(row)+sh.rowH() && it.Text == "3" {
			found = true
		}
	}
	if !found {
		t.Error("the sum column does not show 3 Anfahrten")
	}
}

func TestMonatsblattNamesEachAgreedAmountOnceUnderTheGrid(t *testing.T) {
	var visits []ProofVisit
	for day, cents := range map[int]int{3: 250, 10: 250, 17: 300, 24: 0} {
		v := marchVisit(day, "09:00", "10:30", 90, "Petra Sommer")
		v.Travel = 1
		if cents > 0 {
			v.AgreedService, v.AgreedCents = "Anfahrtspauschale", cents
		}
		visits = append(visits, v)
	}
	unbilled := marchVisit(26, "09:00", "10:30", 90, "Petra Sommer")
	unbilled.AgreedService, unbilled.AgreedCents = "Anfahrtspauschale", 999
	proof, p := march(t, append(visits, unbilled)...)
	out, _ := render(t, proof, p)

	text := strings.Join(strings.Fields(pdftest.Text(out)), " ")
	for _, want := range []string{
		"Anfahrtspauschale abweichend vereinbart: 2,50 € je Einsatz",
		"Anfahrtspauschale abweichend vereinbart: 3,00 € je Einsatz",
	} {
		if got := strings.Count(text, want); got != 1 {
			t.Errorf("%q appears %d times, want once\n%s", want, got, text)
		}
	}
	if strings.Contains(text, "9,99") {
		t.Errorf("an agreement of a visit without Anfahrt is named\n%s", text)
	}
}

// Story: leistungsnachweis-vordruck: Ohne Anfahrtspauschale
func TestMonatsblattHasNoTravelRowWithoutFees(t *testing.T) {
	proof, p := march(t, marchVisit(3, "09:00", "10:30", 90, "Petra Sommer"))
	out, _ := render(t, proof, p)

	if text := pdftest.Text(out); strings.Contains(text, "Anfahrt") {
		t.Errorf("the proof mentions an Anfahrt without a fee:\n%s", text)
	}
}

// Story: leistungsnachweis-vordruck: Einsätze einzeln unterschrieben
func TestMonatsblattNotesVisitsSignedOneByOne(t *testing.T) {
	var visits []ProofVisit
	for _, day := range []int{3, 10, 17} {
		v := marchVisit(day, "09:00", "10:30", 90, "Petra Sommer")
		v.Signature = signaturePNG(t)
		visits = append(visits, v)
	}
	proof, p := march(t, visits...)
	out, _ := render(t, proof, p)

	if !strings.Contains(pdftest.Text(out), "Alle Einsätze unterschrieben") {
		t.Error("the Monatsblatt does not say all visits are signed")
	}
	if got := strings.Count(pdftest.Text(out), "Unterschrift versicherte Person"); got != 1 {
		t.Errorf("%d confirmation lines, want the one of the visit list", got)
	}
	if !bytes.Contains(out, []byte("/Subtype /Image")) {
		t.Error("the visit list lost the signatures")
	}

	visits[1].Signature = nil
	proof.Visits = visits
	out, _ = render(t, proof, p)
	if strings.Contains(pdftest.Text(out), "Alle Einsätze unterschrieben") {
		t.Error("an unsigned visit passes as signed")
	}
}

// Story: leistungsnachweis-vordruck: Monatsunterschrift vermerkt
func TestMonatsblattNotesTheMonthSignature(t *testing.T) {
	proof, p := march(t, marchVisit(3, "09:00", "10:30", 90, "Petra Sommer"))
	proof.MonthSignedOn = time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	out, _ := render(t, proof, p)

	text := pdftest.Text(out)
	if !strings.Contains(text, "Monatsunterschrift vom 01.04.2026") {
		t.Errorf("no note about the month signature:\n%s", text)
	}
	if strings.Contains(text, "Alle Einsätze unterschrieben") {
		t.Error("unsigned visits pass as signed")
	}
}

// The longest texts, one per budget, wrap within the sheet and stay on it.
func TestMonatsblattPrintsTheAssignmentsInFull(t *testing.T) {
	proof, p := march(t, marchVisit(3, "09:00", "10:30", 90, "Petra Sommer"))
	proof.MonthSignedOn = time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	firm := strings.Repeat("Tag in Gemeinschaft ", 6) + "GmbH"
	for _, paragraph := range []string{"§ 45b", "§ 39", "§ 45a"} {
		proof.Assignments = append(proof.Assignments, "Ich beauftrage die Pflegekasse, die mir zustehenden Leistungen nach "+
			paragraph+" SGB XI für den o. g. Zeitraum an die "+firm+" zu zahlen.")
	}
	out, sh := render(t, proof, p)

	text := strings.Join(strings.Fields(pdftest.Text(out)), " ")
	for _, line := range proof.Assignments {
		if !strings.Contains(text, strings.Join(strings.Fields(line), " ")) {
			t.Errorf("no %q\n%s", line, text)
		}
	}
	// 4 mm to the totals, 6 mm to the first note, then the signature and two lines each.
	if end := sh.bottom() + 4 + 6 + 7*4.2; end > 210-5 {
		t.Errorf("the notes end at %.1f mm of 210", end)
	}
}

func TestMonatsblattSplitsBilledTimeByService(t *testing.T) {
	care := marchVisit(3, "09:00", "10:10", 70, "Petra Sommer")
	home := marchVisit(4, "09:00", "10:00", 60, "Petra Sommer")
	home.Service = "Hauswirtschaft"
	proof, p := march(t, care, home)
	out, _ := render(t, proof, p)

	want := "abgerechnet je Leistung: Hauswirtschaft 1:00 Std., Unterstützung im Alltag 1:15 Std."
	if text := pdftest.Text(out); !strings.Contains(text, want) {
		t.Errorf("no %q\n%s", want, text)
	}
}
