//go:build e2e

package e2etest

import (
	"encoding/base64"
	"net/http"
	"reflect"
	"strconv"
	"testing"
	"time"
)

// The journey of the three deploy milestones of the change betreuungsbedarf
// (tasks 2.2, 5.2 and 7.3), walked as one story with Matthias' real workbook
// through the public API: the office imports the clients, reads their demand
// on the client pages and plans a 14-day client; Nicole, the team lead, plans
// a client with two weekdays. It carries no "Story:" tag: every scenario it
// touches is tagged on the finer tests of story_betreuungsbedarf_test.go.

const careJourneyBook = "matthias-testdaten-besuchsrhythmus.xlsx"

// careJourneyClient is a client of the workbook with what its row asks for.
type careJourneyClient struct {
	name, first, last string
	demand            map[string]any
	needed            float64 // visits per week
	minutes           float64
}

func careJourneyClients(t *testing.T) []careJourneyClient {
	t.Helper()
	rhythms := map[string][2]float64{"wöchentlich 1x": {1, 1}, "wöchentlich 2x": {2, 1}, "14-tägig": {1, 2}}
	var clients []careJourneyClient
	for _, row := range sampleRows(t, "kunden-besuchsrhythmus-windows1252.csv") {
		rhythm, known := rhythms[row["Besuchsrhythmus"]]
		minutes, err := strconv.ParseFloat(row["Dauer je Besuch (Minuten)"], 64)
		if !known || err != nil {
			t.Fatalf("%s %s: rhythm %q and duration %q in the fixture", row["Vorname"], row["Nachname"],
				row["Besuchsrhythmus"], row["Dauer je Besuch (Minuten)"])
		}
		clients = append(clients, careJourneyClient{
			name: row["Vorname"] + " " + row["Nachname"], first: row["Vorname"], last: row["Nachname"],
			demand:  wantDemand(rhythm[0], rhythm[1], minutes),
			needed:  rhythm[0] / rhythm[1],
			minutes: minutes,
		})
	}
	if len(clients) != 20 {
		t.Fatalf("fixture holds %d clients, want 20", len(clients))
	}
	return clients
}

// scheduleSlot is the series with the id in the schedule of the week of monday,
// or nil when the week shows none.
func scheduleSlot(t *testing.T, who *session, monday time.Time, seriesID string) map[string]any {
	t.Helper()
	out := who.must(t, http.StatusOK, "GET", "/api/v1/schedule?weekStart="+day(monday), nil).object(t)
	for _, a := range out["assignments"].([]any) {
		if slot := a.(map[string]any); slot["id"] == seriesID {
			return slot
		}
	}
	return nil
}

func TestJourneyBetreuungsbedarf(t *testing.T) {
	w := newPlanWorld(t)
	office, nicole := w.office, w.nicole
	clients := careJourneyClients(t)
	week := w.demandWeek()

	samplePayers(t, office)
	t.Cleanup(func() {
		eraseSampleClients(t, office, "kunden-besuchsrhythmus-windows1252.csv")
		for _, c := range clients {
			if sampleClient(t, office, c.first, c.last) != nil {
				t.Errorf("cleanup left %s behind", c.name)
			}
		}
	})

	ids := map[string]string{}
	journey := t
	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !t.Run(name, run) {
			t.FailNow()
		}
	}

	// Milestone 5.2: Matthias imports his second workbook and sees the demand on the client pages.
	step("Matthias importiert die zweite Arbeitsmappe", func(t *testing.T) {
		body := map[string]any{"fileName": careJourneyBook, "contentBase64": base64.StdEncoding.EncodeToString(sampleFile(t, careJourneyBook)), "sheet": "Kunden"}
		preview := office.send(t, "POST", "/api/v1/import/clients/preview", body, nil).expectStatus(t, http.StatusOK).object(t)
		mapping := preview["mapping"].(map[string]any)
		if preview["totalRows"] != 20.0 || preview["errorCount"] != 0.0 ||
			mapping["careRhythm"] != "Besuchsrhythmus" || mapping["careMinutes"] != "Dauer je Besuch (Minuten)" {
			t.Fatalf("preview %v, want 20 rows without errors and both demand columns mapped", preview)
		}
		result := office.send(t, "POST", "/api/v1/import/clients", body, nil).expectStatus(t, http.StatusOK).object(t)
		if result["imported"] != 20.0 {
			t.Fatalf("imported = %v, want 20", result["imported"])
		}
	})

	step("Alle 20 Kundenseiten zeigen ihren Bedarf", func(t *testing.T) {
		for _, c := range clients {
			listed := sampleClient(t, office, c.first, c.last)
			if listed == nil {
				t.Fatalf("%s was not imported", c.name)
			}
			ids[c.name] = listed["id"].(string)
			if got := storedDemand(t, office, ids[c.name]); !reflect.DeepEqual(got, any(c.demand)) {
				t.Errorf("%s: client page shows care demand %v, want %v", c.name, got, c.demand)
			}
		}
	})

	step("Der offene Bedarf nennt alle 20 mit Soll und Ist", func(t *testing.T) {
		open := openDemand(t, office, week)
		byClient := map[string]map[string]any{}
		for _, item := range open {
			byClient[item["clientId"].(string)] = item
		}
		for _, c := range clients {
			entry := byClient[ids[c.name]]
			if entry == nil {
				t.Errorf("%s is missing in the open demand of the week of %s", c.name, day(week))
				continue
			}
			wantCoverage(t, entry, 0, c.needed, 0, c.needed*c.minutes)
			if entry["clientName"] != c.name {
				t.Errorf("entry of %s names %v", c.name, entry["clientName"])
			}
		}
	})

	// Milestone 2.2: Matthias creates a 14-day series, here for Werner Müller.
	var wernerSeries string
	step("Matthias plant Werner Müller als 14-tägige Serie", func(t *testing.T) {
		werner := ids["Werner Müller"]
		anchor := day(week)
		path := careDemandPath(werner) + "/candidates?weekdays=2&start=09:00&validFrom=" + day(week) + "&anchorWeek=" + anchor
		candidates := candidateIDs(office.must(t, http.StatusOK, "GET", path, nil).items(t))
		if len(candidates) == 0 {
			t.Fatal("no candidate for Werner Müller")
		}
		body := w.careSeriesBody(candidates[0], "09:00", 2)
		body["anchorWeek"] = anchor

		res := planUntilTheEnd(t, w, journey, office, werner, body).expectStatus(t, http.StatusCreated)

		series := res.items(t)
		if len(series) != 1 {
			t.Fatalf("answer %s, want one series", res.body)
		}
		s := series[0]
		if s["intervalWeeks"] != 2.0 || s["anchorWeek"] != anchor || s["weekday"] != 2.0 || s["startTime"] != "09:00" ||
			s["endTime"] != "12:00" || s["employeeId"] != candidates[0] || s["clientId"] != werner {
			t.Fatalf("series %v, want every second week from %s on Tuesday 09:00-12:00 with %s", s, anchor, candidates[0])
		}
		wernerSeries = s["id"].(string)
	})

	step("Die Serie steht im Dienstplan der Startwoche und zwei Wochen später", func(t *testing.T) {
		for offset, wantShown := range []bool{true, false, true} {
			slot := scheduleSlot(t, office, week.AddDate(0, 0, 7*offset), wernerSeries)
			if (slot != nil) != wantShown {
				t.Errorf("week +%d: schedule shows %v, want shown = %v", offset, slot, wantShown)
			}
			if slot != nil && (slot["intervalWeeks"] != 2.0 || slot["anchorWeek"] != day(week)) {
				t.Errorf("week +%d: slot %v, want the rhythm and its start week", offset, slot)
			}
		}
	})

	step("Werner Müller verlässt den offenen Bedarf", func(t *testing.T) {
		for _, monday := range []time.Time{week, week.AddDate(0, 0, 7)} {
			if entry := openEntry(t, office, monday, ids["Werner Müller"]); entry != nil {
				t.Fatalf("week of %s: Werner Müller is still open: %v", day(monday), entry)
			}
		}
	})

	// Milestone 7.3: Nicole plans Renate Lange with two weekdays.
	step("Nicole plant Renate Lange mit zwei Wochentagen", func(t *testing.T) {
		renate := ids["Renate Lange"]
		candidates := candidateIDs(w.candidates(t, nicole, renate, "1,4", "10:00"))
		if len(candidates) == 0 {
			t.Fatal("no candidate for Renate Lange in Nicole's team")
		}

		res := planUntilTheEnd(t, w, journey, nicole, renate, w.careSeriesBody(candidates[0], "10:00", 1, 4)).expectStatus(t, http.StatusCreated)

		series := res.items(t)
		if len(series) != 2 {
			t.Fatalf("answer %s, want two series", res.body)
		}
		for i, weekday := range []float64{1, 4} {
			s := series[i]
			if s["weekday"] != weekday || s["startTime"] != "10:00" || s["endTime"] != "11:30" ||
				s["intervalWeeks"] != 1.0 || s["employeeId"] != candidates[0] || s["clientId"] != renate {
				t.Fatalf("series %d = %v, want weekly on weekday %v, 10:00-11:30 with %s", i, s, weekday, candidates[0])
			}
		}
	})

	step("Renate Lange verschwindet, die übrigen bleiben offen", func(t *testing.T) {
		planned := map[string]bool{ids["Werner Müller"]: true, ids["Renate Lange"]: true}
		for _, who := range []*session{nicole, office} {
			open := map[string]map[string]any{}
			for _, item := range openDemand(t, who, week) {
				open[item["clientId"].(string)] = item
			}
			for _, c := range clients {
				entry := open[ids[c.name]]
				switch {
				case planned[ids[c.name]] && entry != nil:
					t.Errorf("%s sees %s on the open demand: %v", who.email, c.name, entry)
				case !planned[ids[c.name]] && entry == nil:
					t.Errorf("%s no longer sees %s on the open demand", who.email, c.name)
				case entry != nil:
					wantCoverage(t, entry, 0, c.needed, 0, c.needed*c.minutes)
				}
			}
		}
	})
}

// planUntilTheEnd plans the demand like planDemand, but removes the series when
// the whole journey ends, not when the step that planned it ends.
func planUntilTheEnd(t *testing.T, w *planWorld, journey *testing.T, who *session, clientID string, body map[string]any) response {
	t.Helper()
	res := who.send(t, "POST", careSeriesPath(clientID), body, nil)
	if res.status == http.StatusCreated {
		for _, item := range res.items(t) {
			w.removeSeriesLater(journey, clientID, item["id"].(string))
		}
	}
	return res
}
