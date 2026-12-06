//go:build e2e

package e2etest

import "testing"

func TestStoriesMonatsabrechnung(t *testing.T) {
	// Story: monatsabrechnung: Monat noch nicht freigegeben
	t.Run("Monat noch nicht freigegeben", func(t *testing.T) {
		pending(t, "Monatsfreigabe aus leistungsfreigabe fehlt")
	})
}
