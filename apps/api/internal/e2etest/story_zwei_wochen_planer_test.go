//go:build e2e

package e2etest

import "testing"

// Scenarios of openspec/changes/zwei-wochen-planer: target, planned and worked hours per carer for an odd and an even week side by side.
func TestStoriesZweiWochenPlaner(t *testing.T) {
	// Story: zwei-wochen-planer: Wöchentliche und 14-tägige Serie
	t.Run("Wöchentliche und 14-tägige Serie", func(t *testing.T) {
		pending(t, "there is no two-week utilization view yet")
	})

	// Story: zwei-wochen-planer: Gerade Woche gewählt
	t.Run("Gerade Woche gewählt", func(t *testing.T) {
		pending(t, "there is no two-week utilization view yet")
	})

	// Story: zwei-wochen-planer: Urlaub mindert das Soll einer Woche
	t.Run("Urlaub mindert das Soll einer Woche", func(t *testing.T) {
		pending(t, "there is no two-week utilization view yet")
	})

	// Story: zwei-wochen-planer: Erbrachte Stunden
	t.Run("Erbrachte Stunden", func(t *testing.T) {
		pending(t, "there is no two-week utilization view yet")
	})

	// Story: zwei-wochen-planer: Betreuungskraft ohne Zugriff
	t.Run("Betreuungskraft ohne Zugriff", func(t *testing.T) {
		pending(t, "there is no two-week utilization view yet")
	})

	// Story: zwei-wochen-planer: Ungleich verteilt
	t.Run("Ungleich verteilt", func(t *testing.T) {
		pending(t, "there is no two-week utilization view yet")
	})

	// Story: zwei-wochen-planer: Gleichmäßig verteilt
	t.Run("Gleichmäßig verteilt", func(t *testing.T) {
		pending(t, "there is no two-week utilization view yet")
	})

	// Story: zwei-wochen-planer: Grenze von 2 Stunden
	t.Run("Grenze von 2 Stunden", func(t *testing.T) {
		pending(t, "there is no two-week utilization view yet")
	})

	// Story: zwei-wochen-planer: Summenzeile über den Filter
	t.Run("Summenzeile über den Filter", func(t *testing.T) {
		pending(t, "there is no two-week utilization view yet")
	})
}
