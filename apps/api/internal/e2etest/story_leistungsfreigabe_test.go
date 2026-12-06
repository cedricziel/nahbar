//go:build e2e

package e2etest

import "testing"

// The leistungsfreigabe stories are specified but not built yet.
func TestStoriesLeistungsfreigabe(t *testing.T) {
	// Story: leistungsfreigabe: Frau Meier unterschreibt einen Einsatz
	t.Run("Frau Meier unterschreibt einen Einsatz", func(t *testing.T) {
		pending(t, "Unterschrift der Kundin je Einsatz fehlt")
	})

	// Story: leistungsfreigabe: Nachträgliche Unterschrift
	t.Run("Nachträgliche Unterschrift", func(t *testing.T) {
		pending(t, "Unterschrift der Kundin je Einsatz fehlt")
	})

	// Story: leistungsfreigabe: Einsatz noch nicht abgeschlossen
	t.Run("Einsatz noch nicht abgeschlossen", func(t *testing.T) {
		pending(t, "Unterschrift der Kundin je Einsatz fehlt")
	})

	// Story: leistungsfreigabe: Einsatz einer anderen Kundin
	t.Run("Einsatz einer anderen Kundin", func(t *testing.T) {
		pending(t, "Unterschrift der Kundin je Einsatz fehlt")
	})

	// Story: leistungsfreigabe: Monatsunterschrift
	t.Run("Monatsunterschrift", func(t *testing.T) {
		pending(t, "Leistungsnachweis-Status fehlt")
	})

	// Story: leistungsfreigabe: Alle Einsätze einzeln unterschrieben
	t.Run("Alle Einsätze einzeln unterschrieben", func(t *testing.T) {
		pending(t, "Leistungsnachweis-Status fehlt")
	})

	// Story: leistungsfreigabe: Unterschrift fehlt
	t.Run("Unterschrift fehlt", func(t *testing.T) {
		pending(t, "Leistungsnachweis-Status fehlt")
	})

	// Story: leistungsfreigabe: Nicole vermerkt Papier
	t.Run("Nicole vermerkt Papier", func(t *testing.T) {
		pending(t, "Papiervermerk fehlt")
	})

	// Story: leistungsfreigabe: Papiervermerk zurücknehmen
	t.Run("Papiervermerk zurücknehmen", func(t *testing.T) {
		pending(t, "Papiervermerk fehlt")
	})

	// Story: leistungsfreigabe: Betreuungskraft vermerkt Papier
	t.Run("Betreuungskraft vermerkt Papier", func(t *testing.T) {
		pending(t, "Papiervermerk und Berechtigung fehlen")
	})

	// Story: leistungsfreigabe: Nicole sieht fehlende Unterschriften
	t.Run("Nicole sieht fehlende Unterschriften", func(t *testing.T) {
		pending(t, "Übersicht fehlender Unterschriften fehlt")
	})

	// Story: leistungsfreigabe: Papier zählt als unterschrieben
	t.Run("Papier zählt als unterschrieben", func(t *testing.T) {
		pending(t, "Übersicht fehlender Unterschriften fehlt")
	})

	// Story: leistungsfreigabe: Kundin öffnet die Übersicht
	t.Run("Kundin öffnet die Übersicht", func(t *testing.T) {
		pending(t, "Übersicht fehlender Unterschriften fehlt")
	})

	// Story: leistungsfreigabe: Betreuungskraft prüft Einsätze
	t.Run("Betreuungskraft prüft Einsätze", func(t *testing.T) {
		pending(t, "Berechtigung zum Prüfen und Freigeben fehlt")
	})

	// Story: leistungsfreigabe: Nicole prüft Einsätze eines anderen Teams
	t.Run("Nicole prüft Einsätze eines anderen Teams", func(t *testing.T) {
		pending(t, "Berechtigung zum Prüfen und Freigeben fehlt")
	})

	// Story: leistungsfreigabe: Einsätze des Vortags mit Plan und Ist
	t.Run("Einsätze des Vortags mit Plan und Ist", func(t *testing.T) {
		pending(t, "Tagesprüfung fehlt")
	})

	// Story: leistungsfreigabe: Abweichung hervorgehoben
	t.Run("Abweichung hervorgehoben", func(t *testing.T) {
		pending(t, "Tagesprüfung fehlt")
	})

	// Story: leistungsfreigabe: Einsatz einzeln freigeben
	t.Run("Einsatz einzeln freigeben", func(t *testing.T) {
		pending(t, "Prüfstatus und Freigabe fehlen")
	})

	// Story: leistungsfreigabe: Einsätze gesammelt freigeben
	t.Run("Einsätze gesammelt freigeben", func(t *testing.T) {
		pending(t, "Sammelfreigabe fehlt")
	})

	// Story: leistungsfreigabe: Geplanter Einsatz freigeben
	t.Run("Geplanter Einsatz freigeben", func(t *testing.T) {
		pending(t, "Prüfstatus und Freigabe fehlen")
	})

	// Story: leistungsfreigabe: Nicole korrigiert das Ende
	t.Run("Nicole korrigiert das Ende", func(t *testing.T) {
		pending(t, "Zeitkorrektur durch die Teamleitung fehlt, einsatzkorrekturen vergibt sie nur Büro und PDL")
	})

	// Story: leistungsfreigabe: Korrektur ohne Grund
	t.Run("Korrektur ohne Grund", func(t *testing.T) {
		pending(t, "Zeitkorrektur durch die Teamleitung fehlt")
	})

	// Story: leistungsfreigabe: Korrektur nach der Prüfung
	t.Run("Korrektur nach der Prüfung", func(t *testing.T) {
		pending(t, "Prüfstatus fehlt")
	})

	// Story: leistungsfreigabe: Übersicht Anfang Dezember
	t.Run("Übersicht Anfang Dezember", func(t *testing.T) {
		pending(t, "Übersicht des Vormonats fehlt")
	})

	// Story: leistungsfreigabe: Freigabe mit Offenem
	t.Run("Freigabe mit Offenem", func(t *testing.T) {
		pending(t, "Monatsfreigabe fehlt")
	})

	// Story: leistungsfreigabe: Alles geprüft und unterschrieben
	t.Run("Alles geprüft und unterschrieben", func(t *testing.T) {
		pending(t, "Monatsfreigabe fehlt")
	})

	// Story: leistungsfreigabe: Änderung ohne Begründung
	t.Run("Änderung ohne Begründung", func(t *testing.T) {
		pending(t, "Monatssperre fehlt")
	})

	// Story: leistungsfreigabe: Änderung mit Begründung
	t.Run("Änderung mit Begründung", func(t *testing.T) {
		pending(t, "Monatssperre fehlt")
	})

	// Story: leistungsfreigabe: Kundin und Betreuungskraft im gesperrten Monat
	t.Run("Kundin und Betreuungskraft im gesperrten Monat", func(t *testing.T) {
		pending(t, "Monatssperre fehlt")
	})

	// Story: leistungsfreigabe: Rechnung vor der Monatsfreigabe
	t.Run("Rechnung vor der Monatsfreigabe", func(t *testing.T) {
		pending(t, "Freigabe als Voraussetzung der Abrechnung fehlt")
	})

	// Story: leistungsfreigabe: Rechnung nach der Monatsfreigabe
	t.Run("Rechnung nach der Monatsfreigabe", func(t *testing.T) {
		pending(t, "Monatsfreigabe fehlt")
	})

	// Story: leistungsfreigabe: Monat vor der Einführung
	t.Run("Monat vor der Einführung", func(t *testing.T) {
		pending(t, "Einführungsmonat fehlt")
	})
}
