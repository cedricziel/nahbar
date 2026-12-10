//go:build e2e

package e2etest

import "testing"

const besonderheitPending = "change einsatz-besonderheit is specified, not built"

func TestStoriesEinsatzBesonderheit(t *testing.T) {
	// Story: einsatz-besonderheit: Arztfahrt beim Check-out
	t.Run("Arztfahrt beim Check-out", func(t *testing.T) { pending(t, besonderheitPending) })

	// Story: einsatz-besonderheit: Besonderheit während des Einsatzes
	t.Run("Besonderheit während des Einsatzes", func(t *testing.T) { pending(t, besonderheitPending) })

	// Story: einsatz-besonderheit: Nachtrag nach dem Check-out
	t.Run("Nachtrag nach dem Check-out", func(t *testing.T) { pending(t, besonderheitPending) })

	// Story: einsatz-besonderheit: Nach der Prüfung gesperrt
	t.Run("Nach der Prüfung gesperrt", func(t *testing.T) { pending(t, besonderheitPending) })

	// Story: einsatz-besonderheit: Vor dem Start nicht möglich
	t.Run("Vor dem Start nicht möglich", func(t *testing.T) { pending(t, besonderheitPending) })

	// Story: einsatz-besonderheit: Zu lange Besonderheit
	t.Run("Zu lange Besonderheit", func(t *testing.T) { pending(t, besonderheitPending) })

	// Story: einsatz-besonderheit: Büro schreibt keine Besonderheit der Betreuungskraft
	t.Run("Büro schreibt keine Besonderheit der Betreuungskraft", func(t *testing.T) { pending(t, besonderheitPending) })

	// Story: einsatz-besonderheit: Besonderheit vom Büro ergänzen
	t.Run("Besonderheit vom Büro ergänzen", func(t *testing.T) { pending(t, besonderheitPending) })

	// Story: einsatz-besonderheit: Nicole sieht beide Besonderheiten
	t.Run("Nicole sieht beide Besonderheiten", func(t *testing.T) { pending(t, besonderheitPending) })

	// Story: einsatz-besonderheit: Teamleitung eines anderen Teams
	t.Run("Teamleitung eines anderen Teams", func(t *testing.T) { pending(t, besonderheitPending) })

	// Story: einsatz-besonderheit: Kollegin sieht keine Besonderheit
	t.Run("Kollegin sieht keine Besonderheit", func(t *testing.T) { pending(t, besonderheitPending) })

	// Story: einsatz-besonderheit: Kundin sieht keine Besonderheit
	t.Run("Kundin sieht keine Besonderheit", func(t *testing.T) { pending(t, besonderheitPending) })

	// Journey: Petra checks out with "Arztfahrt", and Nicole finds it with
	// Petra's name in the day review of that day.
	// Story: einsatz-besonderheit: Arztfahrt in der Tagesprüfung
	t.Run("Arztfahrt in der Tagesprüfung", func(t *testing.T) { pending(t, besonderheitPending) })

	// Story: einsatz-besonderheit: Löschung mit der Betreuungsdokumentation
	t.Run("Löschung mit der Betreuungsdokumentation", func(t *testing.T) { pending(t, besonderheitPending) })
}
