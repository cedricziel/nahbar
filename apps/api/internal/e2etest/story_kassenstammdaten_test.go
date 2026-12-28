//go:build e2e

package e2etest

import "testing"

func TestStoriesKassenstammdaten(t *testing.T) {
	// Story: kassenstammdaten: Budget nicht gezahlt
	t.Run("Budget nicht gezahlt", func(t *testing.T) {
		pending(t, "Die Budgetwahl beim Kunden fehlt (Change budgetkaskade)")
	})

	// Story: kassenstammdaten: Rechnung an die Stelle des Budgets
	t.Run("Rechnung an die Stelle des Budgets", func(t *testing.T) {
		pending(t, "Rechnungen gehen noch nicht an den Empfänger ihres Budgets (Aufgabe 2.1)")
	})

	// Story: kassenstammdaten: Neue Anschrift ändert alte Rechnungen nicht
	t.Run("Neue Anschrift ändert alte Rechnungen nicht", func(t *testing.T) {
		pending(t, "Rechnungen gehen noch nicht an den Empfänger ihres Budgets (Aufgabe 2.1)")
	})

	// Story: kassenstammdaten: Rückfrage zu einer Rechnung
	t.Run("Rückfrage zu einer Rechnung", func(t *testing.T) {
		pending(t, "Die Rechnung zeigt noch keinen Ansprechpartner der Kasse (Aufgabe 2.2)")
	})
}
