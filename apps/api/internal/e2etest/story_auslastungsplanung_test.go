//go:build e2e

package e2etest

import "testing"

// Scenarios of openspec/changes/auslastungsplanung: the planning board with
// week A and B per carer, open demand as cards, series by drag and drop and
// suggestions by time and distance.
func TestStoriesAuslastungsplanung(t *testing.T) {
	// Story: auslastungsplanung: Betreuungskraft ohne Zugriff
	t.Run("Betreuungskraft ohne Zugriff", func(t *testing.T) {
		pending(t, "the planning board does not exist yet")
	})

}
