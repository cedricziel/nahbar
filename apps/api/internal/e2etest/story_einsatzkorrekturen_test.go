//go:build e2e

package e2etest

import (
	"net/http"
	"strings"
	"testing"
)

func TestStoriesEinsatzkorrekturen(t *testing.T) {
	w := newPlanWorld(t)

	const noCancelledBy = "Absagezeitpunkt, Absagender und Ausfall fehlen (Change einsatzkorrekturen, Aufgabe 3.1)"
	const noOutage = "Ausfall mit einer Stunde fehlt (Change einsatzkorrekturen, Aufgaben 3.2 und 3.3)"
	const noNotice = "Hinweise (Change hinweise-in-der-app) fehlen"

	// Story: einsatzkorrekturen: Kunde sagt ab
	t.Run("Kunde sagt ab", func(t *testing.T) { pending(t, noCancelledBy) })

	// Story: einsatzkorrekturen: Dienst sagt ab
	t.Run("Dienst sagt ab", func(t *testing.T) { pending(t, noCancelledBy) })

	// Story: einsatzkorrekturen: Ohne Grund
	t.Run("Ohne Grund", func(t *testing.T) {
		planned := w.plan(t, w.client(t)["id"].(string), w.employee(t, "E2E Team"), "09:00", "10:00")

		res := w.office.send(t, "POST", "/api/v1/visits/"+planned["id"].(string)+"/cancel",
			map[string]any{"status": "cancelled", "reason": " "}, nil)
		if message, _ := res.object(t)["message"].(string); res.status != http.StatusBadRequest || !strings.Contains(message, "Grund") {
			t.Fatalf("cancelling without reason: status %d: %s, want 400 asking for a reason", res.status, res.body)
		}
		stored := w.office.must(t, http.StatusOK, "GET", "/api/v1/visits/"+planned["id"].(string), nil).object(t)
		if stored["status"] != "planned" {
			t.Fatalf("visit status %v, want it still planned", stored["status"])
		}
	})

	// Story: einsatzkorrekturen: Ohne Angabe, wer abgesagt hat
	t.Run("Ohne Angabe, wer abgesagt hat", func(t *testing.T) { pending(t, noCancelledBy) })

	// Story: einsatzkorrekturen: Absagezeitpunkt liegt in der Zukunft
	t.Run("Absagezeitpunkt liegt in der Zukunft", func(t *testing.T) { pending(t, noCancelledBy) })

	// Story: einsatzkorrekturen: Kundin sagt am Einsatztag ab
	t.Run("Kundin sagt am Einsatztag ab", func(t *testing.T) { pending(t, noOutage) })

	// Story: einsatzkorrekturen: Ausfall zählt eine Stunde auch bei kürzerem Einsatz
	t.Run("Ausfall zählt eine Stunde auch bei kürzerem Einsatz", func(t *testing.T) { pending(t, noOutage) })

	// Story: einsatzkorrekturen: Dienst sagt am Einsatztag ab
	t.Run("Dienst sagt am Einsatztag ab", func(t *testing.T) { pending(t, noOutage) })

	// Story: einsatzkorrekturen: Ausfall steht in der Rechnung
	t.Run("Ausfall steht in der Rechnung", func(t *testing.T) { pending(t, noOutage) })

	// Story: einsatzkorrekturen: Kundin sagt am Vortag ab
	t.Run("Kundin sagt am Vortag ab", func(t *testing.T) { pending(t, noOutage) })

	// Story: einsatzkorrekturen: Gestrichener Einsatz bleibt sichtbar
	t.Run("Gestrichener Einsatz bleibt sichtbar", func(t *testing.T) {
		planned := w.plan(t, w.client(t)["id"].(string), w.petra.employeeID, "09:00", "10:00")
		w.publish(t, w.nicole)

		w.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+planned["id"].(string)+"/cancel",
			map[string]any{"status": "cancelled", "reason": e2ePrefix + " Absage"})

		seen := planFind(w.visits(t, w.petra), planned["id"].(string))
		if seen == nil || seen["status"] != "cancelled" {
			t.Fatalf("Petra's visit after the cancellation: %v, want it listed as cancelled", seen)
		}
	})

	// Story: einsatzkorrekturen: Petra erfährt von der Absage
	t.Run("Petra erfährt von der Absage", func(t *testing.T) { pending(t, noNotice) })

	// Story: einsatzkorrekturen: Absage eines Entwurfs
	t.Run("Absage eines Entwurfs", func(t *testing.T) { pending(t, noNotice) })
}
