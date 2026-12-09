//go:build e2e

package e2etest

import "testing"

// Scenarios of openspec/changes/teamuebergreifende-einsicht: the team lead reads all teams and changes only their own.
func TestStoriesTeamuebergreifendeEinsicht(t *testing.T) {
	// Story: teamuebergreifende-einsicht: Dienstplan eines anderen Teams ansehen
	t.Run("Dienstplan eines anderen Teams ansehen", func(t *testing.T) {
		pending(t, "Teamleitung liest nur ihr Team (teamuebergreifende-einsicht, Task 1.1)")
	})

	// Story: teamuebergreifende-einsicht: Einsatz eines anderen Teams öffnen
	t.Run("Einsatz eines anderen Teams öffnen", func(t *testing.T) {
		pending(t, "Teamleitung liest nur ihr Team (teamuebergreifende-einsicht, Task 1.1)")
	})

	// Story: teamuebergreifende-einsicht: Urlaubskalender aller Teams
	t.Run("Urlaubskalender aller Teams", func(t *testing.T) {
		pending(t, "Teamleitung liest nur ihr Team (teamuebergreifende-einsicht, Task 1.1)")
	})

	// Story: teamuebergreifende-einsicht: Mitarbeitende und Kunden aller Teams
	t.Run("Mitarbeitende und Kunden aller Teams", func(t *testing.T) {
		pending(t, "Teamleitung liest nur ihr Team (teamuebergreifende-einsicht, Task 1.1)")
	})

	// Story: teamuebergreifende-einsicht: Offener Bedarf aller Teams
	t.Run("Offener Bedarf aller Teams", func(t *testing.T) {
		pending(t, "Teamleitung liest nur ihr Team (teamuebergreifende-einsicht, Task 1.1)")
	})

	// Story: teamuebergreifende-einsicht: Übersicht und Auslastung eines anderen Teams
	t.Run("Übersicht und Auslastung eines anderen Teams", func(t *testing.T) {
		pending(t, "Teamleitung liest nur ihr Team (teamuebergreifende-einsicht, Task 1.1)")
	})

	// Story: teamuebergreifende-einsicht: Eigenes Team ist vorausgewählt
	t.Run("Eigenes Team ist vorausgewählt", func(t *testing.T) {
		pending(t, "Teamfilter ohne Vorgabe (teamuebergreifende-einsicht, Task 3.1)")
	})

	// Story: teamuebergreifende-einsicht: Fremde Serie nur lesen
	t.Run("Fremde Serie nur lesen", func(t *testing.T) {
		pending(t, "Regressionstests fehlen (teamuebergreifende-einsicht, Task 2.1)")
	})

	// Story: teamuebergreifende-einsicht: Keine Vertretung in einem anderen Team
	t.Run("Keine Vertretung in einem anderen Team", func(t *testing.T) {
		pending(t, "Regressionstests fehlen (teamuebergreifende-einsicht, Task 2.1)")
	})

	// Story: teamuebergreifende-einsicht: Fremden Urlaubsantrag sehen, nicht freigeben
	t.Run("Fremden Urlaubsantrag sehen, nicht freigeben", func(t *testing.T) {
		pending(t, "Regressionstests fehlen (teamuebergreifende-einsicht, Task 2.1)")
	})

	// Story: teamuebergreifende-einsicht: Fahrten bleiben im eigenen Team
	t.Run("Fahrten bleiben im eigenen Team", func(t *testing.T) {
		pending(t, "Teamleitung liest nur ihr Team (teamuebergreifende-einsicht, Task 1.1)")
	})

	// Story: teamuebergreifende-einsicht: Anhänge fremder Einsätze bleiben verborgen
	t.Run("Anhänge fremder Einsätze bleiben verborgen", func(t *testing.T) {
		pending(t, "Teamleitung liest nur ihr Team (teamuebergreifende-einsicht, Task 1.1)")
	})

	// Story: teamuebergreifende-einsicht: PDL sieht und plant alle Teams
	t.Run("PDL sieht und plant alle Teams", func(t *testing.T) {
		pending(t, "Teamleitung liest nur ihr Team (teamuebergreifende-einsicht, Task 1.1)")
	})

	// Story: teamuebergreifende-einsicht: Betreuungskraft sieht nur Eigenes
	t.Run("Betreuungskraft sieht nur Eigenes", func(t *testing.T) {
		pending(t, "Teamleitung liest nur ihr Team (teamuebergreifende-einsicht, Task 1.1)")
	})

	// Story: assistent: Teamleitung fragt nach einem anderen Team
	t.Run("Teamleitung fragt nach einem anderen Team", func(t *testing.T) {
		pending(t, "Teamleitung liest nur ihr Team (teamuebergreifende-einsicht, Task 1.1)")
	})
}
