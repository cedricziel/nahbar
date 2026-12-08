//go:build e2e

package e2etest

import "testing"

// Scenarios of openspec/changes/betreuungsbedarf: series that run every other week.
func TestStoriesVierzehntaegigeSerien(t *testing.T) {
	// Story: vierzehntaegige-serien: 14-tägige Serie anlegen
	t.Run("14-tägige Serie anlegen", func(t *testing.T) {
		pending(t, "Serien kennen nur den wöchentlichen Rhythmus (betreuungsbedarf, Task 1.2)")
	})

	// Story: vierzehntaegige-serien: Startwoche bestimmt die Wochen
	t.Run("Startwoche bestimmt die Wochen", func(t *testing.T) {
		pending(t, "Serien kennen nur den wöchentlichen Rhythmus (betreuungsbedarf, Task 1.2)")
	})

	// Story: vierzehntaegige-serien: Wochenansicht in der freien Woche
	t.Run("Wochenansicht in der freien Woche", func(t *testing.T) {
		pending(t, "Serien kennen nur den wöchentlichen Rhythmus (betreuungsbedarf, Task 1.2)")
	})

	// Story: vierzehntaegige-serien: Bestehende Serien bleiben wöchentlich
	t.Run("Bestehende Serien bleiben wöchentlich", func(t *testing.T) {
		pending(t, "Serien kennen nur den wöchentlichen Rhythmus (betreuungsbedarf, Task 1.2)")
	})

	// Story: vierzehntaegige-serien: Serie ab einem Datum ändern
	t.Run("Serie ab einem Datum ändern", func(t *testing.T) {
		pending(t, "Serien kennen nur den wöchentlichen Rhythmus (betreuungsbedarf, Task 1.2)")
	})

	// Story: vierzehntaegige-serien: Von wöchentlich auf 14-tägig umstellen
	t.Run("Von wöchentlich auf 14-tägig umstellen", func(t *testing.T) {
		pending(t, "Serien kennen nur den wöchentlichen Rhythmus (betreuungsbedarf, Task 1.2)")
	})

	// Story: vierzehntaegige-serien: Abwechselnde Serien ohne Doppelbelegung
	t.Run("Abwechselnde Serien ohne Doppelbelegung", func(t *testing.T) {
		pending(t, "Konfliktprüfung kennt keine 14-tägigen Serien (betreuungsbedarf, Task 1.3)")
	})

	// Story: vierzehntaegige-serien: Doppelbelegung in derselben Woche
	t.Run("Doppelbelegung in derselben Woche", func(t *testing.T) {
		pending(t, "Konfliktprüfung kennt keine 14-tägigen Serien (betreuungsbedarf, Task 1.3)")
	})

	// Story: vierzehntaegige-serien: Urlaub in der freien Woche
	t.Run("Urlaub in der freien Woche", func(t *testing.T) {
		pending(t, "Konfliktprüfung kennt keine 14-tägigen Serien (betreuungsbedarf, Task 1.3)")
	})

	// Story: vierzehntaegige-serien: Plan mit 14-tägiger Serie veröffentlichen
	t.Run("Plan mit 14-tägiger Serie veröffentlichen", func(t *testing.T) {
		pending(t, "Konfliktprüfung kennt keine 14-tägigen Serien (betreuungsbedarf, Task 1.3)")
	})

	// Story: vierzehntaegige-serien: Vertretung für einen 14-tägigen Besuch
	t.Run("Vertretung für einen 14-tägigen Besuch", func(t *testing.T) {
		pending(t, "Konfliktprüfung kennt keine 14-tägigen Serien (betreuungsbedarf, Task 1.3)")
	})
}

// Scenarios of openspec/changes/betreuungsbedarf: the care demand on the client,
// its import from testdata/matthias/matthias-testdaten-besuchsrhythmus.xlsx,
// the open demand in planning and turning it into series.
func TestStoriesBetreuungsbedarf(t *testing.T) {
	// Story: betreuungsbedarf: Bedarf erfassen
	t.Run("Bedarf erfassen", func(t *testing.T) {
		pending(t, "Kunden haben noch keinen Betreuungsbedarf (betreuungsbedarf, Task 3.1)")
	})

	// Story: betreuungsbedarf: Bedarf ändern und entfernen
	t.Run("Bedarf ändern und entfernen", func(t *testing.T) {
		pending(t, "Kunden haben noch keinen Betreuungsbedarf (betreuungsbedarf, Task 3.1)")
	})

	// Story: betreuungsbedarf: Unplausible Dauer
	t.Run("Unplausible Dauer", func(t *testing.T) {
		pending(t, "Kunden haben noch keinen Betreuungsbedarf (betreuungsbedarf, Task 3.1)")
	})

	// Story: betreuungsbedarf: Unzulässiger Rhythmus
	t.Run("Unzulässiger Rhythmus", func(t *testing.T) {
		pending(t, "Kunden haben noch keinen Betreuungsbedarf (betreuungsbedarf, Task 3.1)")
	})

	// Story: betreuungsbedarf: Kunde ohne Bedarf
	t.Run("Kunde ohne Bedarf", func(t *testing.T) {
		pending(t, "Kunden haben noch keinen Betreuungsbedarf (betreuungsbedarf, Task 3.1)")
	})

	// Story: betreuungsbedarf: Matthias' Kundenliste mit Bedarf
	t.Run("Matthias' Kundenliste mit Bedarf", func(t *testing.T) {
		pending(t, "der Kundenimport kennt Besuchsrhythmus und Dauer noch nicht (betreuungsbedarf, Task 4.2)")
	})

	// Story: betreuungsbedarf: Schreibweisen des Rhythmus
	t.Run("Schreibweisen des Rhythmus", func(t *testing.T) {
		pending(t, "der Kundenimport kennt Besuchsrhythmus und Dauer noch nicht (betreuungsbedarf, Task 4.2)")
	})

	// Story: betreuungsbedarf: Unbekannter Rhythmus
	t.Run("Unbekannter Rhythmus", func(t *testing.T) {
		pending(t, "der Kundenimport kennt Besuchsrhythmus und Dauer noch nicht (betreuungsbedarf, Task 4.2)")
	})

	// Story: betreuungsbedarf: Unplausible Dauer im Import
	t.Run("Unplausible Dauer im Import", func(t *testing.T) {
		pending(t, "der Kundenimport kennt Besuchsrhythmus und Dauer noch nicht (betreuungsbedarf, Task 4.2)")
	})

	// Story: betreuungsbedarf: Fehlende Angaben im Import
	t.Run("Fehlende Angaben im Import", func(t *testing.T) {
		pending(t, "der Kundenimport kennt Besuchsrhythmus und Dauer noch nicht (betreuungsbedarf, Task 4.2)")
	})

	// Story: betreuungsbedarf: Ungeplanter Kunde erscheint
	t.Run("Ungeplanter Kunde erscheint", func(t *testing.T) {
		pending(t, "die Liste des offenen Bedarfs fehlt (betreuungsbedarf, Task 6.1)")
	})

	// Story: betreuungsbedarf: 14-tägiger Bedarf zählt halb
	t.Run("14-tägiger Bedarf zählt halb", func(t *testing.T) {
		pending(t, "die Liste des offenen Bedarfs fehlt (betreuungsbedarf, Task 6.1)")
	})

	// Story: betreuungsbedarf: Teilweise gedeckter Bedarf
	t.Run("Teilweise gedeckter Bedarf", func(t *testing.T) {
		pending(t, "die Liste des offenen Bedarfs fehlt (betreuungsbedarf, Task 6.1)")
	})

	// Story: betreuungsbedarf: Zu kurze Serie
	t.Run("Zu kurze Serie", func(t *testing.T) {
		pending(t, "die Liste des offenen Bedarfs fehlt (betreuungsbedarf, Task 6.1)")
	})

	// Story: betreuungsbedarf: Liste aktualisiert sich
	t.Run("Liste aktualisiert sich", func(t *testing.T) {
		pending(t, "die Liste des offenen Bedarfs fehlt (betreuungsbedarf, Task 6.1)")
	})

	// Story: betreuungsbedarf: Bedarf ohne Dauer
	t.Run("Bedarf ohne Dauer", func(t *testing.T) {
		pending(t, "die Liste des offenen Bedarfs fehlt (betreuungsbedarf, Task 6.1)")
	})

	// Story: betreuungsbedarf: Inaktive Kunden fehlen
	t.Run("Inaktive Kunden fehlen", func(t *testing.T) {
		pending(t, "die Liste des offenen Bedarfs fehlt (betreuungsbedarf, Task 6.1)")
	})

	// Story: betreuungsbedarf: Zwei Wochentage einplanen
	t.Run("Zwei Wochentage einplanen", func(t *testing.T) {
		pending(t, "Bedarf lässt sich noch nicht in Serien einplanen (betreuungsbedarf, Task 7.1)")
	})

	// Story: betreuungsbedarf: 14-tägigen Bedarf einplanen
	t.Run("14-tägigen Bedarf einplanen", func(t *testing.T) {
		pending(t, "Bedarf lässt sich noch nicht in Serien einplanen (betreuungsbedarf, Task 7.1)")
	})

	// Story: betreuungsbedarf: Vorschläge für die Betreuungskraft
	t.Run("Vorschläge für die Betreuungskraft", func(t *testing.T) {
		pending(t, "Bedarf lässt sich noch nicht in Serien einplanen (betreuungsbedarf, Task 7.1)")
	})

	// Story: betreuungsbedarf: Konflikt verhindert alle Serien
	t.Run("Konflikt verhindert alle Serien", func(t *testing.T) {
		pending(t, "Bedarf lässt sich noch nicht in Serien einplanen (betreuungsbedarf, Task 7.1)")
	})

	// Story: betreuungsbedarf: Mehr Wochentage als Bedarf
	t.Run("Mehr Wochentage als Bedarf", func(t *testing.T) {
		pending(t, "Bedarf lässt sich noch nicht in Serien einplanen (betreuungsbedarf, Task 7.1)")
	})

	// Story: betreuungsbedarf: Bedarf auf zwei Betreuungskräfte verteilen
	t.Run("Bedarf auf zwei Betreuungskräfte verteilen", func(t *testing.T) {
		pending(t, "Bedarf lässt sich noch nicht in Serien einplanen (betreuungsbedarf, Task 7.1)")
	})

	// Story: betreuungsbedarf: Teamleitung pflegt den Bedarf
	t.Run("Teamleitung pflegt den Bedarf", func(t *testing.T) {
		pending(t, "Kunden haben noch keinen Betreuungsbedarf (betreuungsbedarf, Task 3.1)")
	})

	// Story: betreuungsbedarf: Betreuungskraft ohne Zugriff
	t.Run("Betreuungskraft ohne Zugriff", func(t *testing.T) {
		pending(t, "Kunden haben noch keinen Betreuungsbedarf (betreuungsbedarf, Task 3.1)")
	})

	// Story: betreuungsbedarf: Kundin sieht ihren Bedarf
	t.Run("Kundin sieht ihren Bedarf", func(t *testing.T) {
		pending(t, "Kunden haben noch keinen Betreuungsbedarf (betreuungsbedarf, Task 3.1)")
	})

	// Story: betreuungsbedarf: Teamleitung plant nur ihr Team ein
	t.Run("Teamleitung plant nur ihr Team ein", func(t *testing.T) {
		pending(t, "Bedarf lässt sich noch nicht in Serien einplanen (betreuungsbedarf, Task 7.1)")
	})
}
