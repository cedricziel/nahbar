//go:build e2e

package e2etest

import "testing"

// Scenarios of openspec/changes/auslastungsplanung: the planning board with
// week A and B per carer, open demand as cards, series by drag and drop and
// suggestions by time and distance.
func TestStoriesAuslastungsplanung(t *testing.T) {
	// Story: auslastungsplanung: Tour eines Tages
	t.Run("Tour eines Tages", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Abwesend und nicht verfügbar
	t.Run("Abwesend und nicht verfügbar", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Plus- und Minusstunden über zwei Wochen
	t.Run("Plus- und Minusstunden über zwei Wochen", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Wochenendbesuche zählen mit
	t.Run("Wochenendbesuche zählen mit", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Verfügbarkeit erfassen
	t.Run("Verfügbarkeit erfassen", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Höchststunden unter den Wochenstunden
	t.Run("Höchststunden unter den Wochenstunden", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Über Höchststunden
	t.Run("Über Höchststunden", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Karte eines offenen Bedarfseinsatzes
	t.Run("Karte eines offenen Bedarfseinsatzes", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Täglicher Bedarf wird nicht gezogen
	t.Run("Täglicher Bedarf wird nicht gezogen", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})
}
