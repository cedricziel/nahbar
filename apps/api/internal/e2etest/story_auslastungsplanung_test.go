//go:build e2e

package e2etest

import (
	"net/http"
	"testing"
)

// Scenarios of openspec/changes/auslastungsplanung that the public API alone
// shows; the board, the suggestions and the drops of a card have finer tests
// in apps/api/internal/api, the drag and drop one in the widget tests of the
// app.
func TestStoriesAuslastungsplanung(t *testing.T) {
	// Story: auslastungsplanung: Betreuungskraft ohne Zugriff
	t.Run("Betreuungskraft ohne Zugriff", func(t *testing.T) {
		w := newPlanWorld(t)
		clientID := w.slotClient(t)
		slot := addSlot(t, w.office, clientID, weeklySlot("vormittags", 120, "10:00", "13:00"))
		carer := w.employee(t, "Team A")
		week := w.demandWeek()

		w.petra.must(t, http.StatusForbidden, "GET", boardPath(week), nil)
		w.petra.must(t, http.StatusForbidden, "POST", suggestionsPath, map[string]any{"slotId": slot["id"], "week": day(week)})
		w.petra.must(t, http.StatusForbidden, "POST", careSeriesPath(clientID)+"?board="+day(week), map[string]any{
			"slotId": slot["id"], "employeeId": carer, "serviceTypeId": w.serviceID,
			"weekdays": []int{2}, "startTime": "10:00", "validFrom": day(week),
		})
		if series := w.office.must(t, http.StatusOK, "GET", "/api/v1/assignments?clientId="+clientID, nil).items(t); len(series) != 0 {
			t.Fatalf("series %v, want none after the refusals", series)
		}
	})
}

const suggestionsPath = "/api/v1/utilization/board/suggestions"
