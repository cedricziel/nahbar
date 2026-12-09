//go:build e2e

package e2etest

import (
	"crypto/rand"
	"net/http"
	"sort"
	"strings"
	"testing"
)

// The deploy milestone of the change bedarf-leistungsart (task 5.1), walked as
// one story through the public API with the rows of Matthias' client list: the
// office imports them with a "Leistung" column, the client pages and the open
// demand show the service type, and Nicole, the team lead, plans a series
// without choosing a service. Every scenario it touches is tagged on the finer
// tests of story_bedarf_leistungsart_test.go.
func TestJourneyBedarfLeistungsart(t *testing.T) {
	w := newPlanWorld(t)
	office := w.office
	rows := sampleRows(t, "kunden-besuchsrhythmus-windows1252.csv")
	alltagID, alltag, _ := storyServiceTypeNamed(t, office, "Alltagsbegleitung", "E"+rand.Text()[:6])
	hausID, haus, _ := storyServiceTypeNamed(t, office, "Hauswirtschaft", "E"+rand.Text()[:6])
	t.Cleanup(func() { eraseSampleClients(t, office, "kunden-besuchsrhythmus-windows1252.csv") })
	samplePayers(t, office)

	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !t.Run(name, run) {
			t.FailNow()
		}
	}

	// A list of the sample clients with a "Leistung" column: twice weekly gets
	// Alltagsbegleitung, the 14-day rhythm Hauswirtschaft, once weekly stays empty.
	want := map[string]string{}
	var columns []string
	for key := range rows[0] {
		columns = append(columns, key)
	}
	sort.Strings(columns)
	var lines [][]string
	for _, row := range rows {
		service := ""
		switch row["Besuchsrhythmus"] {
		case "wöchentlich 2x":
			service = strings.ToUpper(alltag)
			want[row["Vorname"]+" "+row["Nachname"]] = alltagID
		case "14-tägig":
			service = haus
			want[row["Vorname"]+" "+row["Nachname"]] = hausID
		default:
			want[row["Vorname"]+" "+row["Nachname"]] = ""
		}
		line := make([]string, 0, len(columns)+1)
		for _, key := range columns {
			line = append(line, row[key])
		}
		lines = append(lines, append(line, service))
	}
	content := csvFile(strings.Join(append(columns, "Leistung"), ";"), lines)

	ids := map[string]string{}
	step("Matthias importiert die Kundenliste mit Leistung", func(t *testing.T) {
		preview := importPreview(t, office, "clients", "kunden-leistung.csv", content, nil, "").
			expectStatus(t, http.StatusOK).object(t)
		mapping := preview["mapping"].(map[string]any)
		if preview["errorCount"] != 0.0 || mapping["careServiceType"] != "Leistung" {
			t.Fatalf("preview %v, want no errors and the Leistung column mapped", preview)
		}
		importRun(t, office, "clients", "kunden-leistung.csv", content, nil, "").expectStatus(t, http.StatusOK)
	})

	step("Die Kundenseiten zeigen die Leistungsart", func(t *testing.T) {
		for name, typeID := range want {
			first, last, _ := strings.Cut(name, " ")
			listed := sampleClient(t, office, first, last)
			if listed == nil {
				t.Fatalf("%s was not imported", name)
			}
			ids[name] = listed["id"].(string)
			got := storedDemandMap(t, office, ids[name])
			if typeID == "" && got["serviceTypeId"] != nil || typeID != "" && got["serviceTypeId"] != typeID {
				t.Errorf("%s: care demand %v, want service type %q", name, got, typeID)
			}
		}
	})

	step("Der offene Bedarf nennt die Leistungsart", func(t *testing.T) {
		for name, typeID := range want {
			entry := openEntry(t, office, w.demandWeek(), ids[name])
			if entry == nil {
				t.Fatalf("%s is missing in the open demand", name)
			}
			if (typeID == "") != (entry["serviceTypeId"] == nil) || typeID != "" && entry["serviceTypeId"] != typeID {
				t.Errorf("%s: open demand %v, want service type %q", name, entry, typeID)
			}
		}
	})

	step("Nicole plant ohne Leistung und die Serien tragen die Leistungsart", func(t *testing.T) {
		id := ids["Renate Lange"]
		team := e2ePrefix + " Leistung " + strings.ToLower(rand.Text()[:8])
		own := w.employee(t, team)
		lead := storyLoginAs(t, office, "teamlead", own, "")

		res := w.planDemand(t, lead, id, w.careBody(own, "10:00", 1, 4))

		res.expectStatus(t, http.StatusCreated)
		wantSeriesType(t, res, alltagID, 2)
		if entry := openEntry(t, office, w.demandWeek(), id); entry != nil {
			t.Fatalf("the demand is planned, the client is still open: %v", entry)
		}
	})
}
