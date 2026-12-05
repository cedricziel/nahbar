//go:build e2e

package e2etest

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestStoriesUrlaubsplanung(t *testing.T) {
	w := newPlanWorld(t)

	// absence records an absence of the employee on w.day and cancels it when the test finishes.
	absence := func(t *testing.T, employeeID, kind string) map[string]any {
		t.Helper()
		created := w.office.must(t, http.StatusCreated, "POST", "/api/v1/absences", map[string]any{
			"employeeId": employeeID, "type": kind, "startDate": day(w.day), "endDate": day(w.day), "note": e2ePrefix,
		}).object(t)
		t.Cleanup(func() {
			w.office.must(t, http.StatusOK, "POST", "/api/v1/absences/"+created["id"].(string)+"/cancel", map[string]any{})
		})
		return created
	}
	affected := func(t *testing.T, absenceID string) []map[string]any {
		t.Helper()
		return w.office.must(t, http.StatusOK, "GET", "/api/v1/absences/"+absenceID+"/affected-visits", nil).items(t)
	}

	// Story: urlaubsplanung: Krankmeldung erfassen
	t.Run("Krankmeldung erfassen", func(t *testing.T) {
		employee := w.employee(t, "E2E Team")
		client := w.client(t)
		planned := w.plan(t, client["id"].(string), employee, "08:00", "09:00")

		sick := absence(t, employee, "sick")
		if sick["status"] != "approved" {
			t.Fatalf("sick note has status %v, want approved at once", sick["status"])
		}

		list := affected(t, sick["id"].(string))
		if len(list) != 1 || list[0]["id"] != planned["id"] {
			t.Fatalf("affected visits %v, want the planned %v", list, planned["id"])
		}

		res := w.series(t, w.client(t)["id"].(string), employee, "10:00", "11:00")
		if res.status != http.StatusConflict || !strings.Contains(string(res.body), "abwesend") {
			t.Fatalf("planning on the sick day: status %d: %s, want 409 naming the absence", res.status, res.body)
		}
	})

	// Story: urlaubsplanung: Selbst krankmelden
	t.Run("Selbst krankmelden", func(t *testing.T) {
		balance := func() any {
			return w.petra.must(t, http.StatusOK, "GET", "/api/v1/absences/balance?year="+w.day.Format("2006"), nil).object(t)["remaining"]
		}
		before := balance()

		sick := w.petra.must(t, http.StatusCreated, "POST", "/api/v1/absences", map[string]any{
			"employeeId": w.petra.employeeID, "type": "sick", "startDate": day(w.day), "endDate": day(w.day), "note": e2ePrefix,
		}).object(t)
		t.Cleanup(func() {
			w.petra.must(t, http.StatusOK, "POST", "/api/v1/absences/"+sick["id"].(string)+"/cancel", map[string]any{})
		})
		if sick["status"] != "approved" || balance() != before {
			t.Fatalf("sick note has status %v, balance %v before and %v after; want approved and unchanged", sick["status"], before, balance())
		}

		otherTeam := w.employee(t, "E2E Team")
		w.nicole.must(t, http.StatusForbidden, "POST", "/api/v1/absences", map[string]any{
			"employeeId": otherTeam, "type": "sick", "startDate": day(w.day), "endDate": day(w.day), "note": e2ePrefix,
		})
	})

	// Story: urlaubsplanung: Urlaub kollidiert mit Einsätzen
	t.Run("Urlaub kollidiert mit Einsätzen", func(t *testing.T) {
		employee := w.employee(t, "E2E Team")
		client := w.client(t)
		planned := w.plan(t, client["id"].(string), employee, "08:00", "09:00")

		vacation := absence(t, employee, "vacation")
		if vacation["status"] != "requested" {
			t.Fatalf("vacation has status %v, want requested", vacation["status"])
		}

		list := affected(t, vacation["id"].(string))
		if len(list) != 1 || list[0]["id"] != planned["id"] || list[0]["status"] != "planned" {
			t.Fatalf("affected visits %v, want the planned %v", list, planned["id"])
		}
		if name, _ := list[0]["clientName"].(string); !strings.HasSuffix(name, client["lastName"].(string)) || list[0]["serviceName"] == "" {
			t.Fatalf("affected visit %v lacks client or service", list[0])
		}
		if start, end := planTimes(t, list[0]); start.In(time.Local).Format("15:04") != "08:00" || end.In(time.Local).Format("15:04") != "09:00" {
			t.Fatalf("affected visit runs %v to %v, want 08:00 to 09:00", start, end)
		}
	})
}
