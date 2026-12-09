//go:build e2e

package e2etest

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// The journey of the deploy milestone of the change serienimport-14-taegig
// (task 2.1): Matthias imports his clients, then an Einsatzplan with weekly and
// 14-day rows, and the schedule shows each series only in its weeks. The
// employee of the file is an E2E employee, so no demo employee is touched. It
// carries no "Story:" tag: the scenarios are tagged on the finer tests of
// story_serienimport_14_taegig_test.go.
func TestJourneySerienimport14Taegig(t *testing.T) {
	w := newPlanWorld(t)
	office := w.office
	employeeID := w.employee(t, "E2E Team")
	employee := office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+employeeID, nil).object(t)
	plan := strings.ReplaceAll(string(sampleFile(t, "einsatzplan-14-taegig.csv")), "{Mitarbeiter}", fullName(employee))

	samplePayers(t, office)
	const clientsCSV = "kunden-utf8-bom.csv"
	t.Cleanup(func() {
		for _, row := range sampleRows(t, "kunden-windows1252.csv") {
			client := sampleClient(t, office, row["Vorname"], row["Nachname"])
			if client == nil {
				continue
			}
			id := client["id"].(string)
			for _, a := range office.must(t, http.StatusOK, "GET", "/api/v1/assignments", nil).items(t) {
				if a["clientId"] == id {
					office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+a["id"].(string), nil)
				}
			}
			for _, v := range office.must(t, http.StatusOK, "GET", "/api/v1/visits?clientId="+id, nil).items(t) {
				if v["status"] == "planned" || v["status"] == "in_progress" {
					office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+v["id"].(string)+"/cancel",
						map[string]any{"status": "missed", "reason": e2ePrefix + " cleanup"})
				}
			}
			eraseRecord(t, office, "clients", id, fullName(client))
		}
	})

	journey := t
	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !journey.Run(name, run) {
			journey.FailNow()
		}
	}

	step("Matthias importiert seine Kunden", func(t *testing.T) {
		sampleImport(t, office, "clients", false, clientsCSV, sampleFile(t, clientsCSV), nil, "").expectStatus(t, http.StatusOK)
	})

	step("Die Vorschau ordnet Rhythmus und Startwoche von selbst zu", func(t *testing.T) {
		out := importPreview(t, office, "assignments", "einsatzplan-14-taegig.csv", plan, nil, "").expectStatus(t, http.StatusOK).object(t)
		mapping := out["mapping"].(map[string]any)
		if out["totalRows"] != 5.0 || out["errorCount"] != 0.0 || mapping["rhythm"] != "Besuchsrhythmus" || mapping["anchorWeek"] != "Startwoche" {
			t.Fatalf("preview %v, want 5 rows without errors and both columns mapped", out)
		}
	})

	step("Der Import legt die Serien an", func(t *testing.T) {
		res := importRun(t, office, "assignments", "einsatzplan-14-taegig.csv", plan, nil, "").expectStatus(t, http.StatusOK).object(t)
		if res["imported"] != 5.0 {
			t.Fatalf("imported = %v, want 5", res["imported"])
		}
	})

	// Per client: weekday, whether the series is 14-day, and the weeks (from 2027-01-04) it runs in.
	type want struct {
		first, last string
		interval    float64
		anchor      string
		weeks       [3]bool // week of 4, 11 and 18 January 2027
	}
	series := []want{
		{"Werner", "Müller", 2, "2027-01-11", [3]bool{false, true, false}},
		{"Hans", "Becker", 2, "2027-01-04", [3]bool{true, false, true}},
		{"Helga", "Schneider", 2, "2027-01-11", [3]bool{false, true, false}},
		{"Ingrid", "Weber", 1, "", [3]bool{true, true, true}},
		{"Karl-Heinz", "Fischer", 2, "2027-01-11", [3]bool{false, true, false}},
	}
	step("Der Dienstplan zeigt jede Serie nur in ihren Wochen", func(t *testing.T) {
		monday := time.Date(2027, 1, 4, 0, 0, 0, 0, time.Local)
		for _, s := range series {
			client := sampleClient(t, office, s.first, s.last)
			if client == nil {
				t.Fatalf("%s %s was not imported", s.first, s.last)
			}
			var found map[string]any
			for _, a := range office.must(t, http.StatusOK, "GET", "/api/v1/assignments", nil).items(t) {
				if a["clientId"] == client["id"] {
					found = a
				}
			}
			if found == nil {
				t.Fatalf("%s %s has no series", s.first, s.last)
			}
			wantRhythm(t, found, s.interval, s.anchor)
			for i, runs := range s.weeks {
				shown := scheduleSlot(t, office, monday.AddDate(0, 0, 7*i), found["id"].(string)) != nil
				if shown != runs {
					t.Errorf("%s %s shown in the week of %s = %v, want %v", s.first, s.last, day(monday.AddDate(0, 0, 7*i)), shown, runs)
				}
			}
		}
	})
}
