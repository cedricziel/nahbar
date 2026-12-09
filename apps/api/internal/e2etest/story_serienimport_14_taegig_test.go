//go:build e2e

package e2etest

import "testing"

// Scenarios of openspec/changes/serienimport-14-taegig: the series import reads a rhythm and a start week.
func TestStoriesSerienimport14Taegig(t *testing.T) {
	// Story: vierzehntaegige-serien: 14-tägige Serien importieren
	t.Run("14-tägige Serien importieren", func(t *testing.T) {
		pending(t, "Serienimport liest keinen Rhythmus (serienimport-14-taegig, Task 1.1)")
	})

	// Story: vierzehntaegige-serien: Schreibweisen im Serienimport
	t.Run("Schreibweisen im Serienimport", func(t *testing.T) {
		pending(t, "Serienimport liest keinen Rhythmus (serienimport-14-taegig, Task 1.1)")
	})

	// Story: vierzehntaegige-serien: Startwoche aus einem beliebigen Tag
	t.Run("Startwoche aus einem beliebigen Tag", func(t *testing.T) {
		pending(t, "Serienimport liest keinen Rhythmus (serienimport-14-taegig, Task 1.1)")
	})

	// Story: vierzehntaegige-serien: Startwoche fehlt
	t.Run("Startwoche fehlt", func(t *testing.T) {
		pending(t, "Serienimport liest keinen Rhythmus (serienimport-14-taegig, Task 1.1)")
	})

	// Story: vierzehntaegige-serien: Leerer Rhythmus bleibt wöchentlich
	t.Run("Leerer Rhythmus bleibt wöchentlich", func(t *testing.T) {
		pending(t, "Serienimport liest keinen Rhythmus (serienimport-14-taegig, Task 1.1)")
	})

	// Story: vierzehntaegige-serien: Mehrere Besuche in einer Serienzeile
	t.Run("Mehrere Besuche in einer Serienzeile", func(t *testing.T) {
		pending(t, "Serienimport liest keinen Rhythmus (serienimport-14-taegig, Task 1.1)")
	})

	// Story: vierzehntaegige-serien: Unbekannter Rhythmus im Serienimport
	t.Run("Unbekannter Rhythmus im Serienimport", func(t *testing.T) {
		pending(t, "Serienimport liest keinen Rhythmus (serienimport-14-taegig, Task 1.1)")
	})

	// Story: vierzehntaegige-serien: Abwechselnde Serien in einer Datei
	t.Run("Abwechselnde Serien in einer Datei", func(t *testing.T) {
		pending(t, "Serienimport liest keinen Rhythmus (serienimport-14-taegig, Task 1.1)")
	})

	// Story: vierzehntaegige-serien: Überschneidung in derselben Woche
	t.Run("Überschneidung in derselben Woche", func(t *testing.T) {
		pending(t, "Serienimport liest keinen Rhythmus (serienimport-14-taegig, Task 1.1)")
	})
}
