//go:build e2e

package e2etest

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

// staffedDemand is a care demand that also says how many carers a visit needs.
func staffedDemand(visits, intervalWeeks, minutes, staff any) map[string]any {
	d := demand(visits, intervalWeeks, minutes)
	d["staff"] = staff
	return d
}

func wantStaffedDemand(visits, intervalWeeks, minutes, staff any) map[string]any {
	return map[string]any{"visits": visits, "intervalWeeks": intervalWeeks, "minutes": minutes, "staff": staff}
}

// staffedClient creates an active E2E client whose demand names the number of carers.
func (w *planWorld) staffedClient(t *testing.T, visits, intervalWeeks, minutes, staff any) string {
	t.Helper()
	client := newStoryClient()
	client["status"] = "active"
	client["careDemand"] = staffedDemand(visits, intervalWeeks, minutes, staff)
	return createStoryClient(t, w.office, client)["id"].(string)
}

// pairSeries joins two series of the same client into one double staffing, as
// the create call of a double-staffed series does.
func pairSeries(t *testing.T, a, b string) {
	t.Helper()
	tag, err := ownerPool(t).Exec(context.Background(),
		`UPDATE assignments SET staffing_pair_id=gen_random_uuid() WHERE id=$1::uuid`, a)
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("pair series %s: %v (%d rows)", a, err, tag.RowsAffected())
	}
	if _, err := ownerPool(t).Exec(context.Background(),
		`UPDATE assignments SET staffing_pair_id=(SELECT staffing_pair_id FROM assignments WHERE id=$1::uuid) WHERE id=$2::uuid`, a, b); err != nil {
		t.Fatalf("pair series %s with %s: %v", a, b, err)
	}
}

// Scenarios of openspec/changes/doppelbesetzung: a visit or series staffed by two carers at once.
func TestStoriesDoppelbesetzung(t *testing.T) {
	// Story: doppelbesetzung: Bedarf mit zwei Kräften erfassen
	t.Run("Bedarf mit zwei Kräften erfassen", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		me := office.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)
		id := createStoryClient(t, office, newStoryClient())["id"].(string)
		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(1, 1, 120))
		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, wantStaffedDemand(1.0, 1.0, 120.0, 1.0)) {
			t.Fatalf("care demand before = %v, want one carer by default", got)
		}

		office.must(t, http.StatusOK, "PUT", careDemandPath(id), staffedDemand(1, 1, 120, 2))

		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, wantStaffedDemand(1.0, 1.0, 120.0, 2.0)) {
			t.Fatalf("care demand = %v, want two carers", got)
		}
		newest, _ := historyOf(t, office, "client", id)
		state := versionOf(t, office, "client", id, int(newest[0]["version"].(float64)))["state"].(map[string]any)
		if newest[0]["actorUserId"] != me["id"] || state["care_staff"] != 2.0 {
			t.Fatalf("newest version = %v, state %v, want the editor and care_staff 2", newest[0], state)
		}
		for _, staff := range []any{3, -1} {
			wantRefused(t, office.send(t, "PUT", careDemandPath(id), staffedDemand(1, 1, 120, staff), nil), "careDemand.staff")
		}
	})

	// Story: doppelbesetzung: Serie mit zwei Kräften anlegen
	t.Run("Serie mit zwei Kräften anlegen", func(t *testing.T) {
		pending(t, "Serien haben genau eine Kraft (doppelbesetzung, Task 2.1)")
	})

	// Story: doppelbesetzung: Zweimal dieselbe Kraft
	t.Run("Zweimal dieselbe Kraft", func(t *testing.T) {
		pending(t, "Serien haben genau eine Kraft (doppelbesetzung, Task 2.1)")
	})

	// Story: doppelbesetzung: Konfliktprüfung je Kraft
	t.Run("Konfliktprüfung je Kraft", func(t *testing.T) {
		pending(t, "Serien haben genau eine Kraft (doppelbesetzung, Task 2.1)")
	})

	// Story: doppelbesetzung: Gemeinsame Angaben ändern
	t.Run("Gemeinsame Angaben ändern", func(t *testing.T) {
		pending(t, "Serien haben genau eine Kraft (doppelbesetzung, Task 2.1)")
	})

	// Story: doppelbesetzung: Kraft einer Doppelbesetzung tauschen
	t.Run("Kraft einer Doppelbesetzung tauschen", func(t *testing.T) {
		pending(t, "Serien haben genau eine Kraft (doppelbesetzung, Task 2.1)")
	})

	// Story: doppelbesetzung: Zweite Kraft fehlt
	t.Run("Zweite Kraft fehlt", func(t *testing.T) {
		pending(t, "Serien haben genau eine Kraft (doppelbesetzung, Task 2.1)")
	})

	// Story: doppelbesetzung: Arbeitszeit beider Kräfte
	t.Run("Arbeitszeit beider Kräfte", func(t *testing.T) {
		pending(t, "Serien haben genau eine Kraft (doppelbesetzung, Task 2.1)")
	})

	// Story: doppelbesetzung: Doppelbesetzung im Dienstplan
	t.Run("Doppelbesetzung im Dienstplan", func(t *testing.T) {
		pending(t, "Dienstplan zeigt keine Doppelbesetzung (doppelbesetzung, Task 5.1)")
	})

	// Story: doppelbesetzung: Doppelbesetzten Bedarf einplanen
	t.Run("Doppelbesetzten Bedarf einplanen", func(t *testing.T) {
		pending(t, "Bedarf einplanen kennt keine zweite Kraft (doppelbesetzung, Task 2.2)")
	})

	// Story: doppelbesetzung: Doppelbesetzter Bedarf mit nur einer Kraft
	t.Run("Doppelbesetzter Bedarf mit nur einer Kraft", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.staffedClient(t, 1, 1, 120, 2)
		w.demandSeries(t, seriesSpec{clientID: id, employeeID: w.employee(t, "E2E Team"), weekday: 1, start: "10:00", end: "12:00"})

		entry := openEntry(t, w.office, w.demandWeek(), id)

		wantCoverage(t, entry, 0, 1, 0, 120.0)
		if entry["staff"] != 2.0 || entry["incompletePairs"] != 0.0 {
			t.Fatalf("entry %v, want staff 2: a single carer is not a visit with two carers", entry)
		}
	})

	// Story: doppelbesetzung: Doppelbesetzung zählt einmal
	t.Run("Doppelbesetzung zählt einmal", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.demandClient(t, "active", 2, 1, 90)
		petra, sandra := w.employee(t, "E2E Team"), w.employee(t, "E2E Team")
		first := w.demandSeries(t, seriesSpec{clientID: id, employeeID: petra, weekday: 1, start: "10:00", end: "11:30"})
		second := w.demandSeries(t, seriesSpec{clientID: id, employeeID: sandra, weekday: 1, start: "10:00", end: "11:30"})
		if entry := openEntry(t, w.office, w.demandWeek(), id); entry != nil {
			t.Fatalf("two separate series cover two visits, the client is open: %v", entry)
		}
		pairSeries(t, first, second)

		entry := openEntry(t, w.office, w.demandWeek(), id)

		wantCoverage(t, entry, 1, 2, 90, 180.0)
		if entry["staff"] != 1.0 {
			t.Fatalf("entry %v, want staff 1", entry)
		}
	})

	// Story: doppelbesetzung: Zweite Kraft für einen einzelnen Einsatz
	t.Run("Zweite Kraft für einen einzelnen Einsatz", func(t *testing.T) {
		pending(t, "Einsätze haben genau eine Kraft (doppelbesetzung, Task 3.1)")
	})

	// Story: doppelbesetzung: Vertretung für eine Kraft
	t.Run("Vertretung für eine Kraft", func(t *testing.T) {
		pending(t, "Einsätze haben genau eine Kraft (doppelbesetzung, Task 3.1)")
	})

	// Story: doppelbesetzung: Doppelbesetzten Einsatz verschieben
	t.Run("Doppelbesetzten Einsatz verschieben", func(t *testing.T) {
		pending(t, "Einsätze haben genau eine Kraft (doppelbesetzung, Task 3.1)")
	})

	// Story: doppelbesetzung: Doppelbesetzten Einsatz absagen
	t.Run("Doppelbesetzten Einsatz absagen", func(t *testing.T) {
		pending(t, "Einsätze haben genau eine Kraft (doppelbesetzung, Task 3.1)")
	})

	// Story: doppelbesetzung: Kollegin in der Feld-App
	t.Run("Kollegin in der Feld-App", func(t *testing.T) {
		pending(t, "Feld-App zeigt keine Kollegin (doppelbesetzung, Task 5.2)")
	})

	// Story: doppelbesetzung: Jede Kraft checkt selbst ein
	t.Run("Jede Kraft checkt selbst ein", func(t *testing.T) {
		pending(t, "Einsätze haben genau eine Kraft (doppelbesetzung, Task 3.1)")
	})

	// Story: doppelbesetzung: Doppelte Zeit auf der Rechnung
	t.Run("Doppelte Zeit auf der Rechnung", func(t *testing.T) {
		pending(t, "Abrechnung kennt keine Doppelbesetzung (doppelbesetzung, Task 4.1)")
	})

	// Story: doppelbesetzung: Leistungsnachweis mit zwei Kräften
	t.Run("Leistungsnachweis mit zwei Kräften", func(t *testing.T) {
		pending(t, "Abrechnung kennt keine Doppelbesetzung (doppelbesetzung, Task 4.1)")
	})

	// Story: doppelbesetzung: Fahrten beider Kräfte
	t.Run("Fahrten beider Kräfte", func(t *testing.T) {
		pending(t, "Abrechnung kennt keine Doppelbesetzung (doppelbesetzung, Task 4.1)")
	})
}
