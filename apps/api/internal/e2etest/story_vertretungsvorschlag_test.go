//go:build e2e

package e2etest

import (
	"net/http"
	"testing"
)

func TestStoriesVertretungsvorschlag(t *testing.T) {
	w := newPlanWorld(t)

	const noWishes = "Vertretungswünsche am Kunden fehlen (Change vertretungsvorschlag, Aufgabe 1.2)"
	const noSuggestions = "Vertretungsvorschlag fehlt (Change vertretungsvorschlag, Aufgabe 1.3)"
	const noNotices = "Hinweise (Change hinweise-in-der-app) fehlen"

	// Story: vertretungsvorschlag: Betroffene Einsätze sofort sichtbar
	t.Run("Betroffene Einsätze sofort sichtbar", func(t *testing.T) {
		employee := w.employee(t, "E2E Team")
		first := w.plan(t, w.client(t)["id"].(string), employee, "08:00", "09:00")
		second := w.plan(t, w.client(t)["id"].(string), employee, "09:00", "10:00")
		cancelled := w.plan(t, w.client(t)["id"].(string), employee, "10:00", "11:00")
		w.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+cancelled["id"].(string)+"/cancel",
			map[string]any{"status": "missed", "reason": e2ePrefix + " Absage"})

		sick := w.office.must(t, http.StatusCreated, "POST", "/api/v1/absences", map[string]any{
			"employeeId": employee, "type": "sick", "startDate": day(w.day), "endDate": day(w.day), "note": e2ePrefix,
		}).object(t)
		t.Cleanup(func() {
			w.office.must(t, http.StatusOK, "POST", "/api/v1/absences/"+sick["id"].(string)+"/cancel", map[string]any{})
		})

		list := w.office.must(t, http.StatusOK, "GET", "/api/v1/absences/"+sick["id"].(string)+"/affected-visits", nil).items(t)
		if len(list) != 2 || list[0]["id"] != first["id"] || list[1]["id"] != second["id"] {
			t.Fatalf("affected visits %v, want %v then %v and not the cancelled one", list, first["id"], second["id"])
		}
		for _, v := range list {
			if v["clientName"] == "" || v["serviceName"] == "" || v["plannedStart"] == "" {
				t.Fatalf("affected visit %v lacks client, service or time", v)
			}
		}
	})

	// Story: vertretungsvorschlag: Wünsche am Kunden speichern
	t.Run("Wünsche am Kunden speichern", func(t *testing.T) { pending(t, noWishes) })

	// Story: vertretungsvorschlag: Bevorzugt und ausgeschlossen zugleich
	t.Run("Bevorzugt und ausgeschlossen zugleich", func(t *testing.T) { pending(t, noWishes) })

	// Story: vertretungsvorschlag: Nur verfügbare Vertretungen
	t.Run("Nur verfügbare Vertretungen", func(t *testing.T) { pending(t, noSuggestions) })

	// Story: vertretungsvorschlag: Bevorzugte Vertretung steht oben
	t.Run("Bevorzugte Vertretung steht oben", func(t *testing.T) { pending(t, noSuggestions) })

	// Story: vertretungsvorschlag: Bekannte Betreuungskraft steht vor Unbekannten
	t.Run("Bekannte Betreuungskraft steht vor Unbekannten", func(t *testing.T) { pending(t, noSuggestions) })

	// Story: vertretungsvorschlag: Ausgeschlossene werden nie vorgeschlagen
	t.Run("Ausgeschlossene werden nie vorgeschlagen", func(t *testing.T) { pending(t, noSuggestions) })

	// Story: vertretungsvorschlag: Ausgeschlossene manuell zuweisen
	t.Run("Ausgeschlossene manuell zuweisen", func(t *testing.T) { pending(t, noWishes) })

	// Story: vertretungsvorschlag: Vertretung nicht gewünscht
	t.Run("Vertretung nicht gewünscht", func(t *testing.T) { pending(t, noSuggestions) })

	// Story: vertretungsvorschlag: Vertretung informiert die Mitarbeitenden
	t.Run("Vertretung informiert die Mitarbeitenden", func(t *testing.T) { pending(t, noNotices) })

	// Story: vertretungsvorschlag: Vertretung informiert die Kundin in der App
	t.Run("Vertretung informiert die Kundin in der App", func(t *testing.T) { pending(t, noNotices) })

	// Story: vertretungsvorschlag: Kunde ohne App-Zugang
	t.Run("Kunde ohne App-Zugang", func(t *testing.T) {
		pending(t, "Kennzeichen „Kunde informiert“ fehlt (Change vertretungsvorschlag, Aufgabe 1.6)")
	})

	// Story: vertretungsvorschlag: Zuweisung im Entwurf
	t.Run("Zuweisung im Entwurf", func(t *testing.T) { pending(t, noNotices) })
}
