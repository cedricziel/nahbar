//go:build e2e

package e2etest

import (
	"net/http"
	"testing"
	"time"
)

// The journey of the deploy milestone of the change feiertag-ungeplanter-einsatz:
// Nicole plans a Monday series "Nicht an Feiertagen" at Frau Meier for Petra;
// the week with Ostermontag shows the visit as unplanned and Petra does not
// get it; Nicole moves it to Tuesday and Petra finds it there on 30 March.
func TestJourneyFeiertagUngeplant(t *testing.T) {
	w := newFeiertagWorld(t, 6)
	journey := t
	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !journey.Run(name, run) {
			journey.FailNow()
		}
	}

	var visitID string
	step("Die Woche mit Ostermontag zeigt den ungeplanten Einsatz", func(t *testing.T) {
		out := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/schedule?weekStart="+ostermontag, nil).object(t)
		var slot map[string]any
		for _, a := range out["assignments"].([]any) {
			if s := a.(map[string]any); s["id"] == w.seriesID {
				slot = s
			}
		}
		if slot == nil || slot["replanReason"] != "holiday" || slot["weekday"] != float64(1) || out["unplannedCount"] != float64(1) {
			t.Fatalf("week of Ostermontag: %v, unplannedCount %v, want the Monday visit marked holiday and one unplanned visit", slot, out["unplannedCount"])
		}
		visitID = w.unplanned(t)["id"].(string)
		for _, day := range []string{"2027-03-22", "2027-04-05"} {
			if v := w.visitOn(t, w.office, day); v == nil || v["replanReason"] != nil {
				t.Fatalf("visit on %s = %v, want a normal visit", day, v)
			}
		}
		if v := w.visitOn(t, w.office, "2027-03-30"); v != nil {
			t.Fatalf("a replacement visit exists on 30 March: %v", v)
		}
	})

	step("Petra bekommt den ungeplanten Einsatz nicht", func(t *testing.T) {
		w.publishWeek(t)
		if seen := w.petraSees(t, ostermontag); len(seen) != 0 {
			t.Fatalf("Petra sees %v on Ostermontag, want nothing", seen)
		}
	})

	step("Nicole verschiebt ihn auf den Dienstag", func(t *testing.T) {
		w.nicole.must(t, http.StatusOK, "PUT", "/api/v1/visits/"+visitID+"/reschedule",
			map[string]any{"date": "2027-03-30", "startTime": "14:00", "endTime": "15:00"})
		w.publishWeek(t)
	})

	step("Petra sieht ihn am 30. März", func(t *testing.T) {
		seen := planFind(w.petraSees(t, "2027-03-30"), visitID)
		if seen == nil {
			t.Fatal("Petra does not see the visit on 30 March")
		}
		if start, _ := planTimes(t, seen); start.In(time.Local).Format("15:04") != "14:00" || seen["replanReason"] != nil {
			t.Fatalf("Petra's visit = %v, want a normal visit at 14:00", seen)
		}
		if left := w.petraSees(t, ostermontag); len(left) != 0 {
			t.Fatalf("Petra still sees %v on Ostermontag", left)
		}
		if got := w.unplannedCount(t); got != 0 {
			t.Fatalf("the week head counts %v unplanned visits, want 0", got)
		}
	})
}
