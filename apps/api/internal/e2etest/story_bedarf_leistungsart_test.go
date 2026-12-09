//go:build e2e

package e2etest

import "testing"

// Scenarios of openspec/changes/bedarf-leistungsart: the care demand names a service type that its series take over.
func TestStoriesBedarfLeistungsart(t *testing.T) {
	// Story: betreuungsbedarf: Leistungsart erfassen
	t.Run("Leistungsart erfassen", func(t *testing.T) {
		pending(t, "Bedarf kennt keine Leistungsart (bedarf-leistungsart, Task 1.1)")
	})

	// Story: betreuungsbedarf: Leistungsart nachpflegen und entfernen
	t.Run("Leistungsart nachpflegen und entfernen", func(t *testing.T) {
		pending(t, "Bedarf kennt keine Leistungsart (bedarf-leistungsart, Task 1.1)")
	})

	// Story: betreuungsbedarf: Nur Leistungen des Katalogs
	t.Run("Nur Leistungen des Katalogs", func(t *testing.T) {
		pending(t, "Bedarf kennt keine Leistungsart (bedarf-leistungsart, Task 1.1)")
	})

	// Story: betreuungsbedarf: Leistungsart importieren
	t.Run("Leistungsart importieren", func(t *testing.T) {
		pending(t, "Import liest keine Leistungsart (bedarf-leistungsart, Task 2.1)")
	})

	// Story: betreuungsbedarf: Unbekannte Leistungsart im Import
	t.Run("Unbekannte Leistungsart im Import", func(t *testing.T) {
		pending(t, "Import liest keine Leistungsart (bedarf-leistungsart, Task 2.1)")
	})

	// Story: betreuungsbedarf: Serien übernehmen die Leistungsart
	t.Run("Serien übernehmen die Leistungsart", func(t *testing.T) {
		pending(t, "Einplanen ignoriert die Leistungsart des Bedarfs (bedarf-leistungsart, Task 3.1)")
	})

	// Story: betreuungsbedarf: Abweichende Leistung beim Einplanen
	t.Run("Abweichende Leistung beim Einplanen", func(t *testing.T) {
		pending(t, "Einplanen ignoriert die Leistungsart des Bedarfs (bedarf-leistungsart, Task 3.1)")
	})

	// Story: betreuungsbedarf: Einplanen ohne Leistungsart am Bedarf
	t.Run("Einplanen ohne Leistungsart am Bedarf", func(t *testing.T) {
		pending(t, "Einplanen ignoriert die Leistungsart des Bedarfs (bedarf-leistungsart, Task 3.1)")
	})

	// Story: betreuungsbedarf: Inaktive Leistungsart am Bedarf
	t.Run("Inaktive Leistungsart am Bedarf", func(t *testing.T) {
		pending(t, "Einplanen ignoriert die Leistungsart des Bedarfs (bedarf-leistungsart, Task 3.1)")
	})

	// Story: betreuungsbedarf: Leistungsart im offenen Bedarf
	t.Run("Leistungsart im offenen Bedarf", func(t *testing.T) {
		pending(t, "Offener Bedarf zeigt keine Leistungsart (bedarf-leistungsart, Task 3.1 und 4.1)")
	})
}
