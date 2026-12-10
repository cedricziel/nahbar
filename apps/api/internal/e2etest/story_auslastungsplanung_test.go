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

	// Story: auslastungsplanung: Wöchentlich in Woche A und B
	t.Run("Wöchentlich in Woche A und B", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: 14-tägig in der gewählten Woche
	t.Run("14-tägig in der gewählten Woche", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Wöchentlicher Bedarf nur in einer Woche
	t.Run("Wöchentlicher Bedarf nur in einer Woche", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Überschneidung verhindert das Anlegen
	t.Run("Überschneidung verhindert das Anlegen", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Ausgeschlossene Kraft
	t.Run("Ausgeschlossene Kraft", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Befristung und Abwesenheit
	t.Run("Befristung und Abwesenheit", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Ab einem Datum zu einer anderen Kraft
	t.Run("Ab einem Datum zu einer anderen Kraft", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: 14-tägig in die andere Woche
	t.Run("14-tägig in die andere Woche", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Datum in der Vergangenheit
	t.Run("Datum in der Vergangenheit", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Vorschläge mit Gründen
	t.Run("Vorschläge mit Gründen", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Weg unbekannt
	t.Run("Weg unbekannt", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Ausgeschlossen, nicht verfügbar oder belegt
	t.Run("Ausgeschlossen, nicht verfügbar oder belegt", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Stammkraft zuerst
	t.Run("Stammkraft zuerst", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Über dem Soll nachrangig
	t.Run("Über dem Soll nachrangig", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Teamleitung bekommt ihr Team vorgeschlagen
	t.Run("Teamleitung bekommt ihr Team vorgeschlagen", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Antwortzeit bei voller Tafel
	t.Run("Antwortzeit bei voller Tafel", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Betreuungskraft ohne Zugriff
	t.Run("Betreuungskraft ohne Zugriff", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Teamleitung plant nur ihr Team
	t.Run("Teamleitung plant nur ihr Team", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

	// Story: auslastungsplanung: Matthias plant alle Teams
	t.Run("Matthias plant alle Teams", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})
}
