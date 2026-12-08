//go:build e2e

package e2etest

import (
	"net/http"
	"testing"
	"time"
)

// demandWeek is the Monday of the week the planning stories look at.
func (w *planWorld) demandWeek() time.Time { return mondayOf(w.day) }

// demandClient creates an E2E client with a care demand; nil leaves a part empty.
func (w *planWorld) demandClient(t *testing.T, status string, visits, intervalWeeks, minutes any) string {
	t.Helper()
	client := newStoryClient()
	client["status"] = status
	client["careDemand"] = demand(visits, intervalWeeks, minutes)
	return createStoryClient(t, w.office, client)["id"].(string)
}

// seriesSpec describes a series of the planning stories. validFrom is the
// Monday of the demand week unless set; intervalWeeks 0 means weekly.
type seriesSpec struct {
	clientID, employeeID, start, end string
	weekday, intervalWeeks           int
	anchorWeek, validTo              string
}

func (w *planWorld) seriesBody(spec seriesSpec) map[string]any {
	body := map[string]any{
		"clientId": spec.clientID, "employeeId": spec.employeeID, "serviceTypeId": w.serviceID,
		"weekday": spec.weekday, "startTime": spec.start, "endTime": spec.end,
		"validFrom": day(w.demandWeek()), "active": true, "notes": e2ePrefix,
	}
	if spec.validTo != "" {
		body["validTo"] = spec.validTo
	}
	if spec.intervalWeeks != 0 {
		body["intervalWeeks"] = spec.intervalWeeks
	}
	if spec.anchorWeek != "" {
		body["anchorWeek"] = spec.anchorWeek
	}
	return body
}

// demandSeries creates the series and removes it, with the visits it expanded,
// when the test finishes.
func (w *planWorld) demandSeries(t *testing.T, spec seriesSpec) string {
	t.Helper()
	res := w.office.must(t, http.StatusCreated, "POST", "/api/v1/assignments", w.seriesBody(spec))
	w.removeSeriesLater(t, spec.clientID, res.object(t)["id"].(string))
	return res.object(t)["id"].(string)
}

func (w *planWorld) removeSeriesLater(t *testing.T, clientID, seriesID string) {
	t.Helper()
	t.Cleanup(func() {
		w.office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+seriesID, nil)
		for _, v := range w.office.must(t, http.StatusOK, "GET", "/api/v1/visits?clientId="+clientID, nil).items(t) {
			if v["status"] == "planned" || v["status"] == "in_progress" {
				w.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+v["id"].(string)+"/cancel",
					map[string]any{"status": "missed", "reason": e2ePrefix + " cleanup"})
			}
		}
	})
}

// openDemand reads the open demand of the week as who.
func openDemand(t *testing.T, who *session, week time.Time) []map[string]any {
	t.Helper()
	return who.must(t, http.StatusOK, "GET", "/api/v1/care-demand/open?week="+day(week), nil).items(t)
}

// openEntry is the open demand of the client in the week, or nil when the
// client is not on the list.
func openEntry(t *testing.T, who *session, week time.Time, clientID string) map[string]any {
	t.Helper()
	for _, item := range openDemand(t, who, week) {
		if item["clientId"] == clientID {
			return item
		}
	}
	return nil
}

// wantCoverage checks "planned of needed visits, planned of needed minutes"
// as the list shows them; needed minutes nil means no duration is known.
func wantCoverage(t *testing.T, entry map[string]any, plannedVisits, neededVisits float64, plannedMinutes float64, neededMinutes any) {
	t.Helper()
	if entry == nil {
		t.Fatalf("client missing in the open demand, want %v of %v visits", plannedVisits, neededVisits)
	}
	if entry["plannedVisitsPerWeek"] != plannedVisits || entry["neededVisitsPerWeek"] != neededVisits ||
		entry["plannedMinutesPerWeek"] != plannedMinutes || entry["neededMinutesPerWeek"] != neededMinutes {
		t.Fatalf("coverage %v, want %v of %v visits and %v of %v minutes",
			entry, plannedVisits, neededVisits, plannedMinutes, neededMinutes)
	}
}

func careSeriesPath(clientID string) string { return careDemandPath(clientID) + "/series" }

// careSeriesBody is the choice of the office for the demand of a client:
// weekdays and start, from the Monday of the demand week on.
func (w *planWorld) careSeriesBody(employeeID string, start string, weekdays ...int) map[string]any {
	return map[string]any{
		"employeeId": employeeID, "serviceTypeId": w.serviceID, "weekdays": weekdays,
		"startTime": start, "validFrom": day(w.demandWeek()),
	}
}

// planDemand asks to plan the demand and, when the series come back, removes
// them again when the test finishes.
func (w *planWorld) planDemand(t *testing.T, who *session, clientID string, body map[string]any) response {
	t.Helper()
	res := who.send(t, "POST", careSeriesPath(clientID), body, nil)
	if res.status == http.StatusCreated {
		for _, item := range res.items(t) {
			w.removeSeriesLater(t, clientID, item["id"].(string))
		}
	}
	return res
}

// candidates asks who can take the weekdays, as who.
func (w *planWorld) candidates(t *testing.T, who *session, clientID, weekdays, start string) []map[string]any {
	t.Helper()
	path := careDemandPath(clientID) + "/candidates?weekdays=" + weekdays + "&start=" + start + "&validFrom=" + day(w.demandWeek())
	return who.must(t, http.StatusOK, "GET", path, nil).items(t)
}

// candidateIDs lists the employee IDs of the suggestions in order.
func candidateIDs(items []map[string]any) []string {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item["employeeId"].(string))
	}
	return ids
}
