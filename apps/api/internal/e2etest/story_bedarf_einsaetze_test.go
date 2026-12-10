//go:build e2e

package e2etest

import "testing"

// Scenarios of openspec/changes/bedarf-einsaetze: a care demand of up to four
// slots ("Einsatz 1–4"), coverage per slot and planning from a slot.
func TestStoriesBedarfEinsaetze(t *testing.T) {
	// Story: betreuungsbedarf: Morgens und abends erfassen
	t.Run("Morgens und abends erfassen", func(t *testing.T) {
		pending(t, "care demand slots do not exist yet")
	})

	// Story: betreuungsbedarf: Höchstens vier Einsätze
	t.Run("Höchstens vier Einsätze", func(t *testing.T) {
		pending(t, "care demand slots do not exist yet")
	})

	// Story: betreuungsbedarf: Unzulässige Zeit, Bezeichnung oder Stammkraft
	t.Run("Unzulässige Zeit, Bezeichnung oder Stammkraft", func(t *testing.T) {
		pending(t, "care demand slots do not exist yet")
	})

	// Story: betreuungsbedarf: Einsatz entfernen
	t.Run("Einsatz entfernen", func(t *testing.T) {
		pending(t, "care demand slots do not exist yet")
	})

	// Story: betreuungsbedarf: Doppelbesetzung je Einsatz
	t.Run("Doppelbesetzung je Einsatz", func(t *testing.T) {
		pending(t, "care demand slots do not exist yet")
	})

	// Story: betreuungsbedarf: Petra ändert keine Einsätze
	t.Run("Petra ändert keine Einsätze", func(t *testing.T) {
		pending(t, "care demand slots do not exist yet")
	})

	// Story: betreuungsbedarf: Bedarf nach der Umstellung
	t.Run("Bedarf nach der Umstellung", func(t *testing.T) {
		pending(t, "care demand slots do not exist yet")
	})

	// Story: betreuungsbedarf: Import legt Einsatz 1 an
	t.Run("Import legt Einsatz 1 an", func(t *testing.T) {
		pending(t, "care demand slots do not exist yet")
	})

	// Story: betreuungsbedarf: Abends fehlt
	t.Run("Abends fehlt", func(t *testing.T) {
		pending(t, "care demand slots do not exist yet")
	})

	// Story: betreuungsbedarf: Serie ohne Zuordnung im Zeitfenster
	t.Run("Serie ohne Zuordnung im Zeitfenster", func(t *testing.T) {
		pending(t, "care demand slots do not exist yet")
	})

	// Story: betreuungsbedarf: Serie passt zu keinem Einsatz
	t.Run("Serie passt zu keinem Einsatz", func(t *testing.T) {
		pending(t, "care demand slots do not exist yet")
	})

	// Story: betreuungsbedarf: Zuordnung schlägt die Uhrzeit
	t.Run("Zuordnung schlägt die Uhrzeit", func(t *testing.T) {
		pending(t, "care demand slots do not exist yet")
	})

	// Story: betreuungsbedarf: Werktagsserie für einen täglichen Einsatz
	t.Run("Werktagsserie für einen täglichen Einsatz", func(t *testing.T) {
		pending(t, "care demand slots do not exist yet")
	})

	// Story: betreuungsbedarf: Einsatz eines anderen Kunden
	t.Run("Einsatz eines anderen Kunden", func(t *testing.T) {
		pending(t, "care demand slots do not exist yet")
	})

	// Story: betreuungsbedarf: Nach Stammkraft filtern und exportieren
	t.Run("Nach Stammkraft filtern und exportieren", func(t *testing.T) {
		pending(t, "care demand slots do not exist yet")
	})

	// Story: betreuungsbedarf: Einsatz mit Stammkraft einplanen
	t.Run("Einsatz mit Stammkraft einplanen", func(t *testing.T) {
		pending(t, "care demand slots do not exist yet")
	})

	// Story: betreuungsbedarf: Stammkraft mit Konflikt
	t.Run("Stammkraft mit Konflikt", func(t *testing.T) {
		pending(t, "care demand slots do not exist yet")
	})

	// Story: betreuungsbedarf: Beginn außerhalb des Zeitfensters
	t.Run("Beginn außerhalb des Zeitfensters", func(t *testing.T) {
		pending(t, "care demand slots do not exist yet")
	})
}
