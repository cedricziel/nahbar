//go:build e2e

package e2etest

import (
	"net/http"
	"testing"
	"time"
)

// The journey of the deploy milestone of the change planungsrhythmus-bedarf:
// Matthias records demands with patterns, the open demand converts them to
// visits per week, Nicole plans them into series with the wish days preselected
// and the demand is covered. It carries no "Story:" tag: the scenarios are
// tagged on the finer tests of internal/api.
func TestJourneyPlanungsrhythmusBedarf(t *testing.T) {
	w := newPlanWorld(t)
	office := w.office
	employeeID := w.employee(t, "E2E Team")
	week := time.Date(2027, 1, 4, 0, 0, 0, 0, time.Local)

	// client creates an active E2E client with the care demand.
	client := func(t *testing.T, careDemand map[string]any) string {
		t.Helper()
		fields := newStoryClient()
		fields["status"] = "active"
		fields["careDemand"] = careDemand
		return createStoryClient(t, office, fields)["id"].(string)
	}
	// plan posts Nicole's choice and ends the new series with the test.
	plan := func(t *testing.T, clientID string, choice map[string]any) []any {
		t.Helper()
		choice["employeeId"], choice["serviceTypeId"], choice["validFrom"] = employeeID, w.serviceID, day(week)
		items := office.must(t, http.StatusCreated, "POST", careSeriesPath(clientID), choice).object(t)["items"].([]any)
		for _, item := range items {
			id := item.(map[string]any)["id"].(string)
			t.Cleanup(func() { office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+id, nil) })
		}
		return items
	}

	journey := t
	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !journey.Run(name, run) {
			journey.FailNow()
		}
	}

	step("Wunschtage sind vorausgewählt", func(t *testing.T) {
		meier := client(t, map[string]any{"visits": 2, "intervalWeeks": 1, "weekdays": []int{1, 4}, "minutes": 90})
		entry := openEntry(t, office, week, meier)
		wantCoverage(t, entry, 0.0, 2.0, 0.0, 180.0)
		if days, _ := entry["weekdays"].([]any); len(days) != 2 || days[0] != 1.0 || days[1] != 4.0 {
			t.Fatalf("wish days of the open demand = %v, want Mo and Do", entry["weekdays"])
		}
		if n := len(office.must(t, http.StatusOK, "GET", "/api/v1/assignments?clientId="+meier, nil).items(t)); n != 0 {
			t.Fatalf("series before the confirmation = %d, want none", n)
		}
		plan(t, meier, map[string]any{"weekdays": []int{1, 4}, "startTime": "10:00"})
		if entry := openEntry(t, office, week, meier); entry != nil {
			t.Fatalf("client is still on the open demand: %v", entry)
		}
	})

	step("Täglichen Bedarf einplanen", func(t *testing.T) {
		werner := client(t, map[string]any{"pattern": "daily", "dailyKind": "workdays", "skipHolidays": true, "minutes": 30})
		wantCoverage(t, openEntry(t, office, week, werner), 0.0, 5.0, 0.0, 150.0)

		items := plan(t, werner, map[string]any{"startTime": "08:00"})
		if len(items) != 1 {
			t.Fatalf("series planned = %d, want exactly one", len(items))
		}
		s := items[0].(map[string]any)
		if s["pattern"] != "daily" || s["dailyKind"] != "workdays" || s["skipHolidays"] != true || s["startTime"] != "08:00" || s["endTime"] != "08:30" {
			t.Fatalf("series = %v, want „jeden Werktag, nicht an Feiertagen“ 08:00–08:30", s)
		}
		if entry := openEntry(t, office, week, werner); entry != nil {
			t.Fatalf("client is still on the open demand: %v", entry)
		}
	})

	step("Jeden dritten Tag, monatlich und nach Bedarf", func(t *testing.T) {
		meier := client(t, map[string]any{"pattern": "daily", "dailyKind": "every_n", "intervalDays": 3, "minutes": 60})
		becker := client(t, map[string]any{"pattern": "monthly", "monthOrdinal": 1, "weekday": 1, "minutes": 120})
		hans := client(t, map[string]any{"pattern": "on_demand", "minutes": 60})
		wantCoverage(t, openEntry(t, office, week, meier), 0.0, 2.33, 0.0, 140.0)
		wantCoverage(t, openEntry(t, office, week, becker), 0.0, 0.23, 0.0, 27.69)
		if entry := openEntry(t, office, week, hans); entry != nil {
			t.Fatalf("client with a demand on demand is on the open demand: %v", entry)
		}
	})
}
