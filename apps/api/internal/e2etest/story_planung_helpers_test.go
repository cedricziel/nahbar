//go:build e2e

package e2etest

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"testing"
	"time"
)

// planWorld is what the planning stories share: the logins, a service type
// and one workday far enough ahead that no demo visit exists there, yet a new
// one-day series still expands to it. Everything a story plans there belongs
// to E2E clients and employees, so publishing the week touches no demo data.
type planWorld struct {
	office, nicole, petra *session
	serviceID             string
	day                   time.Time
}

func newPlanWorld(t *testing.T) *planWorld {
	t.Helper()
	base := baseURL(t)
	w := &planWorld{
		office: login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de")),
		nicole: login(t, base, envOr("E2E_TEAMLEAD_EMAIL", "team@matthias.de")),
		petra:  login(t, base, envOr("E2E_FIELD_EMAIL", "feld@matthias.de")),
	}
	w.serviceID = w.office.must(t, http.StatusOK, "GET", "/api/v1/service-types", nil).items(t)[0]["id"].(string)
	w.day = w.workdayAhead(t)
	return w
}

// workdayAhead returns the first weekday, 25 to 28 days from now, that is no
// public holiday: a series expands 28 days ahead, and vacation counts workdays.
func (w *planWorld) workdayAhead(t *testing.T) time.Time {
	t.Helper()
	now := time.Now().In(time.Local)
	first := time.Date(now.Year(), now.Month(), now.Day()+25, 0, 0, 0, 0, time.Local)
	holiday := map[string]bool{}
	for year := first.Year(); year <= first.Year()+1; year++ {
		for _, h := range w.office.must(t, http.StatusOK, "GET", fmt.Sprintf("/api/v1/holidays?year=%d", year), nil).items(t) {
			holiday[h["date"].(string)] = true
		}
	}
	for d := first; d.Before(first.AddDate(0, 0, 4)); d = d.AddDate(0, 0, 1) {
		if isoWeekday(d) <= 5 && !holiday[day(d)] {
			return d
		}
	}
	t.Fatalf("no workday from %s on", day(first))
	return first
}

// client creates an E2E client and ends it when the test finishes.
func (w *planWorld) client(t *testing.T) map[string]any {
	t.Helper()
	return createStoryClient(t, w.office, newStoryClient())
}

// employee creates an E2E employee in the given team and deactivates them
// when the test finishes.
func (w *planWorld) employee(t *testing.T, team string) string {
	t.Helper()
	employee := map[string]any{
		"firstName": e2ePrefix, "lastName": "Planung " + rand.Text()[:8], "email": "",
		"employmentType": "part_time", "weeklyHours": 20, "vacationDays": 30, "qualifications": []any{},
		"team": team, "location": "Düsseldorf", "homeAddress": "Testweg 2, 40217 Düsseldorf",
		"startDate": day(w.day.AddDate(-1, 0, 0)), "active": true,
	}
	id := w.office.must(t, http.StatusCreated, "POST", "/api/v1/employees", employee).object(t)["id"].(string)
	t.Cleanup(func() {
		employee["active"] = false
		w.office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+id, employee)
	})
	return id
}

// series asks for a one-day series on w.day and returns the raw answer, so a
// story can also check a refusal.
func (w *planWorld) series(t *testing.T, clientID, employeeID, start, end string) response {
	t.Helper()
	return w.office.send(t, "POST", "/api/v1/assignments", map[string]any{
		"clientId": clientID, "employeeId": employeeID, "serviceTypeId": w.serviceID,
		"weekday": isoWeekday(w.day), "startTime": start, "endTime": end,
		"validFrom": day(w.day), "validTo": day(w.day), "active": true, "notes": e2ePrefix,
	}, nil)
}

// plan creates a one-day series on w.day and returns its draft visit. When the
// test finishes it deletes the series and marks what is left of its visits as
// not held, so no E2E visit stays on a plan.
func (w *planWorld) plan(t *testing.T, clientID, employeeID, start, end string) map[string]any {
	t.Helper()
	res := w.series(t, clientID, employeeID, start, end)
	if res.status != http.StatusCreated {
		t.Fatalf("plan %s-%s: status %d: %s", start, end, res.status, res.body)
	}
	series := res.object(t)["id"].(string)
	t.Cleanup(func() {
		w.office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+series, nil)
		for _, v := range w.office.must(t, http.StatusOK, "GET", "/api/v1/visits?clientId="+clientID, nil).items(t) {
			if v["status"] == "planned" || v["status"] == "in_progress" {
				w.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+v["id"].(string)+"/cancel",
					map[string]any{"status": "missed", "reason": e2ePrefix + " cleanup"})
			}
		}
	})
	visits := w.office.must(t, http.StatusOK, "GET",
		fmt.Sprintf("/api/v1/visits?clientId=%s&employeeId=%s&date=%s", clientID, employeeID, day(w.day)), nil).items(t)
	if len(visits) != 1 {
		t.Fatalf("series on %s expanded to %d visits, want 1: %v", day(w.day), len(visits), visits)
	}
	return visits[0]
}

// publish publishes the week of w.day as who and returns the counts. It first
// checks that the week holds no unpublished demo visit, which publishing
// would publish too.
func (w *planWorld) publish(t *testing.T, who *session) map[string]any {
	t.Helper()
	monday := mondayOf(w.day)
	path := fmt.Sprintf("/api/v1/visits?from=%s&to=%s&limit=%d", day(monday), day(monday.AddDate(0, 0, 6)), weekLimit)
	visits := w.office.must(t, http.StatusOK, "GET", path, nil).items(t)
	if len(visits) >= weekLimit {
		t.Fatalf("the week of %s holds a full page of visits; publishing it could touch demo data", day(monday))
	}
	for _, v := range visits {
		if v["publishState"] != "published" && !isE2E(v) {
			t.Fatalf("the week of %s holds the unpublished demo visit %v", day(monday), v["id"])
		}
	}
	return who.must(t, http.StatusOK, "POST", "/api/v1/schedule/publish", map[string]string{"weekStart": day(w.day)}).object(t)
}

// visits lists the visits s sees on w.day.
func (w *planWorld) visits(t *testing.T, s *session) []map[string]any {
	t.Helper()
	return s.must(t, http.StatusOK, "GET", "/api/v1/visits?date="+day(w.day), nil).items(t)
}

// find returns the visit with the id, or nil.
func planFind(visits []map[string]any, id string) map[string]any {
	for _, v := range visits {
		if v["id"] == id {
			return v
		}
	}
	return nil
}

// reschedule moves the visit by shift on w.day and returns it as stored.
func (w *planWorld) reschedule(t *testing.T, who *session, v map[string]any, shift time.Duration) map[string]any {
	t.Helper()
	start, end := planTimes(t, v)
	moved := who.must(t, http.StatusOK, "PUT", "/api/v1/visits/"+v["id"].(string)+"/reschedule", map[string]any{
		"date": day(w.day), "startTime": start.Add(shift).In(time.Local).Format("15:04"), "endTime": end.Add(shift).In(time.Local).Format("15:04"),
	}).object(t)
	return moved["visit"].(map[string]any)
}

func planTimes(t *testing.T, v map[string]any) (start, end time.Time) {
	t.Helper()
	start, err1 := time.Parse(time.RFC3339, v["plannedStart"].(string))
	end, err2 := time.Parse(time.RFC3339, v["plannedEnd"].(string))
	if err1 != nil || err2 != nil {
		t.Fatalf("visit times %v / %v: %v %v", v["plannedStart"], v["plannedEnd"], err1, err2)
	}
	return start, end
}
