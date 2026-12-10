//go:build e2e

package e2etest

import "testing"

// Scenarios of openspec/changes/lohn-zulage-und-einsicht: the § 45b allowance apart from the base wage, and wages for the PDL and team leads.
func TestStoriesLohnZulageUndEinsicht(t *testing.T) {
	// Story: lohn-und-befristung: Grundlohn mit Zulage § 45b
	t.Run("Grundlohn mit Zulage § 45b", func(t *testing.T) {
		pending(t, "a wage entry has no allowance yet")
	})

	// Story: lohn-und-befristung: Kraft ohne Zulage
	t.Run("Kraft ohne Zulage", func(t *testing.T) {
		pending(t, "the API returns no total hourly wage yet")
	})

	// Story: lohn-und-befristung: Zulage nur mit Stundenlohn
	t.Run("Zulage nur mit Stundenlohn", func(t *testing.T) {
		pending(t, "a wage entry has no allowance yet")
	})

	// Story: lohn-und-befristung: Bisheriger Stundenlohn bleibt der Gesamtlohn
	t.Run("Bisheriger Stundenlohn bleibt der Gesamtlohn", func(t *testing.T) {
		pending(t, "migration 081 does not exist yet")
	})

	// Story: lohn-und-befristung: Nur Gesamtlohn in der Liste
	t.Run("Nur Gesamtlohn in der Liste", func(t *testing.T) {
		pending(t, "the import does not know the base wage column yet")
	})

	// Story: lohn-und-befristung: Zulage ohne Grundlohn im Import
	t.Run("Zulage ohne Grundlohn im Import", func(t *testing.T) {
		pending(t, "the import has no allowance field yet")
	})

	// Story: lohn-und-befristung: PDL sieht alle Löhne
	t.Run("PDL sieht alle Löhne", func(t *testing.T) {
		pending(t, "the PDL template has no verguetung.lesen yet")
	})

	// Story: lohn-und-befristung: Teamleitung sieht die Löhne ihres Teams
	t.Run("Teamleitung sieht die Löhne ihres Teams", func(t *testing.T) {
		pending(t, "verguetung.lesen has no team scope yet")
	})

	// Story: lohn-und-befristung: Eigene Rolle behält die Einsicht
	t.Run("Eigene Rolle behält die Einsicht", func(t *testing.T) {
		pending(t, "migration 081 does not exist yet")
	})
}
