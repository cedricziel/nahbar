//go:build e2e

package e2etest

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"
)

func TestStoriesDienstplanungWoechentlich(t *testing.T) {
	w := newPlanWorld(t)

	// Story: dienstplanung: Wöchentliche Betreuung anlegen
	t.Run("Wöchentliche Betreuung anlegen", func(t *testing.T) {
		client := w.client(t)["id"].(string)
		employee := w.employee(t, "E2E Team")

		// Three full weeks that start soon enough for the series to expand over all of them:
		// a series expands 28 days ahead, and this one ends 27 days from today at the latest.
		now := time.Now().In(time.Local)
		firstMonday := mondayOf(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)).AddDate(0, 0, 7)
		lastDay := firstMonday.AddDate(0, 0, 20)
		for _, offset := range []int{0, 3, 7, 10, 14, 17} {
			if d := firstMonday.AddDate(0, 0, offset); slices.Contains(holidaysIn(t, w, d.Year()), day(d)) {
				t.Skipf("%s is a public holiday, the plan would skip it", day(d))
			}
		}
		var series []string
		for _, weekday := range []int{1, 4} {
			created := w.office.must(t, http.StatusCreated, "POST", "/api/v1/assignments", map[string]any{
				"clientId": client, "employeeId": employee, "serviceTypeId": w.serviceID,
				"weekday": weekday, "startTime": "09:00", "endTime": "11:00",
				"validFrom": day(firstMonday), "validTo": day(lastDay), "active": true, "notes": e2ePrefix,
			}).object(t)
			series = append(series, created["id"].(string))
		}
		t.Cleanup(func() {
			for _, id := range series {
				w.office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+id, nil)
			}
			for _, v := range w.office.must(t, http.StatusOK, "GET", "/api/v1/visits?clientId="+client, nil).items(t) {
				if v["status"] == "planned" {
					w.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+v["id"].(string)+"/cancel",
						map[string]any{"status": "missed", "reason": e2ePrefix + " cleanup"})
				}
			}
		})

		visits := w.office.must(t, http.StatusOK, "GET",
			fmt.Sprintf("/api/v1/visits?clientId=%s&from=%s&to=%s", client, day(firstMonday), day(lastDay)), nil).items(t)
		var got []string
		for _, v := range visits {
			start, end := planTimes(t, v)
			got = append(got, fmt.Sprintf("%s %s-%s", day(start.In(time.Local)), start.In(time.Local).Format("15:04"), end.In(time.Local).Format("15:04")))
		}
		slices.Sort(got)
		var want []string
		for week := 0; week < 3; week++ {
			for _, offset := range []int{0, 3} {
				want = append(want, day(firstMonday.AddDate(0, 0, 7*week+offset))+" 09:00-11:00")
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("visits = %v, want a Monday and a Thursday 09:00-11:00 in each of the three weeks: %v", got, want)
		}
	})
}

// holidaysIn lists the public holidays of a year as dates.
func holidaysIn(t *testing.T, w *planWorld, year int) []string {
	t.Helper()
	var out []string
	for _, h := range w.office.must(t, http.StatusOK, "GET", fmt.Sprintf("/api/v1/holidays?year=%d", year), nil).items(t) {
		out = append(out, h["date"].(string))
	}
	return out
}
