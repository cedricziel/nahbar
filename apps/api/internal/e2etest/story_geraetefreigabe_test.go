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
	// Nicole signs in before the duty is on; her session stays valid.
	nicole := storyTeamLead(t, base, office)
	requireDeviceApproval(t, office)

	// Story: geraetefreigabe: Pflicht ausgeschaltet
	t.Run("Pflicht ausgeschaltet", func(t *testing.T) {
		office.must(t, http.StatusOK, "PUT", "/api/v1/tenant/device-approval", map[string]any{"required": false})
		t.Cleanup(func() {
			office.must(t, http.StatusOK, "PUT", "/api/v1/tenant/device-approval", map[string]any{
				"required": true, "deviceId": newStoryDevice(), "deviceName": "E2E-Büro",
			})
		})

		petra := newDevicePerson(t, base, office)
		petra.signInOn(t, base, petra.password, newStoryDevice(), http.StatusOK).
			must(t, http.StatusOK, "GET", "/api/v1/me", nil)
		if req := petra.requestOf(t, nicole); req != nil {
			t.Fatalf("a new phone filed a request although approval is off: %v", req)
		}
	})

	// Story: geraetefreigabe: Petra meldet sich auf einem neuen Telefon an
	t.Run("Petra meldet sich auf einem neuen Telefon an", func(t *testing.T) {
		petra := newDevicePerson(t, base, office)
		petra.signInOn(t, base, petra.password, newStoryDevice(), http.StatusForbidden)
		req := petra.requestOf(t, nicole)
		if req == nil || req["userName"] != petra.name || req["name"] != "Telefon" {
			t.Fatalf("Nicole sees the request as %v", req)
		}
	})

	// Story: geraetefreigabe: Freigabe durch die Teamleitung
	t.Run("Freigabe durch die Teamleitung", func(t *testing.T) {
		petra := newDevicePerson(t, base, office)
		phone := newStoryDevice()
		petra.signInOn(t, base, petra.password, phone, http.StatusForbidden)
		nicole.must(t, http.StatusNoContent, "POST", petra.devicePath(petra.requestOf(t, nicole))+"/approve", map[string]any{})
		petra.signInOn(t, base, petra.password, phone, http.StatusOK).must(t, http.StatusOK, "GET", "/api/v1/me", nil)
	})

	// Story: geraetefreigabe: Ablehnen
	t.Run("Ablehnen", func(t *testing.T) {
		petra := newDevicePerson(t, base, office)
		phone := newStoryDevice()
		petra.signInOn(t, base, petra.password, phone, http.StatusForbidden)
		nicole.must(t, http.StatusNoContent, "POST", petra.devicePath(petra.requestOf(t, nicole))+"/reject", nil)
		petra.signInOn(t, base, petra.password, phone, http.StatusForbidden)
		if req := petra.requestOf(t, nicole); req != nil {
			t.Fatalf("the rejected phone filed a new request: %v", req)
		}
	})

	// Story: geraetefreigabe: Erstes Gerät bei der Einladung
	t.Run("Erstes Gerät bei der Einladung", func(t *testing.T) {
		petra := newDevicePerson(t, base, office)
		petra.signInOn(t, base, petra.password, petra.firstDevice, http.StatusOK).must(t, http.StatusOK, "GET", "/api/v1/me", nil)
	})

	// Story: geraetefreigabe: Anmeldung ohne Geräte-Kennung
	t.Run("Anmeldung ohne Geräte-Kennung", func(t *testing.T) {
		petra := inviteStoryAccount(t, office, "betreuungskraft")
		petra.signIn(t, base, petra.activate(t, base), http.StatusForbidden)
	})

	// Story: geraetefreigabe: Nicole sieht Petras Geräte
	t.Run("Nicole sieht Petras Geräte", func(t *testing.T) {
		petra := newDevicePerson(t, base, office)
		petra.signInOn(t, base, petra.password, petra.firstDevice, http.StatusOK)
		tablet := newStoryDevice()
		petra.signInOn(t, base, petra.password, tablet, http.StatusForbidden)
		nicole.must(t, http.StatusNoContent, "POST", petra.devicePath(petra.requestOf(t, nicole))+"/approve", map[string]any{})
		petra.signInOn(t, base, petra.password, tablet, http.StatusOK)

		devices := nicole.must(t, http.StatusOK, "GET", "/api/v1/users/"+petra.id+"/devices", nil).items(t)
		if len(devices) != 2 {
			t.Fatalf("devices %v, want two", devices)
		}
		for _, d := range devices {
			if d["status"] != "approved" || d["name"] == "" || d["decidedAt"] == nil || d["lastLoginAt"] == nil {
				t.Errorf("device listed as %v", d)
			}
		}
	})

	// Story: geraetefreigabe: Fremder Zugang
	t.Run("Fremder Zugang", func(t *testing.T) {
		otherTeam := inviteStoryAccountIn(t, office, e2ePrefix+" Andere", "betreuungskraft")
		nicole.must(t, http.StatusForbidden, "GET", "/api/v1/users/"+otherTeam.id+"/devices", nil)
		foreign := login(t, base, envOr("E2E_TENANT_B_EMAIL", "office@nahbar-essen.de"))
		foreignID := foreign.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)["id"].(string)
		nicole.must(t, http.StatusNotFound, "GET", "/api/v1/users/"+foreignID+"/devices", nil)
	})

	// Story: geraetefreigabe: Gerätewechsel
	t.Run("Gerätewechsel", func(t *testing.T) {
		petra := newDevicePerson(t, base, office)
		oldPhone := petra.signInOn(t, base, petra.password, petra.firstDevice, http.StatusOK)
		old := petra.deviceNamed(t, nicole, "approved")
		phone := newStoryDevice()
		petra.signInOn(t, base, petra.password, phone, http.StatusForbidden)
		nicole.must(t, http.StatusNoContent, "POST", petra.devicePath(petra.requestOf(t, nicole))+"/approve",
			map[string]any{"signOut": []string{old}})
		oldPhone.must(t, http.StatusUnauthorized, "GET", "/api/v1/me", nil)
		petra.signInOn(t, base, petra.password, phone, http.StatusOK).must(t, http.StatusOK, "GET", "/api/v1/me", nil)
	})

	// Story: geraetefreigabe: Gerät entfernen
	t.Run("Gerät entfernen", func(t *testing.T) {
		petra := newDevicePerson(t, base, office)
		lost := petra.signInOn(t, base, petra.password, petra.firstDevice, http.StatusOK)
		nicole.must(t, http.StatusNoContent, "DELETE", "/api/v1/users/"+petra.id+"/devices/"+petra.deviceNamed(t, nicole, "approved"), nil)
		lost.must(t, http.StatusUnauthorized, "GET", "/api/v1/me", nil)
		petra.signInOn(t, base, petra.password, petra.firstDevice, http.StatusForbidden)
		if petra.requestOf(t, nicole) == nil {
			t.Fatal("signing in from the removed phone filed no request")
		}
	})
}

// devicePerson is Petra in Nicole's team, with a password set through the
// invitation on her first device.
type devicePerson struct {
	storyAccount
	name, password, firstDevice string
}

func newDevicePerson(t *testing.T, base string, office *session) devicePerson {
	t.Helper()
	acc := inviteStoryAccount(t, office, "betreuungskraft")
	p := devicePerson{storyAccount: acc, password: storyPassword(), firstDevice: newStoryDevice()}
	p.name = acc.employee["firstName"].(string) + " " + acc.employee["lastName"].(string)
	anonymous(base).must(t, http.StatusNoContent, "POST", "/api/v1/auth/set-password", map[string]string{
		"token": acc.link, "password": p.password, "deviceId": p.firstDevice, "deviceName": "Erstes Telefon",
	})
	return p
}

// requestOf is the person's open request as the team lead sees it, or nil.
func (p devicePerson) requestOf(t *testing.T, lead *session) map[string]any {
	t.Helper()
	for _, req := range lead.must(t, http.StatusOK, "GET", "/api/v1/device-requests", nil).items(t) {
		if req["userId"] == p.id {
			return req
		}
	}
	return nil
}

func (p devicePerson) devicePath(req map[string]any) string {
	if req == nil {
		return "/api/v1/users/" + p.id + "/devices/missing"
	}
	return "/api/v1/users/" + p.id + "/devices/" + req["id"].(string)
}

// deviceNamed returns the id of the person's only device with status.
func (p devicePerson) deviceNamed(t *testing.T, lead *session, status string) string {
	t.Helper()
	var ids []string
	for _, d := range lead.must(t, http.StatusOK, "GET", "/api/v1/users/"+p.id+"/devices", nil).items(t) {
		if d["status"] == status {
			ids = append(ids, d["id"].(string))
		}
	}
	if len(ids) != 1 {
		t.Fatalf("%d devices with status %s, want one", len(ids), status)
	}
	return ids[0]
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
