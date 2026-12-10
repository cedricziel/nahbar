//go:build e2e

package e2etest

import "testing"

// Scenarios of openspec/changes/befristung-entscheidung: the decision four months before a fixed-term contract ends.
func TestStoriesBefristungEntscheidung(t *testing.T) {
	// Story: lohn-und-befristung: Frage vier Monate vorher
	t.Run("Frage vier Monate vorher", func(t *testing.T) {
		pending(t, "there are no open contract decisions yet")
	})

	// Story: lohn-und-befristung: Hinweis nur einmal
	t.Run("Hinweis nur einmal", func(t *testing.T) {
		pending(t, "there is no contract decision notice yet")
	})

	// Story: lohn-und-befristung: Teamleitung bekommt keine Frage
	t.Run("Teamleitung bekommt keine Frage", func(t *testing.T) {
		pending(t, "there are no open contract decisions yet")
	})

	// Story: lohn-und-befristung: Austritt vor dem Vertragsende
	t.Run("Austritt vor dem Vertragsende", func(t *testing.T) {
		pending(t, "there are no open contract decisions yet")
	})

	// Story: lohn-und-befristung: Übernehmen
	t.Run("Übernehmen", func(t *testing.T) {
		pending(t, "a contract decision cannot be recorded yet")
	})

	// Story: lohn-und-befristung: Verlängern
	t.Run("Verlängern", func(t *testing.T) {
		pending(t, "a contract decision cannot be recorded yet")
	})

	// Story: lohn-und-befristung: Verlängern ohne späteres Ende
	t.Run("Verlängern ohne späteres Ende", func(t *testing.T) {
		pending(t, "a contract decision cannot be recorded yet")
	})

	// Story: lohn-und-befristung: Auslaufen lassen
	t.Run("Auslaufen lassen", func(t *testing.T) {
		pending(t, "a contract decision cannot be recorded yet")
	})

	// Story: lohn-und-befristung: Entscheiden ohne Recht
	t.Run("Entscheiden ohne Recht", func(t *testing.T) {
		pending(t, "a contract decision cannot be recorded yet")
	})
}
