//go:build e2e

package e2etest

import "testing"

func TestStoriesArbeitszeit(t *testing.T) {
	// Story: arbeitszeit: Arbeitstag mit einem Tipp starten
	t.Run("Arbeitstag mit einem Tipp starten", func(t *testing.T) {
		pending(t, "Arbeitstag und Route /work-days fehlen")
	})

	// Story: arbeitszeit: Startort Zuhause
	t.Run("Startort Zuhause", func(t *testing.T) {
		pending(t, "Arbeitstag mit Startort fehlt")
	})

	// Story: arbeitszeit: Startort Büro
	t.Run("Startort Büro", func(t *testing.T) {
		pending(t, "Arbeitstag mit Startort fehlt")
	})

	// Story: arbeitszeit: Fahrt zum nächsten Kunden zählt als Arbeitszeit
	t.Run("Fahrt zum nächsten Kunden zählt als Arbeitszeit", func(t *testing.T) {
		pending(t, "Arbeitstag und Arbeitszeit zwischen Einsätzen fehlen")
	})

	// Story: arbeitszeit: Vergessenen Start nachtragen
	t.Run("Vergessenen Start nachtragen", func(t *testing.T) {
		pending(t, "Nachtrag eines Arbeitstags fehlt")
	})

	// Story: arbeitszeit: Nachtrag ist für die Teamleitung markiert
	t.Run("Nachtrag ist für die Teamleitung markiert", func(t *testing.T) {
		pending(t, "Kennzeichen nachgetragen und Liste der Arbeitstage fehlen")
	})

	// Story: arbeitszeit: Teamleitung korrigiert Arbeitszeit
	t.Run("Teamleitung korrigiert Arbeitszeit", func(t *testing.T) {
		pending(t, "Korrektur von Arbeitstagen und Berechtigung arbeitszeit.korrigieren fehlen")
	})

	// Story: arbeitszeit: Korrektur im Audit-Protokoll
	t.Run("Korrektur im Audit-Protokoll", func(t *testing.T) {
		pending(t, "Korrektur von Arbeitstagen fehlt")
	})
}
