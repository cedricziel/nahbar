//go:build e2e

package e2etest

import "testing"

// Scenarios of openspec/changes/vollzeit-und-fuehrungszeugnis: full time at 39.5 hours and the police certificate as a file.
func TestStoriesVollzeitUndFuehrungszeugnis(t *testing.T) {
	// Story: mitarbeiter-erfassung: Vollzeit ab 39,5 Stunden
	t.Run("Vollzeit ab 39,5 Stunden", func(t *testing.T) {
		pending(t, "default full-time hours are still 40")
	})

	// Story: mitarbeiter-erfassung: Frühere Vorgabe 40 wird 39,5
	t.Run("Frühere Vorgabe 40 wird 39,5", func(t *testing.T) {
		pending(t, "migration 080 does not exist yet")
	})

	// Story: mitarbeiter-dokumente: Führungszeugnis als Datei ablegen
	t.Run("Führungszeugnis als Datei ablegen", func(t *testing.T) {
		pending(t, "the police certificate is still suggested as seen only")
	})

	// Story: mitarbeiter-dokumente: Führungszeugnis ohne Datei
	t.Run("Führungszeugnis ohne Datei", func(t *testing.T) {
		pending(t, "a police certificate without a file is still accepted")
	})

	// Story: mitarbeiter-dokumente: Frühere Einsicht bleibt sichtbar
	t.Run("Frühere Einsicht bleibt sichtbar", func(t *testing.T) {
		pending(t, "the API does not mark earlier seen-only entries yet")
	})
}
