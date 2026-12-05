//go:build e2e

package e2etest

import (
	"net/http"
	"slices"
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
		for _, want := range []string{"dienstplan.lesen:team", "einsaetze.durchfuehren:team"} {
			if !granted[want] {
				t.Errorf("permissions lack %s: %v", want, me["permissions"])
			}
		}
		session.must(t, http.StatusOK, "GET", "/api/v1/schedule", nil)
	})

	// Story: module-und-berechtigungen: Systemrollen stehen bereit
	t.Run("Systemrollen stehen bereit", func(t *testing.T) {
		pending(t, "Systemrollen verwaltung und geschaeftsfuehrung fehlen (module-und-berechtigungen 5.1)")
	})

	// Story: module-und-berechtigungen: Geschäftsführung hat mehr Rechte als Verwaltung
	t.Run("Geschäftsführung hat mehr Rechte als Verwaltung", func(t *testing.T) {
		pending(t, "Systemrollen verwaltung und geschaeftsfuehrung fehlen (module-und-berechtigungen 5.1)")
	})

	// Story: module-und-berechtigungen: Admin darf alles
	t.Run("Admin darf alles", func(t *testing.T) {
		pending(t, "Verwaltung und Geschäftsführung ohne Modul-, Rollen- und Webhook-Rechte fehlen (module-und-berechtigungen 5.1)")
	})
}
