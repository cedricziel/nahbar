//go:build e2e

package e2etest

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

// Story tests of the change feiertag-ungeplanter-einsatz: a series visit on a
// public holiday under "Nicht an Feiertagen" is created as unplanned instead of
// being dropped, and the office resolves it.

const (
	ostermontag = "2027-03-29"
	easterMonth = "2027-03"
)

// feiertagWorld is Petra's Monday series at an E2E client ("Frau Meier") that
// skips holidays, planned as of 25 March 2027, so the visits of 22 March,
// Ostermontag (29 March, unplanned) and 5 April exist.
type feiertagWorld struct {
	*planWorld
	clientID, seriesID string
	// marchHoursBefore is Petra's planned hours of March 2027 before the series.
	marchHoursBefore float64
}

// easterClock is the time the API judges the planning at (X-Test-Now).
func easterClock() string {
	return time.Date(2027, 3, 25, 10, 0, 0, 0, time.Local).Format(time.RFC3339)
}

// newFeiertagWorld plans the series at the given hour (a quiet hour of the
// night, so no demo series of Petra overlaps) and ends it with the test.
func newFeiertagWorld(t *testing.T, hour int) *feiertagWorld {
	t.Helper()
	w := &feiertagWorld{planWorld: newPlanWorld(t)}
	client := w.client(t)
	w.clientID = client["id"].(string)
	w.marchHoursBefore = w.petraMarchHours(t)
	res := w.office.send(t, "POST", "/api/v1/assignments", map[string]any{
		"clientId": w.clientID, "employeeId": w.petra.employeeID, "serviceTypeId": w.serviceID,
		"pattern": "weekly", "weekdays": []int{1}, "skipHolidays": true, "validFrom": "2027-03-22",
		"startTime": fmt.Sprintf("%02d:00", hour), "endTime": fmt.Sprintf("%02d:00", hour+1), "active": true, "notes": e2ePrefix,
	}, map[string]string{"X-Test-Now": easterClock()})
	if res.status != http.StatusCreated {
		t.Fatalf("series: status %d: %s", res.status, res.body)
	}
	w.seriesID = res.object(t)["id"].(string)
	t.Cleanup(func() {
		w.office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+w.seriesID, nil)
		for _, v := range w.clientVisits(t, w.office) {
			if v["status"] == "planned" || v["status"] == "in_progress" {
				w.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+v["id"].(string)+"/cancel",
					map[string]any{"status": "missed", "reason": e2ePrefix + " cleanup"})
			}
		}
	})
	return w
}

// clientVisits lists the visits of the E2E client from 22 March to 6 April 2027.
func (w *feiertagWorld) clientVisits(t *testing.T, s *session) []map[string]any {
	t.Helper()
	return s.must(t, http.StatusOK, "GET", "/api/v1/visits?clientId="+w.clientID+"&from=2027-03-22&to=2027-04-06", nil).items(t)
}

// visitOn is the visit of the client planned on the day, or nil.
func (w *feiertagWorld) visitOn(t *testing.T, s *session, date string) map[string]any {
	t.Helper()
	for _, v := range w.clientVisits(t, s) {
		if v["status"] != "cancelled" && v["plannedStart"].(string)[:10] == date {
			return v
		}
	}
	return nil
}

// unplanned is the unplanned visit of Ostermontag; the test fails without it.
func (w *feiertagWorld) unplanned(t *testing.T) map[string]any {
	t.Helper()
	v := w.visitOn(t, w.office, ostermontag)
	if v == nil || v["replanReason"] != "holiday" {
		t.Fatalf("visit on Ostermontag = %v, want an unplanned visit (replanReason holiday)", v)
	}
	return v
}

func (w *feiertagWorld) resolve(t *testing.T, s *session, want int, id, action string) response {
	t.Helper()
	return s.send(t, "POST", "/api/v1/visits/"+id+"/resolve-unplanned", map[string]string{"action": action}, nil).expectStatus(t, want)
}

func (w *feiertagWorld) publishWeek(t *testing.T) {
	t.Helper()
	w.nicole.must(t, http.StatusOK, "POST", "/api/v1/schedule/publish", map[string]string{"weekStart": ostermontag})
}

// petraSees lists the visits Petra's day plan holds for the day.
func (w *feiertagWorld) petraSees(t *testing.T, date string) []map[string]any {
	t.Helper()
	return w.petra.must(t, http.StatusOK, "GET", "/api/v1/visits?date="+date, nil).items(t)
}

// petraMarchHours is the planned hours of Petra in March 2027 the utilization shows.
func (w *feiertagWorld) petraMarchHours(t *testing.T) float64 {
	t.Helper()
	for _, item := range w.office.must(t, http.StatusOK, "GET", "/api/v1/utilization?month="+easterMonth, nil).items(t) {
		if item["employeeId"] == w.petra.employeeID {
			return item["plannedHours"].(float64)
		}
	}
	t.Fatalf("utilization of %s holds no row for Petra", easterMonth)
	return 0
}

// unplannedCount is what the week of Ostermontag names in its head.
func (w *feiertagWorld) unplannedCount(t *testing.T) float64 {
	t.Helper()
	out := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/schedule?weekStart="+ostermontag, nil).object(t)
	n, _ := out["unplannedCount"].(float64)
	return n
}

// Story: planungsrhythmus: Ungeplanter Einsatz bleibt der Kraft verborgen
func TestStoryUngeplanterEinsatzVerborgen(t *testing.T) {
	w := newFeiertagWorld(t, 1)
	v := w.unplanned(t)

	w.publishWeek(t)
	if seen := w.petraSees(t, ostermontag); len(seen) != 0 {
		t.Fatalf("Petra's day plan of Ostermontag holds %v, want nothing", seen)
	}
	if got := w.office.must(t, http.StatusOK, "GET", "/api/v1/visits/"+v["id"].(string), nil).object(t); got["publishState"] != "draft" {
		t.Fatalf("unplanned visit is %v after publishing the week, want it left as a draft", got["publishState"])
	}
	// The 22nd (one hour) counts for Petra, Ostermontag does not.
	if got, want := w.petraMarchHours(t), w.marchHoursBefore+1; got != want {
		t.Fatalf("planned hours of Petra in March = %v, want %v (22 March only)", got, want)
	}
	if got := w.unplannedCount(t); got != 1 {
		t.Fatalf("the week head counts %v unplanned visits, want 1", got)
	}
}

// Story: planungsrhythmus: Feiertagseinsatz findet statt
func TestStoryFeiertagseinsatzFindetStatt(t *testing.T) {
	w := newFeiertagWorld(t, 2)
	v := w.unplanned(t)

	res := w.resolve(t, w.nicole, http.StatusOK, v["id"].(string), "keep").object(t)
	if res["status"] != "planned" || res["replanReason"] != nil {
		t.Fatalf("kept visit = %v, want a normal planned visit", res)
	}
	w.publishWeek(t)
	seen := planFind(w.petraSees(t, ostermontag), v["id"].(string))
	if seen == nil || seen["publishState"] != "published" {
		t.Fatalf("Petra sees %v after the week was published, want the visit", seen)
	}
	if got, want := w.petraMarchHours(t), w.marchHoursBefore+2; got != want {
		t.Fatalf("planned hours of Petra in March = %v, want %v: the 22nd and Ostermontag count for her now", got, want)
	}
	if got := w.unplannedCount(t); got != 0 {
		t.Fatalf("the week head counts %v unplanned visits after keep, want 0", got)
	}
}

// Story: planungsrhythmus: Feiertagseinsatz verschieben
func TestStoryFeiertagseinsatzVerschieben(t *testing.T) {
	w := newFeiertagWorld(t, 3)
	v := w.unplanned(t)

	w.nicole.must(t, http.StatusOK, "PUT", "/api/v1/visits/"+v["id"].(string)+"/reschedule",
		map[string]any{"date": "2027-03-30", "startTime": "14:00", "endTime": "15:00"})

	moved := w.visitOn(t, w.office, "2027-03-30")
	if moved == nil || moved["id"] != v["id"] || moved["replanReason"] != nil || moved["employeeId"] != w.petra.employeeID {
		t.Fatalf("visit on 30 March = %v, want the moved visit as a normal visit of Petra", moved)
	}
	if start, end := planTimes(t, moved); start.In(time.Local).Format("15:04") != "14:00" || end.In(time.Local).Format("15:04") != "15:00" {
		t.Fatalf("moved visit runs %v to %v, want 14:00 to 15:00", start, end)
	}
	if left := w.visitOn(t, w.office, ostermontag); left != nil {
		t.Fatalf("Ostermontag still holds %v", left)
	}
	if got := w.unplannedCount(t); got != 0 {
		t.Fatalf("the week head counts %v unplanned visits after the move, want 0", got)
	}
}

// Story: planungsrhythmus: Feiertagseinsatz absagen
func TestStoryFeiertagseinsatzAbsagen(t *testing.T) {
	w := newFeiertagWorld(t, 4)
	v := w.unplanned(t)

	w.resolve(t, w.nicole, http.StatusOK, v["id"].(string), "cancel")

	got := w.office.must(t, http.StatusOK, "GET", "/api/v1/visits/"+v["id"].(string), nil).object(t)
	if got["status"] != "cancelled" || got["statusReason"] != "Feiertag" || got["shortNotice"] == true {
		t.Fatalf("cancelled visit = %v, want status cancelled, reason Feiertag and no short notice", got)
	}
	query := fmt.Sprintf("clientId=%s&periodStart=2027-03-01&periodEnd=2027-03-31", w.clientID)
	if preview := w.office.must(t, http.StatusOK, "GET", "/api/v1/invoices/billable?"+query, nil).object(t); preview["visitCount"] != float64(0) {
		t.Fatalf("billing preview of March = %v, want neither the visit nor a cancellation fee", preview)
	}

	nicole := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)["name"]
	var found map[string]any
	for _, entry := range w.office.must(t, http.StatusOK, "GET", "/api/v1/changes?entityId="+v["id"].(string), nil).items(t) {
		if entry["action"] == "unplanned_cancel" {
			found = entry
		}
	}
	if found == nil || found["actorName"] != nicole {
		t.Fatalf("change history of the visit holds %v, want the cancellation (unplanned_cancel) by %v", found, nicole)
	}
}

// Story: planungsrhythmus: Feldkraft darf nicht auflösen
func TestStoryFeldkraftDarfNichtAufloesen(t *testing.T) {
	w := newFeiertagWorld(t, 5)
	v := w.unplanned(t)

	w.resolve(t, w.petra, http.StatusForbidden, v["id"].(string), "keep")

	if again := w.unplanned(t); again["id"] != v["id"] {
		t.Fatalf("visit after Petra's attempt = %v, want the same unplanned visit", again)
	}
}
