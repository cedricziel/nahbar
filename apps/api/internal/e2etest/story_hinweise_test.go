//go:build e2e

package e2etest

import "testing"

func TestStoriesHinweise(t *testing.T) {
	const noNotices = "Hinweise (Change hinweise-in-der-app) fehlen"

	// Story: hinweise: Verschobener Einsatz
	t.Run("Verschobener Einsatz", func(t *testing.T) { pending(t, noNotices) })

	// Story: hinweise: Entwurf ändern
	t.Run("Entwurf ändern", func(t *testing.T) { pending(t, noNotices) })

	// Story: hinweise: Wechsel der Mitarbeiterin
	t.Run("Wechsel der Mitarbeiterin", func(t *testing.T) { pending(t, noNotices) })
}
