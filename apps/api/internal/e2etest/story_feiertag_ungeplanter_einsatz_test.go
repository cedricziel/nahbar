//go:build e2e

package e2etest

import "testing"

// Story tests of the change feiertag-ungeplanter-einsatz: a series visit on a
// public holiday under "Nicht an Feiertagen" is created as unplanned instead of
// being dropped, and the office resolves it.

const feiertagPending = "change feiertag-ungeplanter-einsatz is specified, not built"

// Story: planungsrhythmus: Ungeplanter Einsatz bleibt der Kraft verborgen
func TestStoryUngeplanterEinsatzVerborgen(t *testing.T) {
	pending(t, feiertagPending)
}

// Story: planungsrhythmus: Feiertagseinsatz findet statt
func TestStoryFeiertagseinsatzFindetStatt(t *testing.T) {
	pending(t, feiertagPending)
}

// Story: planungsrhythmus: Feiertagseinsatz verschieben
func TestStoryFeiertagseinsatzVerschieben(t *testing.T) {
	pending(t, feiertagPending)
}

// Story: planungsrhythmus: Feiertagseinsatz absagen
func TestStoryFeiertagseinsatzAbsagen(t *testing.T) {
	pending(t, feiertagPending)
}

// Story: planungsrhythmus: Feldkraft darf nicht auflösen
func TestStoryFeldkraftDarfNichtAufloesen(t *testing.T) {
	pending(t, feiertagPending)
}
