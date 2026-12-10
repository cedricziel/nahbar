//go:build e2e

package e2etest

import "testing"

// Story tests of the change anfahrtspauschale-vorgabe: every tenant has the
// Anfahrtspauschale at 5,00 € per visit, and the demo bills it to the
// Pflegekasse against the § 45b budget.

const anfahrtVorgabePending = "change anfahrtspauschale-vorgabe is specified, not built"

// Story: anfahrtspauschale: Neuer Mandant hat die Anfahrtspauschale
func TestStoryNeuerMandantHatAnfahrtspauschale(t *testing.T) {
	pending(t, anfahrtVorgabePending)
}

// Story: anfahrtspauschale: Bestehende eigene Pauschale bleibt
func TestStoryBestehendeEigenePauschaleBleibt(t *testing.T) {
	pending(t, anfahrtVorgabePending)
}

// Story: anfahrtspauschale: Demorechnung an die Pflegekasse mit Anfahrt
func TestStoryDemorechnungMitAnfahrt(t *testing.T) {
	pending(t, anfahrtVorgabePending)
}
