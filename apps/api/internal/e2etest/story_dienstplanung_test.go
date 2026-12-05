//go:build e2e

package e2etest

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestStoriesDienstplanung(t *testing.T) {
	w := newPlanWorld(t)

	// Story: dienstplanung: Plan veröffentlichen
	t.Run("Plan veröffentlichen", func(t *testing.T) {
		planned := w.plan(t, w.client(t)["id"].(string), w.petra.employeeID, "04:00", "04:30")
		id := planned["id"].(string)
		if planFind(w.visits(t, w.petra), id) != nil {
			t.Fatal("Petra sees the visit before Nicole published the week")
		}

		w.publish(t, w.nicole)

		// The plan reaches Petra through the app's own visit list; no document is involved.
		seen := planFind(w.visits(t, w.petra), id)
		if seen == nil || seen["publishState"] != "published" {
			t.Fatalf("Petra's visit after publishing: %v", seen)
		}
	})

	// Story: dienstplanung: Nach Veröffentlichung ändern
	t.Run("Nach Veröffentlichung ändern", func(t *testing.T) {
		planned := w.plan(t, w.client(t)["id"].(string), w.petra.employeeID, "05:00", "05:30")
		w.publish(t, w.nicole)

		w.reschedule(t, w.nicole, planned, 30*time.Minute)

		seen := planFind(w.visits(t, w.petra), planned["id"].(string))
		if seen == nil || seen["publishState"] != "changed" {
			t.Fatalf("Petra's visit after the change: %v, want publishState changed", seen)
		}
	})

	// Story: dienstplanung: Veröffentlichung pro Woche
	t.Run("Veröffentlichung pro Woche", func(t *testing.T) {
		own := w.plan(t, w.client(t)["id"].(string), w.petra.employeeID, "06:00", "06:30")
		otherTeam := w.plan(t, w.client(t)["id"].(string), w.employee(t, "E2E Team"), "06:00", "06:30")

		res := w.publish(t, w.nicole)
		if n, _ := res["published"].(float64); n < 1 {
			t.Fatalf("Nicole published %v visits, want at least Petra's", res["published"])
		}
		state := func(v map[string]any) any {
			return w.office.must(t, http.StatusOK, "GET", "/api/v1/visits/"+v["id"].(string), nil).object(t)["publishState"]
		}
		if state(own) != "published" || state(otherTeam) != "draft" {
			t.Fatalf("after Nicole published: own team %v, other team %v, want published and draft", state(own), state(otherTeam))
		}

		res = w.publish(t, w.office)
		if n, _ := res["published"].(float64); n < 1 || state(otherTeam) != "published" {
			t.Fatalf("office published %v visits, other team's visit is %v", res["published"], state(otherTeam))
		}

		w.reschedule(t, w.office, own, 30*time.Minute)
		res = w.publish(t, w.office)
		if n, _ := res["republished"].(float64); n < 1 || state(own) != "published" {
			t.Fatalf("office republished %v visits, the changed visit is %v", res["republished"], state(own))
		}
	})

	// Story: dienstplanung: Doppelbelegung
	t.Run("Doppelbelegung", func(t *testing.T) {
		employee := w.employee(t, "E2E Team")
		w.plan(t, w.client(t)["id"].(string), employee, "07:00", "08:00")

		res := w.series(t, w.client(t)["id"].(string), employee, "07:30", "08:30")
		if res.status != http.StatusConflict {
			t.Fatalf("overlapping series: status %d, want 409: %s", res.status, res.body)
		}
		conflicts, _ := res.object(t)["conflicts"].([]any)
		if len(conflicts) != 1 || !strings.Contains(conflicts[0].(string), "überschneidend") {
			t.Fatalf("conflicts %v, want one overlap hint", conflicts)
		}
	})
}
