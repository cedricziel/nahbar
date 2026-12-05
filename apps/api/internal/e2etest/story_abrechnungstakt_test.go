//go:build e2e

package e2etest

import "testing"

func TestStoriesAbrechnungstakt(t *testing.T) {
	// Story: abrechnungstakt: Angefangene Viertelstunde wird berechnet
	t.Run("Angefangene Viertelstunde wird berechnet", func(t *testing.T) {
		pending(t, "Abrechnung rechnet minutengenau, der Viertelstundentakt fehlt")
	})

	// Story: abrechnungstakt: Volle Viertelstunde bleibt unverändert
	t.Run("Volle Viertelstunde bleibt unverändert", func(t *testing.T) {
		pending(t, "Abrechnung rechnet minutengenau, der Viertelstundentakt fehlt")
	})

	// Story: abrechnungstakt: Aufrunden je Einsatz
	t.Run("Aufrunden je Einsatz", func(t *testing.T) {
		pending(t, "Abrechnung rundet erst über die Summe aller Einsätze")
	})

	// Story: abrechnungstakt: Ist-Zeit bleibt gespeichert
	t.Run("Ist-Zeit bleibt gespeichert", func(t *testing.T) {
		pending(t, "abgerechnete Minuten fehlen neben der Ist-Zeit")
	})

	// Story: feldapp: Zu langer Einsatz braucht einen Kommentar
	t.Run("Zu langer Einsatz braucht einen Kommentar", func(t *testing.T) {
		pending(t, "Check-out kennt keinen Kommentar zur Abweichung")
	})

	// Story: feldapp: Zu kurzer Einsatz braucht einen Kommentar
	t.Run("Zu kurzer Einsatz braucht einen Kommentar", func(t *testing.T) {
		pending(t, "Check-out kennt keinen Kommentar zur Abweichung")
	})

	// Story: feldapp: Abweichung bis 30 Minuten
	t.Run("Abweichung bis 30 Minuten", func(t *testing.T) {
		pending(t, "Check-out kennt keinen Kommentar zur Abweichung")
	})
}
