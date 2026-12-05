//go:build e2e

package e2etest

import "testing"

func TestStoriesKundenabwesenheiten(t *testing.T) {
	const noAbsences = "Kundenabwesenheiten (Change kundenabwesenheiten) fehlen"

	// Story: kundenabwesenheiten: Frau Meier ist im Krankenhaus
	t.Run("Frau Meier ist im Krankenhaus", func(t *testing.T) { pending(t, noAbsences) })

	// Story: kundenabwesenheiten: Einsätze werden ausgesetzt
	t.Run("Einsätze werden ausgesetzt", func(t *testing.T) { pending(t, noAbsences) })

	// Story: kundenabwesenheiten: Ausgesetzte Einsätze werden nicht abgerechnet
	t.Run("Ausgesetzte Einsätze werden nicht abgerechnet", func(t *testing.T) { pending(t, noAbsences) })

	// Story: kundenabwesenheiten: Serie läuft in die Abwesenheit hinein
	t.Run("Serie läuft in die Abwesenheit hinein", func(t *testing.T) { pending(t, noAbsences) })

	// Story: kundenabwesenheiten: Petra erfährt von den ausgesetzten Einsätzen
	t.Run("Petra erfährt von den ausgesetzten Einsätzen", func(t *testing.T) { pending(t, noAbsences) })
}
