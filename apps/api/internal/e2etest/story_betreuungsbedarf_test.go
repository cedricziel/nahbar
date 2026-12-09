//go:build e2e

package e2etest

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

const careImportHeader = "Nachname;Vorname;Geburtsdatum;Besuchsrhythmus;Dauer je Besuch (Minuten)"

// careImport is a client list whose rows carry the rhythm and the duration; the
// last names share a per-test prefix so the clients can be found and removed.
type careImport struct {
	prefix string
	rows   [][]string
}

func newCareImport() *careImport {
	return &careImport{prefix: "E2E Bedarf " + rand.Text()[:6]}
}

// add appends a client and returns the last name it gets.
func (c *careImport) add(rhythm, minutes string) string {
	name := fmt.Sprintf("%s %d", c.prefix, len(c.rows)+1)
	c.rows = append(c.rows, []string{name, "Kunde", "01.02.1940", rhythm, minutes})
	return name
}

func (c *careImport) content() string { return csvFile(careImportHeader, c.rows) }

func (c *careImport) run(t *testing.T, s *session) response {
	t.Helper()
	t.Cleanup(func() {
		for _, client := range clientsNamed(t, s, c.prefix) {
			eraseRecord(t, s, "clients", client["id"].(string), fullName(client))
		}
	})
	return importRun(t, s, "clients", "kunden-besuchsrhythmus.csv", c.content(), nil, "")
}

// sampleClient finds an imported client of the sample data by name.
func sampleClient(t *testing.T, s *session, first, last string) map[string]any {
	t.Helper()
	for _, client := range clientsNamed(t, s, last) {
		if client["firstName"] == first && client["lastName"] == last {
			return client
		}
	}
	return nil
}

// eraseSampleClients removes the clients of a sample CSV again.
func eraseSampleClients(t *testing.T, s *session, csvName string) {
	t.Helper()
	for _, row := range sampleRows(t, csvName) {
		if client := sampleClient(t, s, row["Vorname"], row["Nachname"]); client != nil {
			eraseRecord(t, s, "clients", client["id"].(string), fullName(client))
		}
	}
}

// demandOf is the care demand of the one imported client with this last name.
func demandOf(t *testing.T, s *session, lastName string) any {
	t.Helper()
	found := clientsNamed(t, s, lastName)
	if len(found) != 1 {
		t.Fatalf("clients named %q: %v, want the one imported", lastName, found)
	}
	return found[0]["careDemand"]
}

func wantDemand(visits, intervalWeeks, minutes any) map[string]any {
	return map[string]any{"visits": visits, "intervalWeeks": intervalWeeks, "minutes": minutes}
}

const careDemandMinutesMessage = "Die Dauer je Besuch muss zwischen 15 und 600 Minuten liegen"

func careDemandPath(clientID string) string { return "/api/v1/clients/" + clientID + "/care-demand" }

func demand(visits, intervalWeeks, minutes any) map[string]any {
	return map[string]any{"visits": visits, "intervalWeeks": intervalWeeks, "minutes": minutes}
}

// storedDemand reads the care demand of a client as the client page gets it.
func storedDemand(t *testing.T, s *session, clientID string) any {
	t.Helper()
	return s.must(t, http.StatusOK, "GET", "/api/v1/clients/"+clientID, nil).object(t)["careDemand"]
}

// wantRefused checks a 422 that names the field and shows its German reason.
func wantRefused(t *testing.T, res response, field string) {
	t.Helper()
	if res.status != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, want 422: %s", res.status, res.body)
	}
	body := res.object(t)
	fields, _ := body["fields"].(map[string]any)
	messages, _ := body["messages"].(map[string]any)
	if fields[field] == nil || messages[field] == nil {
		t.Fatalf("answer %v, want field %s with a German message", body, field)
	}
}

// Scenarios of openspec/changes/betreuungsbedarf: the care demand on the client,
// its import from testdata/matthias/matthias-testdaten-besuchsrhythmus.xlsx,
// the open demand in planning and turning it into series.
func TestStoriesBetreuungsbedarf(t *testing.T) {
	// Story: betreuungsbedarf: Bedarf erfassen
	t.Run("Bedarf erfassen", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		me := office.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)
		id := createStoryClient(t, office, newStoryClient())["id"].(string)

		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(2, 1, 90))

		want := map[string]any{"visits": float64(2), "intervalWeeks": float64(1), "minutes": float64(90)}
		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, want) {
			t.Fatalf("care demand = %v, want %v", got, want)
		}
		newest, _ := historyOf(t, office, "client", id)
		detail := versionOf(t, office, "client", id, int(newest[0]["version"].(float64)))
		state := detail["state"].(map[string]any)
		if newest[0]["actorUserId"] != me["id"] || state["care_visits"] != float64(2) ||
			state["care_interval_weeks"] != float64(1) || state["care_minutes"] != float64(90) {
			t.Fatalf("newest version = %v, state %v, want the editor and the new values", newest[0], state)
		}
	})

	// Story: betreuungsbedarf: Bedarf ändern und entfernen
	t.Run("Bedarf ändern und entfernen", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		id := createStoryClient(t, office, newStoryClient())["id"].(string)
		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(2, 1, 90))

		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(1, 2, 120))
		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, map[string]any{"visits": float64(1), "intervalWeeks": float64(2), "minutes": float64(120)}) {
			t.Fatalf("care demand = %v, want 14-tägig with 120 minutes", got)
		}

		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(1, 2, nil))
		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, map[string]any{"visits": float64(1), "intervalWeeks": float64(2), "minutes": nil}) {
			t.Fatalf("care demand = %v, want 14-tägig with the duration missing", got)
		}
	})

	// Story: betreuungsbedarf: Unplausible Dauer
	t.Run("Unplausible Dauer", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		id := createStoryClient(t, office, newStoryClient())["id"].(string)
		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(2, 1, 90))
		kept := storedDemand(t, office, id)

		for _, minutes := range []int{10, 601} {
			res := office.send(t, "PUT", careDemandPath(id), demand(2, 1, minutes), nil)
			wantRefused(t, res, "careDemand.minutes")
			if got := res.object(t)["messages"].(map[string]any)["careDemand.minutes"]; got != careDemandMinutesMessage {
				t.Fatalf("message for %d minutes = %q, want %q", minutes, got, careDemandMinutesMessage)
			}
		}
		client := newStoryClient()
		client["careDemand"] = demand(nil, nil, 10)
		wantRefused(t, office.send(t, "POST", "/api/v1/clients", client, nil), "careDemand.minutes")
		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, kept) {
			t.Fatalf("care demand = %v after the refusals, want %v", got, kept)
		}
	})

	// Story: betreuungsbedarf: Unzulässiger Rhythmus
	t.Run("Unzulässiger Rhythmus", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		id := createStoryClient(t, office, newStoryClient())["id"].(string)
		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(2, 1, 90))
		kept := storedDemand(t, office, id)

		for _, rhythm := range [][2]any{{2, 2}, {8, 1}, {0, 1}, {1, 3}, {1, nil}, {nil, 1}} {
			wantRefused(t, office.send(t, "PUT", careDemandPath(id), demand(rhythm[0], rhythm[1], 90), nil), "careDemand.rhythm")
		}
		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, kept) {
			t.Fatalf("care demand = %v after the refusals, want %v", got, kept)
		}
	})

	// Story: betreuungsbedarf: Kunde ohne Bedarf
	t.Run("Kunde ohne Bedarf", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.demandClient(t, "active", nil, nil, nil)

		page := w.office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+id, nil).object(t)
		if value, present := page["careDemand"]; !present || value != nil {
			t.Fatalf("client without demand = %v, want careDemand null", page)
		}
		if entry := openEntry(t, w.office, w.demandWeek(), id); entry != nil {
			t.Fatalf("client without demand is on the open demand: %v", entry)
		}
	})

	// Story: betreuungsbedarf: Matthias' Kundenliste mit Bedarf
	t.Run("Matthias' Kundenliste mit Bedarf", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		const book = "matthias-testdaten-besuchsrhythmus.xlsx"
		samplePayers(t, office)
		t.Cleanup(func() { eraseSampleClients(t, office, "kunden-besuchsrhythmus-windows1252.csv") })
		body := map[string]any{"fileName": book, "contentBase64": base64.StdEncoding.EncodeToString(sampleFile(t, book)), "sheet": "Kunden"}
		send := func(path string) response { return office.send(t, "POST", "/api/v1/import/clients"+path, body, nil) }

		preview := send("/preview").expectStatus(t, http.StatusOK).object(t)
		mapping := preview["mapping"].(map[string]any)
		if mapping["careRhythm"] != "Besuchsrhythmus" || mapping["careMinutes"] != "Dauer je Besuch (Minuten)" || preview["errorCount"] != 0.0 {
			t.Fatalf("preview mapping %v, errors %v, want both columns mapped by themselves", mapping, preview["errors"])
		}
		send("").expectStatus(t, http.StatusOK)

		for who, want := range map[[2]string]map[string]any{
			{"Helga", "Schneider"}: wantDemand(1.0, 1.0, 120.0),
			{"Werner", "Müller"}:   wantDemand(1.0, 2.0, 180.0),
			{"Renate", "Lange"}:    wantDemand(2.0, 1.0, 90.0),
		} {
			client := sampleClient(t, office, who[0], who[1])
			if client == nil || !reflect.DeepEqual(client["careDemand"], want) {
				t.Fatalf("%s %s: client %v, want care demand %v", who[0], who[1], client, want)
			}
		}
	})

	// Story: betreuungsbedarf: Schreibweisen des Rhythmus
	t.Run("Schreibweisen des Rhythmus", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		list := newCareImport()
		var names []string
		for _, rhythm := range []string{"1x wöchentlich", "zweimal wöchentlich", "alle 14 Tage", "Vierzehntägig"} {
			names = append(names, list.add(rhythm, "60"))
		}

		list.run(t, office).expectStatus(t, http.StatusOK)

		for i, want := range []map[string]any{
			wantDemand(1.0, 1.0, 60.0), wantDemand(2.0, 1.0, 60.0), wantDemand(1.0, 2.0, 60.0), wantDemand(1.0, 2.0, 60.0),
		} {
			if got := demandOf(t, office, names[i]); !reflect.DeepEqual(got, want) {
				t.Errorf("%q: care demand %v, want %v", list.rows[i][3], got, want)
			}
		}
	})

	// Story: betreuungsbedarf: Unbekannter Rhythmus
	t.Run("Unbekannter Rhythmus", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		list := newCareImport()
		for _, rhythm := range []string{"wöchentlich 1x", "14-tägig", "1x wöchentlich", "monatlich", "wöchentlich 2x"} {
			list.add(rhythm, "60")
		}

		res := list.run(t, office).expectStatus(t, http.StatusUnprocessableEntity).object(t)

		issue := issueAt(t, res, 4)
		if issue["column"] != "Besuchsrhythmus" || issue["reason"] != "Unbekannter Besuchsrhythmus „monatlich“" || res["errorRows"] != 1.0 {
			t.Fatalf("answer %v, want only row 4 refused with the unknown rhythm", res)
		}
		if created := clientsNamed(t, office, list.prefix); len(created) != 0 {
			t.Fatalf("a refused import created %d clients", len(created))
		}
	})

	// Story: betreuungsbedarf: Unplausible Dauer im Import
	t.Run("Unplausible Dauer im Import", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		list := newCareImport()
		for _, minutes := range []string{"60", "90", "120", "45", "30", "5", "60"} {
			list.add("wöchentlich 1x", minutes)
		}

		res := list.run(t, office).expectStatus(t, http.StatusUnprocessableEntity).object(t)

		issue := issueAt(t, res, 6)
		if issue["column"] != "Dauer je Besuch (Minuten)" || issue["reason"] != careDemandMinutesMessage || res["errorRows"] != 1.0 {
			t.Fatalf("answer %v, want only row 6 refused with the duration range", res)
		}
		if created := clientsNamed(t, office, list.prefix); len(created) != 0 {
			t.Fatalf("a refused import created %d clients", len(created))
		}
	})

	// Story: betreuungsbedarf: Fehlende Angaben im Import
	t.Run("Fehlende Angaben im Import", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		list := newCareImport()
		withoutMinutes := list.add("wöchentlich 2x", "")
		withoutRhythm := list.add("", "90 Min.")

		list.run(t, office).expectStatus(t, http.StatusOK)

		if got := demandOf(t, office, withoutMinutes); !reflect.DeepEqual(got, wantDemand(2.0, 1.0, nil)) {
			t.Errorf("client without duration: care demand %v, want only the rhythm", got)
		}
		if got := demandOf(t, office, withoutRhythm); !reflect.DeepEqual(got, wantDemand(nil, nil, 90.0)) {
			t.Errorf("client without rhythm: care demand %v, want only the duration", got)
		}
	})

	// Story: betreuungsbedarf: Ungeplanter Kunde erscheint
	t.Run("Ungeplanter Kunde erscheint", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.demandClient(t, "active", 2, 1, 90)

		wantCoverage(t, openEntry(t, w.nicole, w.demandWeek(), id), 0, 2, 0, 180.0)
	})

	// Story: betreuungsbedarf: 14-tägiger Bedarf zählt halb
	t.Run("14-tägiger Bedarf zählt halb", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.demandClient(t, "active", 1, 2, 180)
		before := openEntry(t, w.office, w.demandWeek(), id)
		wantCoverage(t, before, 0, 0.5, 0, 90.0)

		w.demandSeries(t, seriesSpec{clientID: id, employeeID: w.employee(t, "E2E Team"), weekday: 2, start: "09:00", end: "12:00",
			intervalWeeks: 2, anchorWeek: day(w.demandWeek())})

		for _, week := range []time.Time{w.demandWeek(), w.demandWeek().AddDate(0, 0, 7)} {
			if entry := openEntry(t, w.office, week, id); entry != nil {
				t.Fatalf("week of %s: a covered 14-day demand is open: %v", day(week), entry)
			}
		}
	})

	// Story: betreuungsbedarf: Teilweise gedeckter Bedarf
	t.Run("Teilweise gedeckter Bedarf", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.demandClient(t, "active", 2, 1, 90)
		w.demandSeries(t, seriesSpec{clientID: id, employeeID: w.employee(t, "E2E Team"), weekday: 1, start: "10:00", end: "11:30"})

		wantCoverage(t, openEntry(t, w.office, w.demandWeek(), id), 1, 2, 90, 180.0)
	})

	// Story: betreuungsbedarf: Zu kurze Serie
	t.Run("Zu kurze Serie", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.demandClient(t, "active", 1, 1, 120)
		w.demandSeries(t, seriesSpec{clientID: id, employeeID: w.employee(t, "E2E Team"), weekday: 1, start: "10:00", end: "11:30"})

		wantCoverage(t, openEntry(t, w.office, w.demandWeek(), id), 1, 1, 90, 120.0)
	})

	// Story: betreuungsbedarf: Eine lange Serie ersetzt keine zwei Besuche
	t.Run("Eine lange Serie ersetzt keine zwei Besuche", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.demandClient(t, "active", 2, 1, 90)
		w.demandSeries(t, seriesSpec{clientID: id, employeeID: w.employee(t, "E2E Team"), weekday: 1, start: "10:00", end: "13:00"})

		wantCoverage(t, openEntry(t, w.office, w.demandWeek(), id), 1, 2, 180, 180.0)
	})

	// Story: betreuungsbedarf: Liste aktualisiert sich
	t.Run("Liste aktualisiert sich", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.demandClient(t, "active", 2, 1, 90)
		employee := w.employee(t, "E2E Team")
		first := seriesSpec{clientID: id, employeeID: employee, weekday: 1, start: "10:00", end: "11:30"}
		firstID := w.demandSeries(t, first)
		wantCoverage(t, openEntry(t, w.office, w.demandWeek(), id), 1, 2, 90, 180.0)

		w.demandSeries(t, seriesSpec{clientID: id, employeeID: employee, weekday: 3, start: "10:00", end: "11:30"})
		if entry := openEntry(t, w.office, w.demandWeek(), id); entry != nil {
			t.Fatalf("two series cover the demand, the client is still open: %v", entry)
		}

		_, monthEnd := monthBounds(w.day)
		first.validTo = day(monthEnd)
		w.office.must(t, http.StatusOK, "PUT", "/api/v1/assignments/"+firstID, w.seriesBody(first))
		if entry := openEntry(t, w.office, w.demandWeek(), id); entry != nil {
			t.Fatalf("both series run until the end of the month, the client is open: %v", entry)
		}
		afterwards := mondayOf(monthEnd).AddDate(0, 0, 7)
		wantCoverage(t, openEntry(t, w.office, afterwards, id), 1, 2, 90, 180.0)
	})

	// Story: betreuungsbedarf: Bedarf ohne Dauer
	t.Run("Bedarf ohne Dauer", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.demandClient(t, "active", 1, 2, nil)

		entry := openEntry(t, w.office, w.demandWeek(), id)

		wantCoverage(t, entry, 0, 0.5, 0, nil)
		if entry["minutes"] != nil {
			t.Fatalf("entry %v, want no duration", entry)
		}
	})

	// Story: betreuungsbedarf: Inaktive Kunden fehlen
	t.Run("Inaktive Kunden fehlen", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.demandClient(t, "paused", 2, 1, 90)

		if entry := openEntry(t, w.office, w.demandWeek(), id); entry != nil {
			t.Fatalf("paused client is on the open demand: %v", entry)
		}
	})

	// Story: betreuungsbedarf: Zwei Wochentage einplanen
	t.Run("Zwei Wochentage einplanen", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.demandClient(t, "active", 2, 1, 90)
		petra := w.employee(t, "E2E Team")

		res := w.planDemand(t, w.office, id, w.careSeriesBody(petra, "10:00", 1, 4))

		res.expectStatus(t, http.StatusCreated)
		series := res.items(t)
		if len(series) != 2 {
			t.Fatalf("answer %s, want two series", res.body)
		}
		for i, weekday := range []float64{1, 4} {
			s := series[i]
			if s["weekday"] != weekday || s["startTime"] != "10:00" || s["endTime"] != "11:30" ||
				s["intervalWeeks"] != 1.0 || s["employeeId"] != petra || s["clientId"] != id {
				t.Fatalf("series %d = %v, want weekly on weekday %v, 10:00-11:30 with Petra", i, s, weekday)
			}
		}
		if entry := openEntry(t, w.office, w.demandWeek(), id); entry != nil {
			t.Fatalf("the demand is planned, the client is still open: %v", entry)
		}
	})

	// Story: betreuungsbedarf: 14-tägigen Bedarf einplanen
	t.Run("14-tägigen Bedarf einplanen", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.demandClient(t, "active", 1, 2, 180)
		petra := w.employee(t, "E2E Team")
		body := w.careSeriesBody(petra, "09:00", 2)
		body["anchorWeek"] = day(w.demandWeek())

		res := w.planDemand(t, w.office, id, body)

		res.expectStatus(t, http.StatusCreated)
		series := res.items(t)
		if len(series) != 1 {
			t.Fatalf("answer %s, want one series", res.body)
		}
		s := series[0]
		if s["weekday"] != 2.0 || s["startTime"] != "09:00" || s["endTime"] != "12:00" ||
			s["intervalWeeks"] != 2.0 || s["anchorWeek"] != day(w.demandWeek()) {
			t.Fatalf("series = %v, want every second week on Tuesday, 09:00-12:00 from the chosen week", s)
		}
	})

	// Story: betreuungsbedarf: Vorschläge für die Betreuungskraft
	t.Run("Vorschläge für die Betreuungskraft", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.demandClient(t, "active", 2, 1, 90)
		petra := w.employee(t, "E2E Team")
		kathrin := w.employee(t, "E2E Team")
		claudia := w.employee(t, "E2E Team")
		sandra := w.employee(t, "E2E Team")
		w.office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+id, map[string]any{
			"preferredEmployeeIds": []string{petra}, "excludedEmployeeIds": []string{kathrin},
		})
		w.demandSeries(t, seriesSpec{clientID: w.client(t)["id"].(string), employeeID: claudia, weekday: 1, start: "09:00", end: "11:00"})

		items := w.candidates(t, w.office, id, "1", "10:00")

		ids := candidateIDs(items)
		if len(ids) == 0 || ids[0] != petra {
			t.Fatalf("suggestions %v, want Petra on top", ids)
		}
		if reasons := stringsOf(items[0]["reasons"]); len(reasons) == 0 || reasons[0] != "bevorzugt" {
			t.Fatalf("Petra's reasons = %v, want bevorzugt", items[0]["reasons"])
		}
		if !contains(ids, sandra) || contains(ids, kathrin) || contains(ids, claudia) {
			t.Fatalf("suggestions %v, want Sandra, but neither the excluded Kathrin nor the busy Claudia", ids)
		}
		wantCoverage(t, openEntry(t, w.office, w.demandWeek(), id), 0, 2, 0, 180.0)
	})

	// Story: betreuungsbedarf: Konflikt verhindert alle Serien
	t.Run("Konflikt verhindert alle Serien", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.demandClient(t, "active", 2, 1, 90)
		petra := w.employee(t, "E2E Team")
		w.demandSeries(t, seriesSpec{clientID: w.client(t)["id"].(string), employeeID: petra, weekday: 4, start: "10:00", end: "11:00"})

		res := w.planDemand(t, w.office, id, w.careSeriesBody(petra, "10:00", 1, 4))

		res.expectStatus(t, http.StatusConflict)
		answer := res.object(t)
		byWeekday, _ := answer["conflictsByWeekday"].(map[string]any)
		if _, monday := byWeekday["1"]; monday || len(byWeekday["4"].([]any)) == 0 {
			t.Fatalf("answer %v, want a conflict on Thursday only", answer)
		}
		if conflicts := stringsOf(answer["conflicts"]); len(conflicts) != 1 || !strings.HasPrefix(conflicts[0], "Donnerstag: ") {
			t.Fatalf("conflicts %v, want the one on Thursday", conflicts)
		}
		wantCoverage(t, openEntry(t, w.office, w.demandWeek(), id), 0, 2, 0, 180.0)
	})

	// Story: betreuungsbedarf: Mehr Wochentage als Bedarf
	t.Run("Mehr Wochentage als Bedarf", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.demandClient(t, "active", 1, 1, 120)

		res := w.planDemand(t, w.office, id, w.careSeriesBody(w.employee(t, "E2E Team"), "10:00", 1, 3))

		res.expectStatus(t, http.StatusUnprocessableEntity)
		if message, _ := res.object(t)["error"].(string); !strings.Contains(message, "nur noch 1 Besuch je Woche") {
			t.Fatalf("answer %s, want the hint that one visit per week is missing", res.body)
		}
		wantCoverage(t, openEntry(t, w.office, w.demandWeek(), id), 0, 1, 0, 120.0)
	})

	// Story: betreuungsbedarf: Bedarf auf zwei Betreuungskräfte verteilen
	t.Run("Bedarf auf zwei Betreuungskräfte verteilen", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.demandClient(t, "active", 2, 1, 90)
		petra, sandra := w.employee(t, "E2E Team"), w.employee(t, "E2E Team")

		w.planDemand(t, w.office, id, w.careSeriesBody(petra, "10:00", 1)).expectStatus(t, http.StatusCreated)

		wantCoverage(t, openEntry(t, w.office, w.demandWeek(), id), 1, 2, 90, 180.0)
		w.planDemand(t, w.office, id, w.careSeriesBody(sandra, "10:00", 4)).expectStatus(t, http.StatusCreated)
		if entry := openEntry(t, w.office, w.demandWeek(), id); entry != nil {
			t.Fatalf("both visits are planned, the client is still open: %v", entry)
		}
	})

	// Story: betreuungsbedarf: Teamleitung pflegt den Bedarf
	t.Run("Teamleitung pflegt den Bedarf", func(t *testing.T) {
		base := baseURL(t)
		office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		teamlead := login(t, base, envOr("E2E_TEAMLEAD_EMAIL", "team@matthias.de"))
		client := newStoryClient()
		id := createStoryClient(t, office, client)["id"].(string)
		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(2, 1, 90))

		teamlead.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(2, 1, 120))

		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, map[string]any{"visits": float64(2), "intervalWeeks": float64(1), "minutes": float64(120)}) {
			t.Fatalf("care demand = %v, want 120 minutes", got)
		}
		teamlead.must(t, http.StatusForbidden, "PUT", "/api/v1/clients/"+id, map[string]any{"phone": "0211 555555"})
	})

	// Story: betreuungsbedarf: Betreuungskraft ohne Zugriff
	t.Run("Betreuungskraft ohne Zugriff", func(t *testing.T) {
		base := baseURL(t)
		office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		field := login(t, base, envOr("E2E_FIELD_EMAIL", "feld@matthias.de"))
		id := createStoryClient(t, office, newStoryClient())["id"].(string)
		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(2, 1, 90))

		field.must(t, http.StatusForbidden, "PUT", careDemandPath(id), demand(1, 1, 60))

		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, map[string]any{"visits": float64(2), "intervalWeeks": float64(1), "minutes": float64(90)}) {
			t.Fatalf("care demand = %v, want it unchanged", got)
		}
		field.must(t, http.StatusForbidden, "GET", "/api/v1/care-demand/open", nil)
	})

	// Story: betreuungsbedarf: Kundin sieht ihren Bedarf
	t.Run("Kundin sieht ihren Bedarf", func(t *testing.T) {
		base := baseURL(t)
		office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		customer := login(t, base, envOr("E2E_CLIENT_EMAIL", "kunde@matthias.de"))
		own := customer.must(t, http.StatusOK, "GET", "/api/v1/clients", nil).items(t)
		if len(own) != 1 {
			t.Fatalf("clients of the customer login = %v, want only the own record", own)
		}
		id := own[0]["id"].(string)
		t.Cleanup(func() { office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(nil, nil, nil)) })
		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(2, 1, 90))

		want := map[string]any{"visits": float64(2), "intervalWeeks": float64(1), "minutes": float64(90)}
		if got := storedDemand(t, customer, id); !reflect.DeepEqual(got, want) {
			t.Fatalf("care demand in the customer's own data = %v, want %v", got, want)
		}
		customer.must(t, http.StatusForbidden, "PUT", careDemandPath(id), demand(1, 1, 60))
		customer.must(t, http.StatusForbidden, "PUT", "/api/v1/clients/"+id, map[string]any{"careDemand": demand(1, 1, 60)})
		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, want) {
			t.Fatalf("care demand = %v after the refused changes, want %v", got, want)
		}
	})

	// Story: betreuungsbedarf: Teamleitung plant nur ihr Team ein
	t.Run("Teamleitung plant nur ihr Team ein", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.demandClient(t, "active", 2, 1, 90)
		team := e2ePrefix + " Bedarf " + strings.ToLower(rand.Text()[:8])
		own, colleague := w.employee(t, team), w.employee(t, team)
		foreign := w.employee(t, e2ePrefix+" Fremd "+strings.ToLower(rand.Text()[:8]))
		lead := storyLoginAs(t, w.office, "teamlead", own, "")

		ids := candidateIDs(w.candidates(t, lead, id, "1", "10:00"))

		if len(ids) != 2 || !contains(ids, own) || !contains(ids, colleague) {
			t.Fatalf("suggestions %v, want only the team's %s and %s", ids, own, colleague)
		}
		w.planDemand(t, lead, id, w.careSeriesBody(foreign, "10:00", 1)).expectStatus(t, http.StatusForbidden)
		wantCoverage(t, openEntry(t, w.office, w.demandWeek(), id), 0, 2, 0, 180.0)
		w.planDemand(t, lead, id, w.careSeriesBody(colleague, "10:00", 1)).expectStatus(t, http.StatusCreated)
	})
}
