//go:build e2e

package e2etest

import (
	"fmt"
	"math"
	"net/http"
	"testing"
	"time"
)

// The journey of the deploy milestone of the change tagespruefung-zeitstrahl
// (task 1.2), walked through the public API: Petra starts her work day,
// checks in and out twice and ends the day; Nicole opens the day review and
// finds the plan, the actual times, the kilometres driven to each visit and
// Petra's work day, as the timeline and its table of "Petras Tag" need them.
// It carries no "Story:" tag: the scenarios are tagged on the finer tests.
func TestJourneyTagespruefungZeitstrahl(t *testing.T) {
	w := newWorkWorld(t)
	w.f.plan(t, 9, 11)
	w.f.publish(t)

	t.Run("Petra arbeitet ihren Tag", func(t *testing.T) {
		w.visit(t, 9, w.at(9, 5), w.at(10, 10))
		krause := w.f.visits[11]
		if got := feldSend(t, w.petra, krause, "checkin", "", feldBody(w.at(11, 0), w.desk)); got.status != http.StatusOK {
			t.Fatalf("check-in at 11: status %d: %s", got.status, got.body)
		}
		out := feldBody(w.at(12, 45), w.desk)
		out["deviationComment"] = e2ePrefix + " Herr Krause brauchte mehr Zeit"
		if got := feldSend(t, w.petra, krause, "checkout", "", out); got.status != http.StatusOK {
			t.Fatalf("check-out at 11: status %d: %s", got.status, got.body)
		}
		w.closedDay(t, w.at(8, 40), w.at(13, 30))
	})

	// tripKm is the distance of all trips Petra recorded; each leads to one of her visits.
	tripKm := func(t *testing.T) (all float64) {
		t.Helper()
		path := fmt.Sprintf("/api/v1/trips?employeeId=%s&month=%s", w.f.employeeID, w.f.day.Format("2006-01"))
		for _, trip := range w.f.office.must(t, http.StatusOK, "GET", path, nil).items(t) {
			all += trip["distanceKm"].(float64)
		}
		return all
	}

	t.Run("Nicole sieht Plan, Ist, Kilometer und Arbeitstag", func(t *testing.T) {
		out := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/visit-review?date="+day(w.f.day), nil).object(t)
		kms := 0.0

		for _, c := range []struct {
			hour             int
			start, end       time.Time
			actualIn, actual time.Time
		}{
			{9, w.at(9, 0), w.at(10, 0), w.at(9, 5), w.at(10, 10)},
			{11, w.at(11, 0), w.at(12, 0), w.at(11, 0), w.at(12, 45)},
		} {
			v := w.f.visits[c.hour]
			var item map[string]any
			for _, raw := range out["items"].([]any) {
				if raw.(map[string]any)["id"] == v.id {
					item = raw.(map[string]any)
				}
			}
			if item == nil {
				t.Fatalf("the day review lacks the visit at %d", c.hour)
			}
			if item["employeeId"] != w.f.employeeID || !parseTime(t, item["plannedStart"]).Equal(c.start) ||
				!parseTime(t, item["plannedEnd"]).Equal(c.end) || !parseTime(t, item["actualStart"]).Equal(c.actualIn) ||
				!parseTime(t, item["actualEnd"]).Equal(c.actual) {
				t.Fatalf("visit at %d = %v, want Petra, plan %s–%s, actual %s–%s", c.hour, item,
					c.start.Format("15:04"), c.end.Format("15:04"), c.actualIn.Format("15:04"), c.actual.Format("15:04"))
			}
			km, ok := item["km"].(float64)
			if !ok || km <= 0 {
				t.Fatalf("km of the visit at %d = %v, want the trips that lead to it", c.hour, item["km"])
			}
			kms += km
		}
		if all := tripKm(t); math.Abs(kms-all) > 0.05 {
			t.Fatalf("km of the visits = %.1f, want the %.1f of all Petra's trips", kms, all)
		}

		// The shared E2E team holds the work days of earlier runs too.
		var mine []map[string]any
		for _, raw := range out["workDays"].([]any) {
			if d := raw.(map[string]any); d["employeeId"] == w.f.employeeID {
				mine = append(mine, d)
			}
		}
		if len(mine) != 1 || !parseTime(t, mine[0]["startedAt"]).Equal(w.at(8, 40)) || !parseTime(t, mine[0]["endedAt"]).Equal(w.at(13, 30)) {
			t.Fatalf("Petra's work days = %v, want one from 08:40 to 13:30", mine)
		}
	})
}
