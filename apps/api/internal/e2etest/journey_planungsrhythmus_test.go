//go:build e2e

package e2etest

import (
	"net/http"
	"slices"
	"testing"
	"time"
)

// The journey of the deploy milestone of the change planungsrhythmus-serien:
// Nicole plans series with the patterns of Matthias' old dialog (two weekdays,
// every third week, every third day, a Monday without holidays, the first
// Monday of the month) and the week view shows each series exactly on the days
// it runs. It carries no "Story:" tag: the scenarios are tagged on the finer
// tests of internal/api.
func TestJourneyPlanungsrhythmus(t *testing.T) {
	w := newPlanWorld(t)
	office := w.office
	client := w.client(t)
	clientID := client["id"].(string)
	employeeID := w.employee(t, "E2E Team")

	// shown lists the days of the week of monday the series appears on.
	shown := func(t *testing.T, monday, seriesID string) []string {
		t.Helper()
		start, err := time.ParseInLocation(dateLayout, monday, time.Local)
		if err != nil {
			t.Fatal(err)
		}
		out := office.must(t, http.StatusOK, "GET", "/api/v1/schedule?weekStart="+monday, nil).object(t)
		days := []string{}
		for _, a := range out["assignments"].([]any) {
			if slot := a.(map[string]any); slot["id"] == seriesID {
				days = append(days, day(start.AddDate(0, 0, int(slot["weekday"].(float64))-1)))
			}
		}
		slices.Sort(days)
		return days
	}
	// series saves a pattern series at the given hour and ends it with the test.
	series := func(t *testing.T, hour int, fields map[string]any) map[string]any {
		t.Helper()
		body := map[string]any{
			"clientId": clientID, "employeeId": employeeID, "serviceTypeId": w.serviceID,
			"startTime": time.Date(2000, 1, 1, hour, 0, 0, 0, time.UTC).Format("15:04"),
			"endTime":   time.Date(2000, 1, 1, hour, 45, 0, 0, time.UTC).Format("15:04"),
			"active":    true, "notes": e2ePrefix,
		}
		for k, v := range fields {
			body[k] = v
		}
		res := office.send(t, "POST", "/api/v1/assignments", body, nil)
		if res.status != http.StatusCreated {
			t.Fatalf("series %v: status %d: %s", fields, res.status, res.body)
		}
		out := res.object(t)
		t.Cleanup(func() { office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+out["id"].(string), nil) })
		return out
	}
	t.Cleanup(func() {
		for _, v := range office.must(t, http.StatusOK, "GET", "/api/v1/visits?clientId="+clientID, nil).items(t) {
			if v["status"] == "planned" || v["status"] == "in_progress" {
				office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+v["id"].(string)+"/cancel",
					map[string]any{"status": "missed", "reason": e2ePrefix + " cleanup"})
			}
		}
	})

	journey := t
	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !journey.Run(name, run) {
			journey.FailNow()
		}
	}

	step("Zwei Wochentage in einer Serie", func(t *testing.T) {
		id := series(t, 8, map[string]any{"pattern": "weekly", "weekdays": []int{1, 4}, "validFrom": "2027-01-04"})["id"].(string)
		if got, want := shown(t, "2027-01-04", id), []string{"2027-01-04", "2027-01-07"}; !slices.Equal(got, want) {
			t.Errorf("week of 4 January shows %v, want %v", got, want)
		}
		if got, want := shown(t, "2027-01-11", id), []string{"2027-01-11", "2027-01-14"}; !slices.Equal(got, want) {
			t.Errorf("week of 11 January shows %v, want %v", got, want)
		}
	})

	step("Jede dritte Woche", func(t *testing.T) {
		id := series(t, 9, map[string]any{"pattern": "weekly", "weekdays": []int{3}, "intervalWeeks": 3, "anchorWeek": "2027-01-04", "validFrom": "2027-01-04"})["id"].(string)
		for monday, want := range map[string][]string{
			"2027-01-04": {"2027-01-06"}, "2027-01-11": {}, "2027-01-18": {}, "2027-01-25": {"2027-01-27"}, "2027-02-15": {"2027-02-17"},
		} {
			if got := shown(t, monday, id); !slices.Equal(got, want) {
				t.Errorf("week of %s shows %v, want %v", monday, got, want)
			}
		}
	})

	step("Jeden dritten Tag", func(t *testing.T) {
		id := series(t, 10, map[string]any{"pattern": "daily", "dailyKind": "every_n", "intervalDays": 3, "validFrom": "2027-01-04"})["id"].(string)
		if got, want := shown(t, "2027-01-04", id), []string{"2027-01-04", "2027-01-07", "2027-01-10"}; !slices.Equal(got, want) {
			t.Errorf("week of 4 January shows %v, want %v, the Sunday included", got, want)
		}
		if got, want := shown(t, "2027-01-11", id), []string{"2027-01-13", "2027-01-16"}; !slices.Equal(got, want) {
			t.Errorf("week of 11 January shows %v, want %v", got, want)
		}
	})

	step("Ostermontag wird ungeplant", func(t *testing.T) {
		id := series(t, 11, map[string]any{"pattern": "weekly", "weekdays": []int{1}, "skipHolidays": true, "validFrom": "2027-03-22"})["id"].(string)
		for monday, want := range map[string][]string{"2027-03-22": {"2027-03-22"}, "2027-03-29": {"2027-03-29"}, "2027-04-05": {"2027-04-05"}} {
			if got := shown(t, monday, id); !slices.Equal(got, want) {
				t.Errorf("week of %s shows %v, want %v: Ostermontag stays, no replacement on 30 March", monday, got, want)
			}
		}
		for monday, want := range map[string]float64{"2027-03-22": 0, "2027-03-29": 1, "2027-04-05": 0} {
			out := office.must(t, http.StatusOK, "GET", "/api/v1/schedule?weekStart="+monday, nil).object(t)
			unplanned := 0.0
			for _, a := range out["assignments"].([]any) {
				if slot := a.(map[string]any); slot["id"] == id && slot["replanReason"] == "holiday" {
					unplanned++
				}
			}
			if count, _ := out["unplannedCount"].(float64); unplanned != want || count < want {
				t.Errorf("week of %s marks %v of the series unplanned (unplannedCount %v), want %v", monday, unplanned, out["unplannedCount"], want)
			}
		}
	})

	step("Jeden ersten Montag", func(t *testing.T) {
		id := series(t, 12, map[string]any{"pattern": "monthly", "weekday": 1, "monthOrdinal": 1, "validFrom": "2027-01-01"})["id"].(string)
		for monday, want := range map[string][]string{
			"2027-01-04": {"2027-01-04"}, "2027-01-11": {}, "2027-02-01": {"2027-02-01"}, "2027-03-01": {"2027-03-01"}, "2027-04-05": {"2027-04-05"},
		} {
			if got := shown(t, monday, id); !slices.Equal(got, want) {
				t.Errorf("week of %s shows %v, want %v", monday, got, want)
			}
		}
	})

	// refused saves a series that must be refused and returns the message.
	refused := func(t *testing.T, hour int, fields map[string]any) string {
		t.Helper()
		body := map[string]any{
			"clientId": clientID, "employeeId": employeeID, "serviceTypeId": w.serviceID,
			"startTime": time.Date(2000, 1, 1, hour, 0, 0, 0, time.UTC).Format("15:04"),
			"endTime":   time.Date(2000, 1, 1, hour, 45, 0, 0, time.UTC).Format("15:04"),
			"active":    true, "notes": e2ePrefix,
		}
		for k, v := range fields {
			body[k] = v
		}
		res := office.send(t, "POST", "/api/v1/assignments", body, nil)
		if res.status != http.StatusConflict {
			t.Fatalf("series %v: status %d, want a conflict: %s", fields, res.status, res.body)
		}
		return res.object(t)["error"].(string)
	}

	step("Konflikt am gemeinsamen Tag", func(t *testing.T) {
		series(t, 13, map[string]any{"pattern": "weekly", "weekdays": []int{1}, "validFrom": "2027-01-04"})
		message := refused(t, 13, map[string]any{"pattern": "daily", "dailyKind": "every_n", "intervalDays": 3, "validFrom": "2027-01-04"})
		if want := "Mitarbeiter:in hat bereits einen überschneidenden Einsatz am Montag, 4. Januar 2027"; message != want {
			t.Errorf("message = %q, want %q", message, want)
		}
	})

	step("Abwechselnde Wochen ohne Konflikt", func(t *testing.T) {
		series(t, 14, map[string]any{"pattern": "weekly", "weekdays": []int{3}, "intervalWeeks": 2, "anchorWeek": "2027-01-04", "validFrom": "2027-01-04"})
		series(t, 14, map[string]any{"pattern": "weekly", "weekdays": []int{3}, "intervalWeeks": 4, "anchorWeek": "2027-01-11", "validFrom": "2027-01-04"})
		refused(t, 14, map[string]any{"pattern": "weekly", "weekdays": []int{3}, "intervalWeeks": 4, "anchorWeek": "2027-01-18", "validFrom": "2027-01-04"})
	})

	step("Feiertagsmuster ohne die Option", func(t *testing.T) {
		message := refused(t, 15, map[string]any{"pattern": "daily", "dailyKind": "sundays_holidays", "skipHolidays": true, "validFrom": "2027-03-22"})
		if message != "Dieses Muster schließt Feiertage ein" {
			t.Errorf("message = %q", message)
		}
	})
}
