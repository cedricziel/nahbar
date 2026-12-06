//go:build e2e

package e2etest

import (
	"crypto/rand"
	"net/http"
	"testing"
)

func TestStoriesGeraetefreigabe(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	requireDeviceApproval(t, office)
	const noDecisions = "Freigeben, Ablehnen und Geräteliste fehlen (geraetefreigabe 1.3)"

	// Story: geraetefreigabe: Petra meldet sich auf einem neuen Telefon an
	t.Run("Petra meldet sich auf einem neuen Telefon an", func(t *testing.T) { pending(t, noDecisions) })

	// Story: geraetefreigabe: Freigabe durch die Teamleitung
	t.Run("Freigabe durch die Teamleitung", func(t *testing.T) { pending(t, noDecisions) })

	// Story: geraetefreigabe: Ablehnen
	t.Run("Ablehnen", func(t *testing.T) { pending(t, noDecisions) })

	// Story: geraetefreigabe: Erstes Gerät bei der Einladung
	t.Run("Erstes Gerät bei der Einladung", func(t *testing.T) {
		petra := inviteStoryAccount(t, office, "betreuungskraft")
		phone := newStoryDevice()
		password := storyPassword()
		anonymous(base).must(t, http.StatusNoContent, "POST", "/api/v1/auth/set-password", map[string]string{
			"token": petra.link, "password": password, "deviceId": phone, "deviceName": "Petras Telefon",
		})
		petra.signInOn(t, base, password, phone, http.StatusOK).must(t, http.StatusOK, "GET", "/api/v1/me", nil)
	})

	// Story: geraetefreigabe: Anmeldung ohne Geräte-Kennung
	t.Run("Anmeldung ohne Geräte-Kennung", func(t *testing.T) {
		petra := inviteStoryAccount(t, office, "betreuungskraft")
		petra.signIn(t, base, petra.activate(t, base), http.StatusForbidden)
	})

	// Story: geraetefreigabe: Nicole sieht Petras Geräte
	t.Run("Nicole sieht Petras Geräte", func(t *testing.T) { pending(t, noDecisions) })

	// Story: geraetefreigabe: Fremder Zugang
	t.Run("Fremder Zugang", func(t *testing.T) { pending(t, noDecisions) })

	// Story: geraetefreigabe: Gerätewechsel
	t.Run("Gerätewechsel", func(t *testing.T) { pending(t, noDecisions) })

	// Story: geraetefreigabe: Gerät entfernen
	t.Run("Gerät entfernen", func(t *testing.T) { pending(t, noDecisions) })
}

// requireDeviceApproval switches the device approval of the demo tenant on
// until the test ends. Sessions from before stay valid.
func requireDeviceApproval(t *testing.T, office *session) {
	t.Helper()
	office.must(t, http.StatusOK, "PUT", "/api/v1/tenant/device-approval", map[string]any{
		"required": true, "deviceId": newStoryDevice(), "deviceName": "E2E-Büro",
	})
	t.Cleanup(func() {
		office.must(t, http.StatusOK, "PUT", "/api/v1/tenant/device-approval", map[string]any{"required": false})
	})
}

func newStoryDevice() string { return "e2e-device-" + rand.Text() }

// signInOn signs the account in from device and expects the given status.
func (a storyAccount) signInOn(t *testing.T, base, password, device string, want int) *session {
	t.Helper()
	s := &session{base: base, email: a.email}
	res := s.must(t, want, "POST", "/api/v1/auth/login", map[string]string{
		"email": a.email, "password": password, "deviceId": device, "deviceName": "Telefon",
	})
	if want == http.StatusOK {
		s.token = res.object(t)["token"].(string)
	}
	return s
}
