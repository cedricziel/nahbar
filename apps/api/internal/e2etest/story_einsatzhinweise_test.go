//go:build e2e

package e2etest

import "testing"

func TestStoriesEinsatzhinweise(t *testing.T) {
	// Story: einsatzhinweise: Kundenhinweis im Einsatz
	t.Run("Kundenhinweis im Einsatz", func(t *testing.T) {
		pending(t, "Kundenhinweise für die Betreuung fehlen; clients.notes erreicht die Feld-App nicht")
	})

	// Story: einsatzhinweise: Teamleitung hinterlegt Hinweis zum Einsatz
	t.Run("Teamleitung hinterlegt Hinweis zum Einsatz", func(t *testing.T) {
		pending(t, "Hinweis je Einsatz und Berechtigung einsaetze.hinweisen fehlen")
	})
}
