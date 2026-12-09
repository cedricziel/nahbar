//go:build e2e

package e2etest

import "testing"

// Scenarios of openspec/changes/import-lohn-45b-befristung: wages, fixed-term contracts and the relief amount in master data and import.
func TestStoriesImportLohn45bBefristung(t *testing.T) {
	// Story: lohn-und-befristung: Stundenlohn erfassen
	t.Run("Stundenlohn erfassen", func(t *testing.T) {
		pending(t, "Kein Lohn an Mitarbeitenden (import-lohn-45b-befristung, Task 1.1)")
	})

	// Story: lohn-und-befristung: Lohnerhöhung ab einem Datum
	t.Run("Lohnerhöhung ab einem Datum", func(t *testing.T) {
		pending(t, "Kein Lohn an Mitarbeitenden (import-lohn-45b-befristung, Task 1.1)")
	})

	// Story: lohn-und-befristung: Monatsgehalt statt Stundenlohn
	t.Run("Monatsgehalt statt Stundenlohn", func(t *testing.T) {
		pending(t, "Kein Lohn an Mitarbeitenden (import-lohn-45b-befristung, Task 1.1)")
	})

	// Story: lohn-und-befristung: Lohn ohne Betrag
	t.Run("Lohn ohne Betrag", func(t *testing.T) {
		pending(t, "Kein Lohn an Mitarbeitenden (import-lohn-45b-befristung, Task 1.1)")
	})

	// Story: lohn-und-befristung: Lohn nur für Berechtigte
	t.Run("Lohn nur für Berechtigte", func(t *testing.T) {
		pending(t, "Kein Lohn an Mitarbeitenden (import-lohn-45b-befristung, Task 1.1)")
	})

	// Story: lohn-und-befristung: Befristung erfassen
	t.Run("Befristung erfassen", func(t *testing.T) {
		pending(t, "Keine Befristung an Mitarbeitenden (import-lohn-45b-befristung, Task 1.1)")
	})

	// Story: lohn-und-befristung: Befristung endet bald
	t.Run("Befristung endet bald", func(t *testing.T) {
		pending(t, "Mitarbeiterliste markiert keine Befristung (import-lohn-45b-befristung, Task 3.1)")
	})

	// Story: lohn-und-befristung: Serie über die Befristung hinaus
	t.Run("Serie über die Befristung hinaus", func(t *testing.T) {
		pending(t, "Keine Befristung an Mitarbeitenden (import-lohn-45b-befristung, Task 1.1)")
	})

	// Story: lohn-und-befristung: Befristung vor dem Eintritt
	t.Run("Befristung vor dem Eintritt", func(t *testing.T) {
		pending(t, "Keine Befristung an Mitarbeitenden (import-lohn-45b-befristung, Task 1.1)")
	})

	// Story: lohn-und-befristung: Matthias' Mitarbeiterliste mit Lohn und Befristung
	t.Run("Matthias' Mitarbeiterliste mit Lohn und Befristung", func(t *testing.T) {
		pending(t, "Mitarbeiterimport liest weder Lohn noch Befristung (import-lohn-45b-befristung, Task 2.1)")
	})

	// Story: lohn-und-befristung: Lohn gültig ab im Import
	t.Run("Lohn gültig ab im Import", func(t *testing.T) {
		pending(t, "Mitarbeiterimport liest weder Lohn noch Befristung (import-lohn-45b-befristung, Task 2.1)")
	})

	// Story: lohn-und-befristung: Unlesbarer Lohn im Import
	t.Run("Unlesbarer Lohn im Import", func(t *testing.T) {
		pending(t, "Mitarbeiterimport liest weder Lohn noch Befristung (import-lohn-45b-befristung, Task 2.1)")
	})

	// Story: lohn-und-befristung: Lohnspalten ohne Berechtigung
	t.Run("Lohnspalten ohne Berechtigung", func(t *testing.T) {
		pending(t, "Mitarbeiterimport liest weder Lohn noch Befristung (import-lohn-45b-befristung, Task 2.1)")
	})

	// Story: entlastungsbetrag-nutzung: Anspruch aus dem Pflegegrad
	t.Run("Anspruch aus dem Pflegegrad", func(t *testing.T) {
		pending(t, "Keine Nutzung des Entlastungsbetrags am Kunden (import-lohn-45b-befristung, Task 1.2)")
	})

	// Story: entlastungsbetrag-nutzung: Nutzung erfassen
	t.Run("Nutzung erfassen", func(t *testing.T) {
		pending(t, "Keine Nutzung des Entlastungsbetrags am Kunden (import-lohn-45b-befristung, Task 1.2)")
	})

	// Story: entlastungsbetrag-nutzung: Kunden nach Nutzung filtern
	t.Run("Kunden nach Nutzung filtern", func(t *testing.T) {
		pending(t, "Keine Nutzung des Entlastungsbetrags am Kunden (import-lohn-45b-befristung, Task 1.2)")
	})

	// Story: entlastungsbetrag-nutzung: Entlastungsbetrag importieren
	t.Run("Entlastungsbetrag importieren", func(t *testing.T) {
		pending(t, "Kundenimport liest den Entlastungsbetrag nicht (import-lohn-45b-befristung, Task 2.1)")
	})

	// Story: entlastungsbetrag-nutzung: Unlesbare Nutzung im Import
	t.Run("Unlesbare Nutzung im Import", func(t *testing.T) {
		pending(t, "Kundenimport liest den Entlastungsbetrag nicht (import-lohn-45b-befristung, Task 2.1)")
	})
}
