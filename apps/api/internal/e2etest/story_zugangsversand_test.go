//go:build e2e

package e2etest

import (
	"net/http"
	"testing"
)

func TestStoriesZugangsversand(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	const noChannel = "kein E-Mail- und SMS-Versand im System (zugangsversand 1.1)"

	// Story: zugangsversand: Petra hat E-Mail und Mobilnummer
	t.Run("Petra hat E-Mail und Mobilnummer", func(t *testing.T) { pending(t, noChannel) })

	// Story: zugangsversand: Nur E-Mail hinterlegt
	t.Run("Nur E-Mail hinterlegt", func(t *testing.T) { pending(t, noChannel) })

	// Story: zugangsversand: Kein Kanal erreichbar
	t.Run("Kein Kanal erreichbar", func(t *testing.T) { pending(t, noChannel) })

	// Story: zugangsversand: Nicole sendet die Einladung erneut
	// No delivery channel exists yet, so the new link goes to Nicole, who
	// hands it over (the spec's answer when no channel is reached).
	t.Run("Nicole sendet die Einladung erneut", func(t *testing.T) {
		nicole := storyTeamLead(t, base, office)
		petra := inviteStoryAccount(t, office, "betreuungskraft")
		again := nicole.must(t, http.StatusOK, "POST", "/api/v1/users/"+petra.id+"/invitation", nil).object(t)
		token, _ := again["token"].(string)
		if token == "" || token == petra.link {
			t.Fatalf("no new link: %v", again)
		}
		anonymous(base).must(t, http.StatusBadRequest, "POST", "/api/v1/auth/set-password",
			map[string]string{"token": petra.link, "password": storyPassword()})
		petra.link = token
		petra.signIn(t, base, petra.activate(t, base), http.StatusOK)
	})

	// Story: zugangsversand: Gesperrter Zugang
	t.Run("Gesperrter Zugang", func(t *testing.T) {
		nicole := storyTeamLead(t, base, office)
		petra := inviteStoryAccount(t, office, "betreuungskraft")
		office.must(t, http.StatusOK, "POST", "/api/v1/users/"+petra.id+"/block", nil)
		if out := nicole.must(t, http.StatusConflict, "POST", "/api/v1/users/"+petra.id+"/invitation", nil).object(t); out["token"] != nil {
			t.Fatalf("a blocked login got a link: %v", out)
		}
	})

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
