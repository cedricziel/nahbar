package pdf

import (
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
