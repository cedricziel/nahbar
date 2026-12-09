//go:build e2e

package e2etest

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

const seriesRhythmHeader = "Kunde;Mitarbeiter;Wochentag;Beginn;Ende;Gültig ab;Besuchsrhythmus;Startwoche"

// seriesRow is one line of the series file; an empty rhythm or start week is an empty cell.
type seriesRow struct {
	client, employee string
	weekday          int
	start, end, from string
	rhythm, anchor   string
}

func (r seriesRow) cells() []string {
	return []string{r.client, r.employee, fmt.Sprint(r.weekday), r.start, r.end, r.from, r.rhythm, r.anchor}
}

func seriesFile(header string, rows []seriesRow, columns int) string {
	cells := make([][]string, len(rows))
	for i, row := range rows {
		cells[i] = row.cells()[:columns]
	}
	return csvFile(header, cells)
}

// rhythmWorld is a planWorld with one employee and a helper that imports series files.
type rhythmWorld struct {
	*planWorld
	employeeName string
	monday       time.Time
}

func newRhythmWorld(t *testing.T) *rhythmWorld {
	w := newPlanWorld(t)
	employeeID := w.employee(t, "E2E Team")
	employee := w.office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+employeeID, nil).object(t)
	return &rhythmWorld{planWorld: w, employeeName: fullName(employee), monday: w.demandWeek()}
}

// client creates an E2E client and removes its series and visits when the test ends.
func (w *rhythmWorld) clientNamed(t *testing.T) (id, name string) {
	t.Helper()
	client := w.client(t)
	id, name = client["id"].(string), fullName(client)
	t.Cleanup(func() {
		for _, a := range w.office.must(t, http.StatusOK, "GET", "/api/v1/assignments", nil).items(t) {
			if a["clientId"] == id {
				w.office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+a["id"].(string), nil)
			}
		}
		for _, v := range w.office.must(t, http.StatusOK, "GET", "/api/v1/visits?clientId="+id, nil).items(t) {
			if v["status"] == "planned" || v["status"] == "in_progress" {
				w.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+v["id"].(string)+"/cancel",
					map[string]any{"status": "missed", "reason": e2ePrefix + " cleanup"})
			}
		}
	})
	return id, name
}

func (w *rhythmWorld) row(client string, weekday int, start, end, rhythm, anchor string) seriesRow {
	return seriesRow{client: client, employee: w.employeeName, weekday: weekday, start: start, end: end,
		from: day(w.monday), rhythm: rhythm, anchor: anchor}
}

func (w *rhythmWorld) preview(t *testing.T, content string) map[string]any {
	t.Helper()
	return importPreview(t, w.office, "assignments", "serien.csv", content, nil, "").expectStatus(t, http.StatusOK).object(t)
}

func (w *rhythmWorld) run(t *testing.T, content string) response {
	t.Helper()
	return importRun(t, w.office, "assignments", "serien.csv", content, nil, "")
}

func (w *rhythmWorld) seriesOf(t *testing.T, clientID string) []map[string]any {
	t.Helper()
	var mine []map[string]any
	for _, a := range w.office.must(t, http.StatusOK, "GET", "/api/v1/assignments", nil).items(t) {
		if a["clientId"] == clientID {
			mine = append(mine, a)
		}
	}
	return mine
}

func (w *rhythmWorld) seriesOnWeekday(t *testing.T, clientID string, weekday int) map[string]any {
	t.Helper()
	for _, a := range w.seriesOf(t, clientID) {
		if a["weekday"] == float64(weekday) {
			return a
		}
	}
	t.Fatalf("client %s has no series on weekday %d", clientID, weekday)
	return nil
}

func wantRhythm(t *testing.T, series map[string]any, interval float64, anchor string) {
	t.Helper()
	got, _ := series["anchorWeek"].(string)
	if series["intervalWeeks"] != interval || got != anchor {
		t.Fatalf("series has intervalWeeks %v and anchorWeek %q, want %v and %q", series["intervalWeeks"], got, interval, anchor)
	}
}

// Scenarios of openspec/changes/serienimport-14-taegig: the series import reads a rhythm and a start week.
func TestStoriesSerienimport14Taegig(t *testing.T) {
	// Story: vierzehntaegige-serien: 14-tägige Serien importieren
	t.Run("14-tägige Serien importieren", func(t *testing.T) {
		w := newRhythmWorld(t)
		clientID, client := w.clientNamed(t)
		content := seriesFile(seriesRhythmHeader, []seriesRow{
			w.row(client, 2, "09:00", "12:00", "14-tägig", day(w.monday.AddDate(0, 0, 7))),
		}, 8)
		mapping := w.preview(t, content)["mapping"].(map[string]any)
		if mapping["rhythm"] != "Besuchsrhythmus" || mapping["anchorWeek"] != "Startwoche" {
			t.Fatalf("preview mapping = %v, want Besuchsrhythmus and Startwoche mapped by themselves", mapping)
		}
		w.run(t, content).expectStatus(t, http.StatusOK)
		series := w.seriesOnWeekday(t, clientID, 2)
		wantRhythm(t, series, 2, day(w.monday.AddDate(0, 0, 7)))
		id := series["id"].(string)
		for weeks, runs := range map[int]bool{0: false, 1: true, 2: false, 3: true} {
			shown := scheduleSlot(t, w.office, w.monday.AddDate(0, 0, 7*weeks), id) != nil
			if shown != runs {
				t.Fatalf("series shown in week +%d = %v, want %v", weeks, shown, runs)
			}
		}
	})

	// Story: vierzehntaegige-serien: Schreibweisen im Serienimport
	t.Run("Schreibweisen im Serienimport", func(t *testing.T) {
		w := newRhythmWorld(t)
		clientID, client := w.clientNamed(t)
		rhythms := []string{"wöchentlich", "1x wöchentlich", "alle 14 Tage", "Vierzehntägig", "zweiwöchentlich"}
		var rows []seriesRow
		for i, rhythm := range rhythms {
			rows = append(rows, w.row(client, i+1, "09:00", "10:00", rhythm, ""))
		}
		w.run(t, seriesFile(seriesRhythmHeader, rows, 8)).expectStatus(t, http.StatusOK)
		for i := range rhythms {
			want := 1.0
			if i >= 2 {
				want = 2
			}
			if got := w.seriesOnWeekday(t, clientID, i+1)["intervalWeeks"]; got != want {
				t.Fatalf("%q gave intervalWeeks %v, want %v", rhythms[i], got, want)
			}
		}
	})

	// Story: vierzehntaegige-serien: Startwoche aus einem beliebigen Tag
	t.Run("Startwoche aus einem beliebigen Tag", func(t *testing.T) {
		w := newRhythmWorld(t)
		clientID, client := w.clientNamed(t)
		thursday := w.monday.AddDate(0, 0, 10)
		w.run(t, seriesFile(seriesRhythmHeader, []seriesRow{
			w.row(client, 1, "09:00", "10:00", "14-tägig", thursday.Format("02.01.2006")),
		}, 8)).expectStatus(t, http.StatusOK)
		wantRhythm(t, w.seriesOnWeekday(t, clientID, 1), 2, day(w.monday.AddDate(0, 0, 7)))
	})

	// Story: vierzehntaegige-serien: Startwoche fehlt
	t.Run("Startwoche fehlt", func(t *testing.T) {
		w := newRhythmWorld(t)
		clientID, client := w.clientNamed(t)
		row := w.row(client, 1, "09:00", "10:00", "14-tägig", "")
		row.from = day(w.monday.AddDate(0, 0, 2))
		w.run(t, seriesFile(seriesRhythmHeader, []seriesRow{row}, 8)).expectStatus(t, http.StatusOK)
		wantRhythm(t, w.seriesOnWeekday(t, clientID, 1), 2, day(w.monday))
	})

	// Story: vierzehntaegige-serien: Leerer Rhythmus bleibt wöchentlich
	t.Run("Leerer Rhythmus bleibt wöchentlich", func(t *testing.T) {
		w := newRhythmWorld(t)
		clientID, client := w.clientNamed(t)
		anchor := day(w.monday.AddDate(0, 0, 7))
		// Without the rhythm column the seventh cell is the start week.
		noColumn := seriesFile("Kunde;Mitarbeiter;Wochentag;Beginn;Ende;Gültig ab;Startwoche", []seriesRow{
			w.row(client, 1, "09:00", "10:00", anchor, ""),
		}, 7)
		w.run(t, noColumn).expectStatus(t, http.StatusOK)
		emptyCell := seriesFile(seriesRhythmHeader, []seriesRow{w.row(client, 2, "09:00", "10:00", "", anchor)}, 8)
		if mapping := w.preview(t, emptyCell)["mapping"].(map[string]any); mapping["anchorWeek"] != "Startwoche" {
			t.Fatalf("preview mapping = %v, want the start week column read and ignored", mapping)
		}
		w.run(t, emptyCell).expectStatus(t, http.StatusOK)
		for weekday := 1; weekday <= 2; weekday++ {
			wantRhythm(t, w.seriesOnWeekday(t, clientID, weekday), 1, "")
		}
	})

	// Story: vierzehntaegige-serien: Mehrere Besuche in einer Serienzeile
	t.Run("Mehrere Besuche in einer Serienzeile", func(t *testing.T) {
		w := newRhythmWorld(t)
		clientID, client := w.clientNamed(t)
		content := seriesFile(seriesRhythmHeader, []seriesRow{
			w.row(client, 1, "09:00", "10:00", "wöchentlich", ""),
			w.row(client, 2, "09:00", "10:00", "14-tägig", ""),
			w.row(client, 3, "09:00", "10:00", "wöchentlich 2x", ""),
		}, 8)
		out := w.preview(t, content)
		issue := issueAt(t, out, 3)
		if issue["column"] != "Besuchsrhythmus" || issue["reason"] != "Eine Serie läuft an einem Wochentag; bitte je Wochentag eine Zeile anlegen" {
			t.Fatalf("row 3 = %v", issue)
		}
		w.run(t, content).expectStatus(t, http.StatusUnprocessableEntity)
		if got := len(w.seriesOf(t, clientID)); got != 0 {
			t.Fatalf("the refused import created %d series", got)
		}
	})

	// Story: vierzehntaegige-serien: Unbekannter Rhythmus im Serienimport
	t.Run("Unbekannter Rhythmus im Serienimport", func(t *testing.T) {
		w := newRhythmWorld(t)
		clientID, client := w.clientNamed(t)
		content := seriesFile(seriesRhythmHeader, []seriesRow{
			w.row(client, 1, "09:00", "10:00", "wöchentlich", ""),
			w.row(client, 2, "09:00", "10:00", "14-tägig", ""),
			w.row(client, 3, "09:00", "10:00", "wöchentlich", ""),
			w.row(client, 4, "09:00", "10:00", "monatlich", ""),
		}, 8)
		issue := issueAt(t, w.preview(t, content), 4)
		if issue["column"] != "Besuchsrhythmus" || issue["reason"] != "Unbekannter Besuchsrhythmus „monatlich“" {
			t.Fatalf("row 4 = %v", issue)
		}
		w.run(t, content).expectStatus(t, http.StatusUnprocessableEntity)
		if got := len(w.seriesOf(t, clientID)); got != 0 {
			t.Fatalf("the refused import created %d series", got)
		}
	})

	// Story: vierzehntaegige-serien: Abwechselnde Serien in einer Datei
	t.Run("Abwechselnde Serien in einer Datei", func(t *testing.T) {
		w := newRhythmWorld(t)
		firstID, first := w.clientNamed(t)
		secondID, second := w.clientNamed(t)
		content := seriesFile(seriesRhythmHeader, []seriesRow{
			w.row(first, 1, "10:00", "11:30", "14-tägig", day(w.monday)),
			w.row(second, 1, "10:00", "11:30", "14-tägig", day(w.monday.AddDate(0, 0, 7))),
		}, 8)
		if out := w.preview(t, content); out["errorCount"] != 0.0 {
			t.Fatalf("preview reports %v, want no conflict", out["errors"])
		}
		w.run(t, content).expectStatus(t, http.StatusOK)
		wantRhythm(t, w.seriesOnWeekday(t, firstID, 1), 2, day(w.monday))
		wantRhythm(t, w.seriesOnWeekday(t, secondID, 1), 2, day(w.monday.AddDate(0, 0, 7)))
	})

	// Story: vierzehntaegige-serien: Überschneidung in derselben Woche
	t.Run("Überschneidung in derselben Woche", func(t *testing.T) {
		w := newRhythmWorld(t)
		firstID, first := w.clientNamed(t)
		secondID, second := w.clientNamed(t)
		content := seriesFile(seriesRhythmHeader, []seriesRow{
			w.row(first, 1, "10:00", "11:30", "wöchentlich", ""),
			w.row(second, 1, "10:00", "11:30", "14-tägig", day(w.monday)),
		}, 8)
		out := w.preview(t, content)
		if out["mapping"].(map[string]any)["rhythm"] != "Besuchsrhythmus" {
			t.Fatalf("preview mapping = %v, want the rhythm column read", out["mapping"])
		}
		issue := issueAt(t, out, 2)
		if issue["reason"] != "Mitarbeiter:in hat bereits einen überschneidenden Einsatz in der Datei" {
			t.Fatalf("row 2 = %v", issue)
		}
		w.run(t, content).expectStatus(t, http.StatusUnprocessableEntity)
		if got := len(w.seriesOf(t, firstID)) + len(w.seriesOf(t, secondID)); got != 0 {
			t.Fatalf("the refused import created %d series", got)
		}
	})
}
