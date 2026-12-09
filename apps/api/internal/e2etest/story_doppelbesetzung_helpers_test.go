//go:build e2e

package e2etest

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

// doubleBody asks for a one-day double staffing on w.day.
func (w *planWorld) doubleBody(clientID, first, second, start, end string) map[string]any {
	body := map[string]any{
		"clientId": clientID, "employeeId": first, "secondEmployeeId": second, "serviceTypeId": w.serviceID,
		"weekday": isoWeekday(w.day), "startTime": start, "endTime": end,
		"validFrom": day(w.day), "validTo": day(w.day), "active": true, "notes": e2ePrefix,
	}
	return body
}

// planDouble creates a one-day double staffing on w.day and returns its two
// series, the first carer's first. Both are removed with their visits when the
// test finishes.
func (w *planWorld) planDouble(t *testing.T, clientID, first, second, start, end string) []map[string]any {
	t.Helper()
	res := w.office.send(t, "POST", "/api/v1/assignments", w.doubleBody(clientID, first, second, start, end), nil)
	if res.status != http.StatusCreated {
		t.Fatalf("plan double %s-%s: status %d: %s", start, end, res.status, res.body)
	}
	return w.pairOfAnswer(t, clientID, res)
}

// pairOfAnswer reads the two series of a create answer and removes them later.
func (w *planWorld) pairOfAnswer(t *testing.T, clientID string, res response) []map[string]any {
	t.Helper()
	raw, _ := res.object(t)["assignments"].([]any)
	if len(raw) != 2 {
		t.Fatalf("answer %s, want two series", res.body)
	}
	pair := make([]map[string]any, 0, 2)
	for _, item := range raw {
		series := item.(map[string]any)
		w.removeSeriesLater(t, clientID, series["id"].(string))
		pair = append(pair, series)
	}
	return pair
}

// seriesOf reads a series as the series list gives it.
func (w *planWorld) seriesOf(t *testing.T, clientID, id string) map[string]any {
	t.Helper()
	for _, item := range w.office.must(t, http.StatusOK, "GET", "/api/v1/assignments?clientId="+clientID, nil).items(t) {
		if item["id"] == id {
			return item
		}
	}
	t.Fatalf("series %s of client %s missing in the list", id, clientID)
	return nil
}

// scheduleRow is the series as the schedule of the week of w.day shows it.
func (w *planWorld) scheduleRow(t *testing.T, id string) map[string]any {
	t.Helper()
	res := w.office.must(t, http.StatusOK, "GET", "/api/v1/schedule?weekStart="+day(mondayOf(w.day)), nil).object(t)
	for _, item := range res["assignments"].([]any) {
		if row := item.(map[string]any); row["id"] == id {
			return row
		}
	}
	t.Fatalf("series %s missing in the schedule of the week of %s", id, day(w.day))
	return nil
}

// nameOf is the full name of an employee as the series list shows it.
func (w *planWorld) nameOf(t *testing.T, employeeID string) string {
	t.Helper()
	e := w.office.must(t, http.StatusOK, "GET", "/api/v1/employees/"+employeeID, nil).object(t)
	return e["firstName"].(string) + " " + e["lastName"].(string)
}

// visitOf is the one visit of the carer for the client on w.day, or nil.
func (w *planWorld) visitOf(t *testing.T, clientID, employeeID string) map[string]any {
	t.Helper()
	path := fmt.Sprintf("/api/v1/visits?clientId=%s&employeeId=%s&date=%s", clientID, employeeID, day(w.day))
	visits := w.office.must(t, http.StatusOK, "GET", path, nil).items(t)
	live := visits[:0]
	for _, v := range visits {
		if v["status"] != "cancelled" {
			live = append(live, v)
		}
	}
	switch len(live) {
	case 0:
		return nil
	case 1:
		return live[0]
	}
	t.Fatalf("carer %s has %d visits for the client on %s: %v", employeeID, len(live), day(w.day), live)
	return nil
}

// wantVisitTimes checks the visit runs from start to end in the service zone.
func wantVisitTimes(t *testing.T, v map[string]any, who, start, end string) {
	t.Helper()
	if v == nil {
		t.Fatalf("%s has no visit, want %s-%s", who, start, end)
	}
	from, to := planTimes(t, v)
	if got, want := from.In(time.Local).Format("15:04")+"-"+to.In(time.Local).Format("15:04"), start+"-"+end; got != want {
		t.Fatalf("%s visit %s, want %s", who, got, want)
	}
}

// wantPartner checks the staffing columns of a series: pair, other carer, name.
func wantPartner(t *testing.T, series map[string]any, pairID any, partnerID, partnerName any, missing bool) {
	t.Helper()
	if series["staffingPairId"] != pairID || series["partnerEmployeeId"] != partnerID ||
		series["partnerEmployeeName"] != partnerName || series["partnerMissing"] != missing {
		t.Fatalf("series %v, want pair %v with partner %v (%v), missing %v", series, pairID, partnerID, partnerName, missing)
	}
}
