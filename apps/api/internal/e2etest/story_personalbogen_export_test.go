//go:build e2e

package e2etest

import "testing"

// Scenarios of openspec/changes/personalbogen-export: the personnel sheet for the tax adviser, as PDF per employee and as CSV for a selection.
func TestStoriesPersonalbogenExport(t *testing.T) {
	// Story: personalbogen-export: Petras Personalbogen
	t.Run("Petras Personalbogen", func(t *testing.T) {
		pending(t, "there is no personnel sheet export yet")
	})

	// Story: personalbogen-export: Minijob-Angaben im Personalbogen
	t.Run("Minijob-Angaben im Personalbogen", func(t *testing.T) {
		pending(t, "there is no personnel sheet export yet")
	})

	// Story: personalbogen-export: Team A für die Steuerberatung
	t.Run("Team A für die Steuerberatung", func(t *testing.T) {
		pending(t, "there is no personnel sheet CSV yet")
	})

	// Story: personalbogen-export: PDL und Teamleitung ohne Export
	t.Run("PDL und Teamleitung ohne Export", func(t *testing.T) {
		pending(t, "there is no personalbogen.exportieren permission yet")
	})

	// Story: personalbogen-export: Export nachvollziehen
	t.Run("Export nachvollziehen", func(t *testing.T) {
		pending(t, "there is no personnel sheet export yet")
	})

	// Story: personalbogen-export: Abgelehnter Versuch im Protokoll
	t.Run("Abgelehnter Versuch im Protokoll", func(t *testing.T) {
		pending(t, "there is no personnel sheet export yet")
	})
}
