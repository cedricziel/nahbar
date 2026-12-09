//go:build e2e

package e2etest

import "testing"

// Scenarios of openspec/changes/doppelbesetzung: a visit or series staffed by two carers at once.
func TestStoriesDoppelbesetzung(t *testing.T) {
	// Story: doppelbesetzung: Bedarf mit zwei Kräften erfassen
	t.Run("Bedarf mit zwei Kräften erfassen", func(t *testing.T) {
		pending(t, "Bedarf und Deckung kennen keine zwei Kräfte (doppelbesetzung, Task 1.1)")
	})

	// Story: doppelbesetzung: Serie mit zwei Kräften anlegen
	t.Run("Serie mit zwei Kräften anlegen", func(t *testing.T) {
		pending(t, "Serien haben genau eine Kraft (doppelbesetzung, Task 2.1)")
	})

	// Story: doppelbesetzung: Zweimal dieselbe Kraft
	t.Run("Zweimal dieselbe Kraft", func(t *testing.T) {
		pending(t, "Serien haben genau eine Kraft (doppelbesetzung, Task 2.1)")
	})

	// Story: doppelbesetzung: Konfliktprüfung je Kraft
	t.Run("Konfliktprüfung je Kraft", func(t *testing.T) {
		pending(t, "Serien haben genau eine Kraft (doppelbesetzung, Task 2.1)")
	})

	// Story: doppelbesetzung: Gemeinsame Angaben ändern
	t.Run("Gemeinsame Angaben ändern", func(t *testing.T) {
		pending(t, "Serien haben genau eine Kraft (doppelbesetzung, Task 2.1)")
	})

	// Story: doppelbesetzung: Kraft einer Doppelbesetzung tauschen
	t.Run("Kraft einer Doppelbesetzung tauschen", func(t *testing.T) {
		pending(t, "Serien haben genau eine Kraft (doppelbesetzung, Task 2.1)")
	})

	// Story: doppelbesetzung: Zweite Kraft fehlt
	t.Run("Zweite Kraft fehlt", func(t *testing.T) {
		pending(t, "Serien haben genau eine Kraft (doppelbesetzung, Task 2.1)")
	})

	// Story: doppelbesetzung: Arbeitszeit beider Kräfte
	t.Run("Arbeitszeit beider Kräfte", func(t *testing.T) {
		pending(t, "Serien haben genau eine Kraft (doppelbesetzung, Task 2.1)")
	})

	// Story: doppelbesetzung: Doppelbesetzung im Dienstplan
	t.Run("Doppelbesetzung im Dienstplan", func(t *testing.T) {
		pending(t, "Dienstplan zeigt keine Doppelbesetzung (doppelbesetzung, Task 5.1)")
	})

	// Story: doppelbesetzung: Doppelbesetzten Bedarf einplanen
	t.Run("Doppelbesetzten Bedarf einplanen", func(t *testing.T) {
		pending(t, "Bedarf einplanen kennt keine zweite Kraft (doppelbesetzung, Task 2.2)")
	})

	// Story: doppelbesetzung: Doppelbesetzter Bedarf mit nur einer Kraft
	t.Run("Doppelbesetzter Bedarf mit nur einer Kraft", func(t *testing.T) {
		pending(t, "Bedarf und Deckung kennen keine zwei Kräfte (doppelbesetzung, Task 1.1)")
	})

	// Story: doppelbesetzung: Doppelbesetzung zählt einmal
	t.Run("Doppelbesetzung zählt einmal", func(t *testing.T) {
		pending(t, "Bedarf und Deckung kennen keine zwei Kräfte (doppelbesetzung, Task 1.1)")
	})

	// Story: doppelbesetzung: Zweite Kraft für einen einzelnen Einsatz
	t.Run("Zweite Kraft für einen einzelnen Einsatz", func(t *testing.T) {
		pending(t, "Einsätze haben genau eine Kraft (doppelbesetzung, Task 3.1)")
	})

	// Story: doppelbesetzung: Vertretung für eine Kraft
	t.Run("Vertretung für eine Kraft", func(t *testing.T) {
		pending(t, "Einsätze haben genau eine Kraft (doppelbesetzung, Task 3.1)")
	})

	// Story: doppelbesetzung: Doppelbesetzten Einsatz verschieben
	t.Run("Doppelbesetzten Einsatz verschieben", func(t *testing.T) {
		pending(t, "Einsätze haben genau eine Kraft (doppelbesetzung, Task 3.1)")
	})

	// Story: doppelbesetzung: Doppelbesetzten Einsatz absagen
	t.Run("Doppelbesetzten Einsatz absagen", func(t *testing.T) {
		pending(t, "Einsätze haben genau eine Kraft (doppelbesetzung, Task 3.1)")
	})

	// Story: doppelbesetzung: Kollegin in der Feld-App
	t.Run("Kollegin in der Feld-App", func(t *testing.T) {
		pending(t, "Feld-App zeigt keine Kollegin (doppelbesetzung, Task 5.2)")
	})

	// Story: doppelbesetzung: Jede Kraft checkt selbst ein
	t.Run("Jede Kraft checkt selbst ein", func(t *testing.T) {
		pending(t, "Einsätze haben genau eine Kraft (doppelbesetzung, Task 3.1)")
	})

	// Story: doppelbesetzung: Doppelte Zeit auf der Rechnung
	t.Run("Doppelte Zeit auf der Rechnung", func(t *testing.T) {
		pending(t, "Abrechnung kennt keine Doppelbesetzung (doppelbesetzung, Task 4.1)")
	})

	// Story: doppelbesetzung: Leistungsnachweis mit zwei Kräften
	t.Run("Leistungsnachweis mit zwei Kräften", func(t *testing.T) {
		pending(t, "Abrechnung kennt keine Doppelbesetzung (doppelbesetzung, Task 4.1)")
	})

	// Story: doppelbesetzung: Fahrten beider Kräfte
	t.Run("Fahrten beider Kräfte", func(t *testing.T) {
		pending(t, "Abrechnung kennt keine Doppelbesetzung (doppelbesetzung, Task 4.1)")
	})
}
