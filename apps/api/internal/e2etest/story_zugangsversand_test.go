//go:build e2e

package e2etest

import "testing"

func TestStoriesZugangsversand(t *testing.T) {
	const noChannel = "kein E-Mail- und SMS-Versand im System (zugangsversand 1.1)"

	// Story: zugangsversand: Petra hat E-Mail und Mobilnummer
	t.Run("Petra hat E-Mail und Mobilnummer", func(t *testing.T) { pending(t, noChannel) })

	// Story: zugangsversand: Nur E-Mail hinterlegt
	t.Run("Nur E-Mail hinterlegt", func(t *testing.T) { pending(t, noChannel) })

	// Story: zugangsversand: Kein Kanal erreichbar
	t.Run("Kein Kanal erreichbar", func(t *testing.T) { pending(t, noChannel) })

	// Story: zugangsversand: Nicole sendet die Einladung erneut
	t.Run("Nicole sendet die Einladung erneut", func(t *testing.T) { pending(t, noChannel) })

	// Story: zugangsversand: Gesperrter Zugang
	t.Run("Gesperrter Zugang", func(t *testing.T) { pending(t, "Route zum erneuten Senden fehlt (zugangsversand 1.3)") })

	// Story: zugangsversand: Petra setzt ihr Passwort selbst zurück
	t.Run("Petra setzt ihr Passwort selbst zurück", func(t *testing.T) { pending(t, noChannel) })

	// Story: zugangsversand: Unbekannte Adresse
	t.Run("Unbekannte Adresse", func(t *testing.T) {
		pending(t, "öffentliche Route „Passwort vergessen“ fehlt (zugangsversand 2.1)")
	})

	// Story: zugangsversand: Altes Passwort bleibt gültig
	t.Run("Altes Passwort bleibt gültig", func(t *testing.T) {
		pending(t, "öffentliche Route „Passwort vergessen“ fehlt (zugangsversand 2.1)")
	})

	// Story: zugangsversand: Zu viele Anforderungen
	t.Run("Zu viele Anforderungen", func(t *testing.T) {
		pending(t, "öffentliche Route „Passwort vergessen“ fehlt (zugangsversand 2.1)")
	})
}
