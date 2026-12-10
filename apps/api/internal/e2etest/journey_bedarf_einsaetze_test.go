//go:build e2e

package e2etest

import (
	"net/http"
	"testing"
)

// The journey of the deploy milestone of the change bedarf-einsaetze, walked as
// one story through the public API: Matthias gives a client a morning and an
// evening Einsatz, Nicole sees both open, plans the morning one with the
// regular carer preselected and an 18:00 series of the evening one by hand;
// then the client is covered, and Petra cannot touch the Einsätze. It carries no
// "Story:" tag: every scenario it touches is tagged on the finer tests of
// story_bedarf_einsaetze_test.go.
func TestJourneyBedarfEinsaetze(t *testing.T) {
	w := newPlanWorld(t)
	office, nicole, petra := w.office, w.nicole, w.petra
	week := w.demandWeek()
	carer := w.employee(t, "Team A")
	other := w.employee(t, "Team A")
	clientID := w.slotClient(t)
	journey := t
	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !t.Run(name, run) {
			t.FailNow()
		}
	}
	var morning, evening map[string]any

	step("Matthias erfasst morgens und abends", func(t *testing.T) {
		morning = addSlot(t, office, clientID, dailySlot("morgens", 45, "08:00", "", map[string]any{"employeeId": carer}))
		evening = addSlot(t, office, clientID, dailySlot("abends", 30, "17:30", "19:00"))
		if slots := careSlotsOf(t, office, clientID); len(slots) != 2 {
			t.Fatalf("client page shows %v, want two Einsätze", slots)
		}
	})

	step("Nicole sieht beide Einsätze offen", func(t *testing.T) {
		for _, who := range []*session{nicole, office} {
			m, a := openSlot(t, who, week, clientID, "morgens"), openSlot(t, who, week, clientID, "abends")
			wantCoverage(t, m, 0, 7, 0, 315.0)
			wantCoverage(t, a, 0, 7, 0, 210.0)
			if m["timeFrom"] != "08:00" || m["employeeId"] != carer || m["slotId"] != morning["id"] ||
				a["timeFrom"] != "17:30" || a["timeTo"] != "19:00" || a["employeeId"] != nil || a["slotId"] != evening["id"] {
				t.Fatalf("%s sees %v and %v, want time, window and regular carer of each Einsatz", who.email, m, a)
			}
			if m["lat"] == nil || m["lng"] == nil {
				t.Fatalf("%s sees %v, want the coordinates of the client on it", who.email, m)
			}
		}
	})

	step("Nicole plant den Morgen mit der vorbelegten Stammkraft", func(t *testing.T) {
		path := careDemandPath(clientID) + "/candidates?slotId=" + morning["id"].(string) + "&start=08:00&validFrom=" + day(week)
		suggestions := nicole.must(t, http.StatusOK, "GET", path, nil).object(t)
		if suggestions["preselectedEmployeeId"] != carer {
			t.Fatalf("suggestions %v, want the regular carer preselected", suggestions)
		}
		res := planUntilTheEnd(t, w, journey, nicole, clientID, map[string]any{
			"slotId": morning["id"], "employeeId": carer, "serviceTypeId": w.serviceID, "startTime": "08:00", "validFrom": day(week),
		})
		wantStatus(t, res, http.StatusCreated)
		if series := res.items(t); len(series) != 1 || series[0]["careSlotId"] != morning["id"] || series[0]["endTime"] != "08:45" {
			t.Fatalf("answer %s, want one series 08:00-08:45 of morgens", res.body)
		}
		if entry := openSlot(t, nicole, week, clientID, "morgens"); entry != nil {
			t.Fatalf("morgens is still open: %v", entry)
		}
		wantCoverage(t, openSlot(t, nicole, week, clientID, "abends"), 0, 7, 0, 210.0)
	})

	step("Nicole legt eine 18-Uhr-Serie ohne Zuordnung an", func(t *testing.T) {
		body := w.dailySeriesBody(clientID, other, "18:00", "18:30")
		delete(body, "validTo")
		res := nicole.must(t, http.StatusCreated, "POST", "/api/v1/assignments", body)
		w.removeSeriesLater(journey, clientID, res.object(t)["id"].(string))
		if res.object(t)["careSlotId"] != nil {
			t.Fatalf("series %v, want it without an Einsatz", res.object(t))
		}
	})

	step("Der Kunde ist nicht mehr offen", func(t *testing.T) {
		for _, who := range []*session{nicole, office} {
			if entry := openEntry(t, who, week, clientID); entry != nil {
				t.Fatalf("%s still sees the client as open: %v", who.email, entry)
			}
		}
	})

	step("Petra ändert keine Einsätze", func(t *testing.T) {
		wantStatus(t, petra.send(t, "POST", slotsPath(clientID), dailySlot("nachts", 30, "", ""), nil), http.StatusForbidden)
		wantStatus(t, petra.send(t, "DELETE", slotsPath(clientID)+"/"+evening["id"].(string), nil, nil), http.StatusForbidden)
		if slots := careSlotsOf(t, office, clientID); len(slots) != 2 {
			t.Fatalf("client page shows %v, want both Einsätze kept", slots)
		}
	})
}
