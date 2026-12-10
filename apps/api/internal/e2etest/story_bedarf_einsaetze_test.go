//go:build e2e

package e2etest

import (
	"maps"
	"net/http"
	"testing"
	"time"
)

// firstCareSlotID is the id of the first slot ("Einsatz 1") of a client's care demand.
func firstCareSlotID(t *testing.T, s *session, clientID string) string {
	t.Helper()
	slots := careSlotsOf(t, s, clientID)
	if len(slots) == 0 {
		t.Fatalf("client %s has no care demand slot", clientID)
	}
	return slots[0]["id"].(string)
}

// careSlotsOf lists the slots ("Einsätze") of a client's care demand as the client page gets them.
func careSlotsOf(t *testing.T, s *session, clientID string) []map[string]any {
	t.Helper()
	var slots []map[string]any
	raw, _ := s.must(t, http.StatusOK, "GET", "/api/v1/clients/"+clientID, nil).object(t)["careSlots"].([]any)
	for _, slot := range raw {
		slots = append(slots, slot.(map[string]any))
	}
	return slots
}

func wantStatus(t *testing.T, res response, want int) {
	t.Helper()
	if res.status != want {
		t.Fatalf("status %d, want %d: %s", res.status, want, res.body)
	}
}

func slotsPath(clientID string) string { return careDemandPath(clientID) + "/slots" }

// dailySlot is a slot that asks for a visit every day; timeFrom alone is a start time,
// with timeTo a window. extra overrides or adds fields.
func dailySlot(label string, minutes int, timeFrom, timeTo string, extra ...map[string]any) map[string]any {
	body := map[string]any{"label": label, "pattern": "daily", "dailyKind": "every_n", "intervalDays": 1, "minutes": minutes}
	if timeFrom != "" {
		body["timeFrom"] = timeFrom
	}
	if timeTo != "" {
		body["timeTo"] = timeTo
	}
	for _, more := range extra {
		maps.Copy(body, more)
	}
	return body
}

// addSlot creates the slot and returns it as stored.
func addSlot(t *testing.T, s *session, clientID string, body map[string]any) map[string]any {
	t.Helper()
	return s.must(t, http.StatusCreated, "POST", slotsPath(clientID), body).object(t)
}

// slotClient creates an active E2E client that has no care demand yet.
func (w *planWorld) slotClient(t *testing.T) string {
	t.Helper()
	return w.client(t)["id"].(string)
}

// wernerMueller is the client of the stories with "morgens" (daily from 08:00, 45
// minutes) and "abends" (daily 17:30-19:00, 30 minutes); it returns the client and
// the two slots.
func (w *planWorld) wernerMueller(t *testing.T, morningCarer string) (string, map[string]any, map[string]any) {
	t.Helper()
	id := w.slotClient(t)
	extra := map[string]any{}
	if morningCarer != "" {
		extra["employeeId"] = morningCarer
	}
	morning := addSlot(t, w.office, id, dailySlot("morgens", 45, "08:00", "", extra))
	evening := addSlot(t, w.office, id, dailySlot("abends", 30, "17:30", "19:00"))
	return id, morning, evening
}

// dailySeriesBody is a series that runs every day of the demand week (or all
// weeks when forever) with the given start and end.
func (w *planWorld) dailySeriesBody(clientID, employeeID, start, end string, extra ...map[string]any) map[string]any {
	body := w.seriesBody(seriesSpec{clientID: clientID, employeeID: employeeID, weekday: 1, start: start, end: end,
		validTo: day(w.demandWeek().AddDate(0, 0, 6))})
	body["pattern"], body["dailyKind"], body["intervalDays"] = "daily", "every_n", 1
	for _, more := range extra {
		maps.Copy(body, more)
	}
	return body
}

// dailySeries creates the daily series and removes it when the test finishes.
func (w *planWorld) dailySeries(t *testing.T, clientID, employeeID, start, end string, extra ...map[string]any) map[string]any {
	t.Helper()
	res := w.office.must(t, http.StatusCreated, "POST", "/api/v1/assignments", w.dailySeriesBody(clientID, employeeID, start, end, extra...))
	series := res.object(t)
	w.removeSeriesLater(t, clientID, series["id"].(string))
	return series
}

// openSlot is the open demand entry of the slot, or nil when the slot is covered.
func openSlot(t *testing.T, who *session, week time.Time, clientID, label string) map[string]any {
	t.Helper()
	for _, item := range openDemand(t, who, week) {
		if item["clientId"] == clientID && item["slotLabel"] == label {
			return item
		}
	}
	return nil
}

// Scenarios of openspec/changes/bedarf-einsaetze: a care demand of up to four
// slots ("Einsatz 1–4"), coverage per slot and planning from a slot. "Bedarf
// nach der Umstellung" is the migration test of apps/api/internal/db, "Nach
// Stammkraft filtern und exportieren" the widget test of the open demand table.
func TestStoriesBedarfEinsaetze(t *testing.T) {
	// Story: betreuungsbedarf: Morgens und abends erfassen
	t.Run("Morgens und abends erfassen", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.slotClient(t)
		petra := w.employee(t, "E2E Team")
		me := w.office.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)

		morning := addSlot(t, w.office, id, dailySlot("morgens", 45, "08:00", "", map[string]any{"employeeId": petra}))
		evening := addSlot(t, w.office, id, dailySlot("abends", 30, "17:30", "19:00"))

		slots := careSlotsOf(t, w.office, id)
		if len(slots) != 2 || slots[0]["id"] != morning["id"] || slots[1]["id"] != evening["id"] {
			t.Fatalf("slots %v, want morgens and abends in this order", slots)
		}
		first, second := slots[0], slots[1]
		if first["position"] != 1.0 || first["label"] != "morgens" || first["timeFrom"] != "08:00" || first["timeTo"] != nil ||
			first["minutes"] != 45.0 || first["pattern"] != "daily" || first["employeeId"] != petra || first["employeeName"] == nil {
			t.Fatalf("first slot = %v, want Einsatz 1 morgens, daily from 08:00, 45 minutes, Petra", first)
		}
		if second["position"] != 2.0 || second["label"] != "abends" || second["timeFrom"] != "17:30" || second["timeTo"] != "19:00" ||
			second["minutes"] != 30.0 || second["employeeId"] != nil {
			t.Fatalf("second slot = %v, want Einsatz 2 abends, daily 17:30-19:00, 30 minutes, no regular carer", second)
		}
		for _, slot := range slots {
			newest, _ := historyOf(t, w.office, "client_care_slot", slot["id"].(string))
			if newest[0]["actorUserId"] != me["id"] {
				t.Fatalf("history of %v = %v, want the editor in it", slot["label"], newest[0])
			}
		}
	})

	// Story: betreuungsbedarf: Höchstens vier Einsätze
	t.Run("Höchstens vier Einsätze", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.slotClient(t)
		for _, label := range []string{"früh", "mittags", "nachmittags", "abends"} {
			addSlot(t, w.office, id, dailySlot(label, 30, "", ""))
		}

		res := w.office.send(t, "POST", slotsPath(id), dailySlot("nachts", 30, "", ""), nil)

		wantRefused(t, res, "careSlot.limit")
		if got := res.object(t)["messages"].(map[string]any)["careSlot.limit"]; got != "Ein Kunde hat höchstens vier Einsätze" {
			t.Fatalf("message = %q, want the limit of four", got)
		}
		if slots := careSlotsOf(t, w.office, id); len(slots) != 4 {
			t.Fatalf("slots %v, want the four to be kept", slots)
		}
	})

	// Story: betreuungsbedarf: Unzulässige Zeit, Bezeichnung oder Stammkraft
	t.Run("Unzulässige Zeit, Bezeichnung oder Stammkraft", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.slotClient(t)
		kathrin := w.employee(t, "E2E Team")
		w.office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+id, map[string]any{"excludedEmployeeIds": []string{kathrin}})
		addSlot(t, w.office, id, dailySlot("morgens", 45, "08:00", ""))

		for name, c := range map[string]struct {
			body          map[string]any
			field, reason string
		}{
			"window ends before it starts": {dailySlot("abends", 30, "19:00", "17:30"), "careSlot.time", "Das Zeitfenster muss vor seinem Ende beginnen"},
			"label of another slot":        {dailySlot("Morgens", 30, "", ""), "careSlot.label", "Diese Bezeichnung gibt es bei diesem Kunden schon"},
			"excluded regular carer":       {dailySlot("abends", 30, "", "", map[string]any{"employeeId": kathrin}), "careSlot.employeeId", "Diese Betreuungskraft kann nicht Stammkraft sein"},
		} {
			res := w.office.send(t, "POST", slotsPath(id), c.body, nil)
			wantRefused(t, res, c.field)
			if got := res.object(t)["messages"].(map[string]any)[c.field]; got != c.reason {
				t.Errorf("%s: message = %q, want %q", name, got, c.reason)
			}
		}
		if slots := careSlotsOf(t, w.office, id); len(slots) != 1 || slots[0]["label"] != "morgens" {
			t.Fatalf("slots %v, want only morgens", slots)
		}
	})

	// Story: betreuungsbedarf: Einsatz entfernen
	t.Run("Einsatz entfernen", func(t *testing.T) {
		w := newPlanWorld(t)
		petra := w.employee(t, "E2E Team")
		id, _, evening := w.wernerMueller(t, "")
		series := w.dailySeries(t, id, petra, "18:00", "18:30", map[string]any{"careSlotId": evening["id"]})

		w.office.must(t, http.StatusNoContent, "DELETE", slotsPath(id)+"/"+evening["id"].(string), nil)

		if slots := careSlotsOf(t, w.office, id); len(slots) != 1 || slots[0]["label"] != "morgens" {
			t.Fatalf("slots %v, want only morgens", slots)
		}
		kept := w.office.must(t, http.StatusOK, "GET", "/api/v1/assignments?clientId="+id, nil).items(t)
		if len(kept) != 1 || kept[0]["id"] != series["id"] || kept[0]["active"] != true || kept[0]["careSlotId"] != nil {
			t.Fatalf("series %v, want the one series still running and without a slot", kept)
		}
		newest, _ := historyOf(t, w.office, "client_care_slot", evening["id"].(string))
		if newest[0]["op"] != "delete" {
			t.Fatalf("history of abends = %v, want the removal in it", newest[0])
		}
	})

	// Story: betreuungsbedarf: Doppelbesetzung je Einsatz
	t.Run("Doppelbesetzung je Einsatz", func(t *testing.T) {
		w := newPlanWorld(t)
		petra, claudia := w.employee(t, "E2E Team"), w.employee(t, "E2E Team")
		id := w.slotClient(t)
		addSlot(t, w.office, id, dailySlot("morgens", 45, "08:00", "", map[string]any{"staff": 2}))
		addSlot(t, w.office, id, dailySlot("abends", 30, "17:30", "19:00"))
		w.dailySeries(t, id, petra, "08:00", "08:45")
		w.dailySeries(t, id, claudia, "18:00", "18:30")

		slots := careSlotsOf(t, w.office, id)
		if slots[0]["staff"] != 2.0 || slots[1]["staff"] != 1.0 {
			t.Fatalf("slots %v, want 2 Kräfte only on morgens", slots)
		}
		entry := openSlot(t, w.office, w.demandWeek(), id, "morgens")
		wantCoverage(t, entry, 0, 7, 0, 315.0)
		if entry["staff"] != 2.0 {
			t.Fatalf("entry %v, want two carers needed", entry)
		}
		if evening := openSlot(t, w.office, w.demandWeek(), id, "abends"); evening != nil {
			t.Fatalf("abends is covered by the evening series, but is open: %v", evening)
		}
	})

	// Story: betreuungsbedarf: Petra ändert keine Einsätze
	t.Run("Petra ändert keine Einsätze", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.slotClient(t)
		morning := addSlot(t, w.office, id, dailySlot("morgens", 45, "08:00", ""))

		wantStatus(t, w.petra.send(t, "POST", slotsPath(id), dailySlot("abends", 30, "", ""), nil), http.StatusForbidden)
		wantStatus(t, w.petra.send(t, "PUT", slotsPath(id)+"/"+morning["id"].(string), map[string]any{"employeeId": w.employee(t, "E2E Team")}, nil), http.StatusForbidden)
		wantStatus(t, w.petra.send(t, "DELETE", slotsPath(id)+"/"+morning["id"].(string), nil, nil), http.StatusForbidden)

		slots := careSlotsOf(t, w.office, id)
		if len(slots) != 1 || slots[0]["employeeId"] != nil {
			t.Fatalf("slots %v, want morgens unchanged", slots)
		}
	})

	// Story: betreuungsbedarf: Import legt Einsatz 1 an
	t.Run("Import legt Einsatz 1 an", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		list := newCareImport()
		name := list.add("zweimal wöchentlich", "90")

		wantStatus(t, list.run(t, office), http.StatusOK)

		found := clientsNamed(t, office, name)
		if len(found) != 1 {
			t.Fatalf("clients named %q: %v, want the one imported", name, found)
		}
		slots := careSlotsOf(t, office, found[0]["id"].(string))
		if len(slots) != 1 || slots[0]["label"] != "Einsatz 1" || slots[0]["position"] != 1.0 ||
			slots[0]["visits"] != 2.0 || slots[0]["intervalWeeks"] != 1.0 || slots[0]["minutes"] != 90.0 {
			t.Fatalf("slots %v, want Einsatz 1 with wöchentlich 2x, je 90 Minuten", slots)
		}
	})

	// Story: betreuungsbedarf: Abends fehlt
	t.Run("Abends fehlt", func(t *testing.T) {
		w := newPlanWorld(t)
		petra := w.employee(t, "E2E Team")
		id, _, _ := w.wernerMueller(t, "")
		w.dailySeries(t, id, petra, "08:00", "08:45")

		if morning := openSlot(t, w.office, w.demandWeek(), id, "morgens"); morning != nil {
			t.Fatalf("morgens is covered, but open: %v", morning)
		}
		wantCoverage(t, openSlot(t, w.office, w.demandWeek(), id, "abends"), 0, 7, 0, 210.0)
	})

	// Story: betreuungsbedarf: Serie ohne Zuordnung im Zeitfenster
	t.Run("Serie ohne Zuordnung im Zeitfenster", func(t *testing.T) {
		w := newPlanWorld(t)
		petra, claudia := w.employee(t, "E2E Team"), w.employee(t, "E2E Team")
		id, _, _ := w.wernerMueller(t, "")
		w.dailySeries(t, id, petra, "08:00", "08:45")

		w.dailySeries(t, id, claudia, "18:00", "18:30")

		for _, item := range openDemand(t, w.office, w.demandWeek()) {
			if item["clientId"] == id {
				t.Fatalf("the client is open: %v, want both slots covered", item)
			}
		}
	})

	// Story: betreuungsbedarf: Serie passt zu keinem Einsatz
	t.Run("Serie passt zu keinem Einsatz", func(t *testing.T) {
		w := newPlanWorld(t)
		petra, claudia := w.employee(t, "E2E Team"), w.employee(t, "E2E Team")
		id, _, _ := w.wernerMueller(t, "")
		w.dailySeries(t, id, petra, "08:00", "08:45")
		w.dailySeries(t, id, claudia, "13:00", "13:30")

		entry := openSlot(t, w.office, w.demandWeek(), id, "abends")

		wantCoverage(t, entry, 0, 7, 0, 210.0)
		if entry["unassignedSeries"] != 1.0 {
			t.Fatalf("entry %v, want 1 Serie ohne Einsatz", entry)
		}
	})

	// Story: betreuungsbedarf: Zuordnung schlägt die Uhrzeit
	t.Run("Zuordnung schlägt die Uhrzeit", func(t *testing.T) {
		w := newPlanWorld(t)
		petra, claudia := w.employee(t, "E2E Team"), w.employee(t, "E2E Team")
		id, _, evening := w.wernerMueller(t, "")
		w.dailySeries(t, id, petra, "08:00", "08:45")
		noon := w.dailySeries(t, id, claudia, "13:00", "13:30")

		body := w.dailySeriesBody(id, claudia, "13:00", "13:30", map[string]any{"careSlotId": evening["id"]})
		w.office.must(t, http.StatusOK, "PUT", "/api/v1/assignments/"+noon["id"].(string), body)

		for _, item := range openDemand(t, w.office, w.demandWeek()) {
			if item["clientId"] == id {
				t.Fatalf("the client is open: %v, want abends covered by the assigned series", item)
			}
		}
	})

	// Story: betreuungsbedarf: Werktagsserie für einen täglichen Einsatz
	t.Run("Werktagsserie für einen täglichen Einsatz", func(t *testing.T) {
		w := newPlanWorld(t)
		petra := w.employee(t, "E2E Team")
		id := w.slotClient(t)
		addSlot(t, w.office, id, dailySlot("morgens", 45, "08:00", ""))
		w.dailySeries(t, id, petra, "08:00", "08:45", map[string]any{"dailyKind": "workdays", "intervalDays": 0})

		wantCoverage(t, openSlot(t, w.office, w.demandWeek(), id, "morgens"), 5, 7, 225, 315.0)
	})

	// Story: betreuungsbedarf: Einsatz eines anderen Kunden
	t.Run("Einsatz eines anderen Kunden", func(t *testing.T) {
		w := newPlanWorld(t)
		petra := w.employee(t, "E2E Team")
		_, _, evening := w.wernerMueller(t, "")
		renate := w.slotClient(t)

		res := w.office.send(t, "POST", "/api/v1/assignments",
			w.dailySeriesBody(renate, petra, "18:00", "18:30", map[string]any{"careSlotId": evening["id"]}), nil)

		wantStatus(t, res, http.StatusUnprocessableEntity)
		if got := res.object(t)["error"]; got != "Dieser Einsatz gehört zu einem anderen Kunden" {
			t.Fatalf("answer %s, want the refusal of a slot of another client", res.body)
		}
		if series := w.office.must(t, http.StatusOK, "GET", "/api/v1/assignments?clientId="+renate, nil).items(t); len(series) != 0 {
			t.Fatalf("series %v, want none created", series)
		}
	})

	// Story: betreuungsbedarf: Einsatz mit Stammkraft einplanen
	t.Run("Einsatz mit Stammkraft einplanen", func(t *testing.T) {
		w := newPlanWorld(t)
		petra := w.employee(t, "E2E Team")
		id := w.slotClient(t)
		care := storyServiceType(t, w.office, "Alltagsbegleitung")
		morning := addSlot(t, w.office, id, dailySlot("morgens", 45, "08:00", "", map[string]any{"employeeId": petra, "serviceTypeId": care}))
		path := careDemandPath(id) + "/candidates?slotId=" + morning["id"].(string) + "&start=08:00&validFrom=" + day(w.demandWeek())

		suggestions := w.office.must(t, http.StatusOK, "GET", path, nil).object(t)

		items := suggestions["items"].([]any)
		if suggestions["preselectedEmployeeId"] != petra || items[0].(map[string]any)["employeeId"] != petra ||
			!contains(stringsOf(items[0].(map[string]any)["reasons"]), "Stammkraft") {
			t.Fatalf("suggestions %v, want Petra on top, preselected and named Stammkraft", suggestions)
		}
		res := w.planDemand(t, w.office, id, map[string]any{
			"slotId": morning["id"], "employeeId": petra, "serviceTypeId": care, "startTime": "08:00", "validFrom": day(w.demandWeek()),
		})

		wantStatus(t, res, http.StatusCreated)
		series := res.items(t)
		if len(series) != 1 {
			t.Fatalf("answer %s, want one series", res.body)
		}
		s := series[0]
		if s["pattern"] != "daily" || s["startTime"] != "08:00" || s["endTime"] != "08:45" || s["employeeId"] != petra ||
			s["serviceTypeId"] != care || s["careSlotId"] != morning["id"] {
			t.Fatalf("series = %v, want daily 08:00-08:45 with Petra, the service of the slot, assigned to morgens", s)
		}
		if entry := openSlot(t, w.office, w.demandWeek(), id, "morgens"); entry != nil {
			t.Fatalf("morgens is planned, but still open: %v", entry)
		}
	})

	// Story: betreuungsbedarf: Stammkraft mit Konflikt
	t.Run("Stammkraft mit Konflikt", func(t *testing.T) {
		w := newPlanWorld(t)
		petra, claudia := w.employee(t, "E2E Team"), w.employee(t, "E2E Team")
		other := w.slotClient(t)
		w.dailySeries(t, other, petra, "08:00", "09:00")
		id := w.slotClient(t)
		morning := addSlot(t, w.office, id, dailySlot("morgens", 45, "08:00", "", map[string]any{"employeeId": petra}))
		path := careDemandPath(id) + "/candidates?slotId=" + morning["id"].(string) + "&start=08:00&validFrom=" + day(w.demandWeek())

		suggestions := w.office.must(t, http.StatusOK, "GET", path, nil).object(t)

		if suggestions["preselectedEmployeeId"] != nil || suggestions["preselectHint"] != e2ePrefix+" ist um 08:00 schon eingeplant" {
			t.Fatalf("suggestions %v, want nobody preselected and the reason for Petra", suggestions)
		}
		listed := map[string]bool{}
		for _, item := range suggestions["items"].([]any) {
			listed[item.(map[string]any)["employeeId"].(string)] = true
		}
		if listed[petra] || !listed[claudia] {
			t.Fatalf("suggestions %v, want Claudia but not the busy Petra", suggestions["items"])
		}
	})

	// Story: betreuungsbedarf: Beginn außerhalb des Zeitfensters
	t.Run("Beginn außerhalb des Zeitfensters", func(t *testing.T) {
		w := newPlanWorld(t)
		petra := w.employee(t, "E2E Team")
		id := w.slotClient(t)
		evening := addSlot(t, w.office, id, dailySlot("abends", 30, "17:30", "19:00"))

		res := w.planDemand(t, w.office, id, map[string]any{
			"slotId": evening["id"], "employeeId": petra, "serviceTypeId": w.serviceID, "startTime": "20:00", "validFrom": day(w.demandWeek()),
		})

		wantStatus(t, res, http.StatusCreated)
		warnings := stringsOf(res.object(t)["warnings"])
		if !contains(warnings, "Beginn liegt außerhalb des Zeitfensters 17:30–19:00") {
			t.Fatalf("warnings %v, want the one about the time window", warnings)
		}
		if series := res.items(t); len(series) != 1 || series[0]["careSlotId"] != evening["id"] || series[0]["startTime"] != "20:00" {
			t.Fatalf("series %v, want one at 20:00 assigned to abends", series)
		}
	})
}
