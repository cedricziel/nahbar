//go:build e2e

package e2etest

import (
	"crypto/rand"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
)

func TestStoriesModuleUndBerechtigungen(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))

	// Story: module-und-berechtigungen: Teamleitung fährt selbst Einsätze
	t.Run("Teamleitung fährt selbst Einsätze", func(t *testing.T) {
		acc := inviteStoryAccount(t, office, "teamleitung", "betreuungskraft")
		session := acc.signIn(t, base, acc.activate(t, base), http.StatusOK)

		me := session.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)
		var roles []string
		for _, r := range me["roles"].([]any) {
			roles = append(roles, r.(map[string]any)["key"].(string))
		}
		slices.Sort(roles)
		if !slices.Equal(roles, []string{"betreuungskraft", "teamleitung"}) {
			t.Fatalf("roles %v, want teamleitung and betreuungskraft", roles)
		}
		granted := map[any]bool{}
		for _, p := range me["permissions"].([]any) {
			granted[p] = true
		}
		for _, want := range []string{"dienstplan.lesen:alle", "dienstplan.bearbeiten:team", "einsaetze.durchfuehren:team"} {
			if !granted[want] {
				t.Errorf("permissions lack %s: %v", want, me["permissions"])
			}
		}
		session.must(t, http.StatusOK, "GET", "/api/v1/schedule", nil)
	})

	// Story: module-und-berechtigungen: Systemrollen stehen bereit
	t.Run("Systemrollen stehen bereit", func(t *testing.T) {
		want := map[string]string{
			"betreuungskraft": "Betreuungskraft", "teamleitung": "Teamleitung",
			"verwaltung": "Verwaltung", "geschaeftsfuehrung": "Geschäftsführung",
			"buero": "Admin", "pdl": "Pflegedienstleitung", "kunde": "Kunde",
		}
		got := map[string]string{}
		for _, role := range office.must(t, http.StatusOK, "GET", "/api/v1/roles", nil).items(t) {
			if role["system"] == true {
				got[role["key"].(string)] = role["name"].(string)
			}
		}
		if !maps.Equal(got, want) {
			t.Errorf("system roles = %v, want %v", got, want)
		}

		signedIn := anonymous(base).must(t, http.StatusOK, "POST", "/api/v1/auth/login",
			map[string]string{"email": office.email, "password": envOr("E2E_PASSWORD", "demo1234")}).object(t)
		for _, user := range []map[string]any{
			signedIn["user"].(map[string]any),
			office.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t),
		} {
			roles := user["roles"].([]any)
			if len(roles) != 1 || roles[0].(map[string]any)["key"] != "buero" ||
				roles[0].(map[string]any)["name"] != "Admin" {
				t.Errorf("admin session roles = %v", roles)
			}
		}
	})

	// Story: module-und-berechtigungen: Geschäftsführung hat mehr Rechte als Verwaltung
	t.Run("Geschäftsführung hat mehr Rechte als Verwaltung", func(t *testing.T) {
		original := office.must(t, http.StatusOK, "GET", "/api/v1/tenant", nil).object(t)
		profile := map[string]any{}
		for _, key := range []string{"name", "street", "zip", "city", "phone", "email"} {
			profile[key] = original[key]
		}
		t.Cleanup(func() {
			office.must(t, http.StatusOK, "PUT", "/api/v1/tenant/profile", profile)
		})

		for _, role := range []string{"verwaltung", "geschaeftsfuehrung", "buero"} {
			t.Run(role, func(t *testing.T) {
				acc := inviteStoryAccount(t, office, role)
				actor := acc.signIn(t, base, acc.activate(t, base), http.StatusOK)
				update := maps.Clone(profile)
				update["name"] = "S20 " + role
				wantStatus, wantName := http.StatusOK, update["name"]
				if role == "verwaltung" {
					wantStatus, wantName = http.StatusForbidden, original["name"]
				}
				actor.must(t, wantStatus, "PUT", "/api/v1/tenant/profile", update)
				if got := office.must(t, http.StatusOK, "GET", "/api/v1/tenant", nil).object(t)["name"]; got != wantName {
					t.Errorf("tenant name = %q, want %q", got, wantName)
				}
			})
		}
	})

	// Story: module-und-berechtigungen: Admin darf alles
	t.Run("Admin darf alles", func(t *testing.T) {
		const modulePath = "/api/v1/modules/assistent"
		moduleEnabled := func() bool {
			for _, m := range office.must(t, http.StatusOK, "GET", "/api/v1/modules", nil).items(t) {
				if m["key"] == "assistent" {
					return m["enabled"].(bool)
				}
			}
			t.Fatal("assistent module missing")
			return false
		}
		initiallyEnabled := moduleEnabled()
		switchModule := map[string]bool{"enabled": !initiallyEnabled}
		roleKey := "s20-" + strings.ToLower(rand.Text()[:10])
		newRole := map[string]any{
			"key": roleKey, "name": "S20", "kind": "personal",
			"permissions": []string{"rechnungen.lesen:alle"},
		}
		newWebhook := map[string]any{
			"url": "https://example.org/s20", "eventTypes": []string{"invoice.issued"},
		}

		for _, role := range []string{"verwaltung", "geschaeftsfuehrung"} {
			t.Run(role, func(t *testing.T) {
				acc := inviteStoryAccount(t, office, role)
				actor := acc.signIn(t, base, acc.activate(t, base), http.StatusOK)
				actor.must(t, http.StatusForbidden, "PUT", modulePath, switchModule)
				actor.must(t, http.StatusForbidden, "POST", "/api/v1/roles", newRole)
				actor.must(t, http.StatusForbidden, "POST", "/api/v1/webhooks", newWebhook)
			})
		}
		t.Cleanup(func() {
			office.must(t, http.StatusOK, "PUT", modulePath, map[string]bool{"enabled": initiallyEnabled})
		})
		office.must(t, http.StatusOK, "PUT", modulePath, switchModule)
		if moduleEnabled() == initiallyEnabled {
			t.Error("assistent module did not switch")
		}

		office.must(t, http.StatusCreated, "POST", "/api/v1/roles", newRole)
		t.Cleanup(func() {
			office.must(t, http.StatusNoContent, "DELETE", "/api/v1/roles/"+roleKey, nil)
		})
		hook := office.must(t, http.StatusCreated, "POST", "/api/v1/webhooks", newWebhook).object(t)
		t.Cleanup(func() {
			office.must(t, http.StatusNoContent, "DELETE", "/api/v1/webhooks/"+hook["id"].(string), nil)
		})
	})
}
