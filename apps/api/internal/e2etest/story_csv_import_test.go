//go:build e2e

package e2etest

import "testing"

func TestStoriesCsvImport(t *testing.T) {
	const noImport = "CSV-Import fehlt, das System kann Listen nur exportieren (csv-import 1.1)"

	// Story: csv-import: Kunden importieren
	t.Run("Kunden importieren", func(t *testing.T) { pending(t, noImport) })

	// Story: csv-import: Mitarbeitende importieren
	t.Run("Mitarbeitende importieren", func(t *testing.T) { pending(t, noImport) })

	// Story: csv-import: Laufende Serien importieren
	t.Run("Laufende Serien importieren", func(t *testing.T) { pending(t, noImport) })

	// Story: csv-import: Spalten zuordnen und Vorschau
	t.Run("Spalten zuordnen und Vorschau", func(t *testing.T) { pending(t, noImport) })

	// Story: csv-import: Pflichtfeld ohne Spalte
	t.Run("Pflichtfeld ohne Spalte", func(t *testing.T) { pending(t, noImport) })

	// Story: csv-import: Preset speichern und wiederverwenden
	t.Run("Preset speichern und wiederverwenden", func(t *testing.T) { pending(t, "Presets fehlen (csv-import 1.5)") })

	// Story: csv-import: Preset mit fehlender Spalte
	t.Run("Preset mit fehlender Spalte", func(t *testing.T) { pending(t, "Presets fehlen (csv-import 1.5)") })

	// Story: csv-import: Eine fehlerhafte Zeile verhindert den Import
	t.Run("Eine fehlerhafte Zeile verhindert den Import", func(t *testing.T) { pending(t, noImport) })

	// Story: csv-import: Bestehender Kunde in der Datei
	t.Run("Bestehender Kunde in der Datei", func(t *testing.T) { pending(t, noImport) })

	// Story: csv-import: Serie mit unbekanntem Kunden
	t.Run("Serie mit unbekanntem Kunden", func(t *testing.T) { pending(t, noImport) })

	// Story: csv-import: Zugänge für alle importierten Mitarbeitenden
	t.Run("Zugänge für alle importierten Mitarbeitenden", func(t *testing.T) { pending(t, noImport) })

	// Story: csv-import: Einladungslinks nur einmal
	t.Run("Einladungslinks nur einmal", func(t *testing.T) { pending(t, noImport) })

	// Story: csv-import: Vergebene E-Mail-Adresse
	t.Run("Vergebene E-Mail-Adresse", func(t *testing.T) { pending(t, noImport) })
}
