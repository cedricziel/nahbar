//go:build e2e

package e2etest

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// The journey of the deploy milestone of the change zwei-wochen-planer (task
// 3.1): Nicole plans a weekly and a 14-day series for Petra and sees her
// unevenly distributed over week A and week B, adds a second 14-day series in
// week B and the flag disappears. Petra and Nicole are E2E
// logins of an E2E team, so no demo employee or visit changes the numbers.
// It carries no "Story:" tag: the scenarios are tagged on the tests of
// internal/api.
func TestJourneyZweiWochenPlaner(t *testing.T) {
	w := newPlanWorld(t)
	office := w.office
	team := e2ePrefix + " Zwei Wochen " + strings.ToLower(fmt.Sprint(time.Now().UnixNano()%1e8))
	journey := t
	petra, nicoleEmployee := w.employee(t, team), w.employee(t, team)
	nicole := storyLoginAs(t, office, "teamlead", nicoleEmployee, "")
	clientID := w.client(t)["id"].(string)

	weekA, weekB, workdays := w.weekPair(t)
	t.Cleanup(func() {
		for _, v := range office.must(t, http.StatusOK, "GET", "/api/v1/visits?clientId="+clientID, nil).items(t) {
			if v["status"] == "planned" || v["status"] == "in_progress" {
				office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+v["id"].(string)+"/cancel",
					map[string]any{"status": "missed", "reason": e2ePrefix + " cleanup"})
			}
		}
	})
	// series has Nicole plan a series for Petra on weekday, starting in the week of from.
	series := func(t *testing.T, weekday, hours int, interval int, from time.Time) {
		t.Helper()
		body := map[string]any{
			"clientId": clientID, "employeeId": petra, "serviceTypeId": w.serviceID,
			"pattern": "weekly", "weekdays": []int{weekday}, "intervalWeeks": interval, "anchorWeek": day(from),
			"startTime": "09:00", "endTime": fmt.Sprintf("%02d:00", 9+hours),
			"validFrom": day(from), "validTo": day(weekB.AddDate(0, 0, 6)), "active": true, "notes": e2ePrefix,
		}
		// Judged in week A, so both weeks lie within the 28 days a series expands ahead.
		created := nicole.send(t, "POST", "/api/v1/assignments", body,
			map[string]string{"X-Test-Now": weekA.Add(12 * time.Hour).Format(time.RFC3339)}).
			expectStatus(t, http.StatusCreated).object(t)
		// The series ends with the journey, not with the step that plans it.
		journey.Cleanup(func() {
			office.must(journey, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+created["id"].(string), nil)
		})
	}
	// petraWeeks is Petra's row of the view Nicole opens on the given week.
	petraWeeks := func(t *testing.T, week time.Time) map[string]any {
		t.Helper()
		out := nicole.must(t, http.StatusOK, "GET", "/api/v1/utilization/two-weeks?week="+day(week)+"&team="+url.QueryEscape(team), nil).object(t)
		if a, b := out["weekA"].(map[string]any), out["weekB"].(map[string]any); a["start"] != day(weekA) || b["start"] != day(weekB) {
			t.Fatalf("pair of %s = %v and %v, want the weeks of %s and %s", day(week), a, b, day(weekA), day(weekB))
		}
		for _, item := range out["items"].([]any) {
			if item := item.(map[string]any); item["employeeId"] == petra {
				return item
			}
		}
		t.Fatalf("Petra is missing from the view: %v", out["items"])
		return nil
	}
	planned := func(item map[string]any, week string) float64 {
		return item[week].(map[string]any)["plannedHours"].(float64)
	}

	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !journey.Run(name, run) {
			journey.FailNow()
		}
	}

	step("Nicole plant eine wöchentliche und eine 14-tägige Serie", func(t *testing.T) {
		series(t, workdays[0], 4, 1, weekA)
		series(t, workdays[1], 3, 2, weekA)
	})

	step("Die Ansicht zeigt Petra ungleich verteilt", func(t *testing.T) {
		// Opened on a day of week B, the view still leads back to the pair.
		item := petraWeeks(t, weekB.AddDate(0, 0, 2))
		if a, b := planned(item, "a"), planned(item, "b"); a != 7 || b != 4 {
			t.Fatalf("planned hours = %v in week A and %v in week B, want 7 and 4", a, b)
		}
		if item["plannedDifference"] != float64(3) || item["uneven"] != true {
			t.Fatalf("difference %v, uneven %v, want 3 and unevenly distributed", item["plannedDifference"], item["uneven"])
		}
		if target := item["a"].(map[string]any)["targetHours"]; target != float64(20) {
			t.Errorf("target of week A = %v, want Petra's 20 weekly hours", target)
		}
	})

	step("Eine zweite 14-tägige Serie in Woche B gleicht aus", func(t *testing.T) {
		series(t, workdays[2], 3, 2, weekB)
		item := petraWeeks(t, weekA)
		if a, b := planned(item, "a"), planned(item, "b"); a != 7 || b != 7 {
			t.Fatalf("planned hours = %v in week A and %v in week B, want 7 and 7", a, b)
		}
		if item["plannedDifference"] != float64(0) || item["uneven"] != false {
			t.Fatalf("difference %v, uneven %v, want 0 and no flag", item["plannedDifference"], item["uneven"])
		}
	})
}

// weekPair returns the Mondays of the nearest pair of an odd and an even week
// that starts after the coming Monday,
// and three weekdays on which neither week has a public holiday.
func (w *planWorld) weekPair(t *testing.T) (weekA, weekB time.Time, workdays [3]int) {
	t.Helper()
	now := time.Now().In(time.Local)
	weekA = mondayOf(time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.Local)).AddDate(0, 0, 7)
	// Week 53 is odd but its week B, week 1, leads on to the next pair.
	for _, isoWeek := weekA.ISOWeek(); isoWeek%2 == 0 || isoWeek == 53; _, isoWeek = weekA.ISOWeek() {
		weekA = weekA.AddDate(0, 0, 7)
	}
	weekB = weekA.AddDate(0, 0, 7)
	holiday := map[string]bool{}
	for year := weekA.Year(); year <= weekB.AddDate(0, 0, 6).Year(); year++ {
		for _, h := range w.office.must(t, http.StatusOK, "GET", fmt.Sprintf("/api/v1/holidays?year=%d", year), nil).items(t) {
			holiday[h["date"].(string)] = true
		}
	}
	var free []int
	for weekday := 1; weekday <= 5; weekday++ {
		if !holiday[day(weekA.AddDate(0, 0, weekday-1))] && !holiday[day(weekB.AddDate(0, 0, weekday-1))] {
			free = append(free, weekday)
		}
	}
	if len(free) < 3 {
		t.Skipf("fewer than three weekdays without a public holiday in the weeks of %s and %s", day(weekA), day(weekB))
	}
	copy(workdays[:], free)
	return weekA, weekB, workdays
}
