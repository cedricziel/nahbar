//go:build e2e

package e2etest

import "testing"

func TestStoriesGeraetefreigabe(t *testing.T) {
	const noDevices = "System kennt keine Geräte (geraetefreigabe 1.1)"

	// Story: geraetefreigabe: Petra meldet sich auf einem neuen Telefon an
	t.Run("Petra meldet sich auf einem neuen Telefon an", func(t *testing.T) { pending(t, noDevices) })

	// Story: geraetefreigabe: Freigabe durch die Teamleitung
	t.Run("Freigabe durch die Teamleitung", func(t *testing.T) { pending(t, noDevices) })

	// Story: geraetefreigabe: Ablehnen
	t.Run("Ablehnen", func(t *testing.T) { pending(t, noDevices) })

	// Story: geraetefreigabe: Erstes Gerät bei der Einladung
	t.Run("Erstes Gerät bei der Einladung", func(t *testing.T) { pending(t, noDevices) })

	// Story: geraetefreigabe: Anmeldung ohne Geräte-Kennung
	t.Run("Anmeldung ohne Geräte-Kennung", func(t *testing.T) { pending(t, noDevices) })

	// Story: geraetefreigabe: Nicole sieht Petras Geräte
	t.Run("Nicole sieht Petras Geräte", func(t *testing.T) { pending(t, noDevices) })

	// Story: geraetefreigabe: Fremder Zugang
	t.Run("Fremder Zugang", func(t *testing.T) { pending(t, noDevices) })

	// Story: geraetefreigabe: Gerätewechsel
	t.Run("Gerätewechsel", func(t *testing.T) { pending(t, noDevices) })

	// Story: geraetefreigabe: Gerät entfernen
	t.Run("Gerät entfernen", func(t *testing.T) { pending(t, noDevices) })
}
