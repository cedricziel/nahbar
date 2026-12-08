//go:build e2e

package e2etest

import (
	"net/http"
	"strings"
	"testing"
)

// userInList finds a login in the office's user list.
func userInList(t *testing.T, office *session, id string) map[string]any {
	t.Helper()
	for _, u := range office.must(t, http.StatusOK, "GET", "/api/v1/users", nil).items(t) {
		if u["id"] == id {
			return u
		}
	}
	return nil
}

func TestStoriesBenutzerverwaltungZugaenge(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	foreignOffice := login(t, base, envOr("E2E_TENANT_B_EMAIL", "office@nahbar-essen.de"))

	// Story: benutzerverwaltung: Zugang für eine Mitarbeiterin
	t.Run("Zugang für eine Mitarbeiterin", func(t *testing.T) {
		acc := inviteStoryAccount(t, office, "betreuungskraft")
		if acc.link == "" {
			t.Fatal("the answer has no invitation link")
		}
		listed := userInList(t, office, acc.id)
		if listed == nil {
			t.Fatalf("login %s is not in the list", acc.id)
		}
		wantName := acc.employee["firstName"].(string) + " " + acc.employee["lastName"].(string)
		if listed["name"] != wantName || listed["team"] != acc.employee["team"] {
			t.Fatalf("login shows %v / %v, want %s / %v", listed["name"], listed["team"], wantName, acc.employee["team"])
		}
	})

	// Story: benutzerverwaltung: Rolle passt nicht zur Verknüpfung
	t.Run("Rolle passt nicht zur Verknüpfung", func(t *testing.T) {
		employeeID, _ := createStoryEmployee(t, office)
		email := "e2e-story-mismatch-" + strings.ToLower(storyPassword()[4:12]) + "@example.invalid"
		res := office.send(t, "POST", "/api/v1/users", map[string]any{
			"email": email, "roles": []string{"kunde"}, "employeeId": employeeID,
		}, nil)
		if res.status < 400 || res.status >= 500 {
			t.Fatalf("client role for an employee: status %d, want a rejection: %s", res.status, res.body)
		}
		for _, u := range office.must(t, http.StatusOK, "GET", "/api/v1/users", nil).items(t) {
			if u["email"] == email {
				t.Fatalf("login %v was created despite the mismatch", u)
			}
		}
	})

	// Story: benutzerverwaltung: Doppelte E-Mail-Adresse
	t.Run("Doppelte E-Mail-Adresse", func(t *testing.T) {
		acc := inviteStoryAccount(t, office, "betreuungskraft")
		foreignEmail := envOr("E2E_TENANT_B_EMAIL", "office@nahbar-essen.de")
		for _, email := range []string{acc.email, foreignEmail} {
			employeeID, _ := createStoryEmployee(t, office)
			office.must(t, http.StatusConflict, "POST", "/api/v1/users", map[string]any{
				"email": email, "roles": []string{"betreuungskraft"}, "employeeId": employeeID,
			})
		}
	})

	// Story: benutzerverwaltung: PDL vergibt Büro-Rolle
	t.Run("PDL vergibt Büro-Rolle", func(t *testing.T) {
		pdlAccount := inviteStoryAccount(t, office, "pdl")
		pdl := pdlAccount.signIn(t, base, pdlAccount.activate(t, base), http.StatusOK)
		target := inviteStoryAccount(t, office, "betreuungskraft")
		employeeID, _ := createStoryEmployee(t, office)
		email := "e2e-story-pdl-" + strings.ToLower(storyPassword()[4:12]) + "@example.invalid"

		pdl.must(t, http.StatusForbidden, "POST", "/api/v1/users", map[string]any{
			"email": email, "roles": []string{"buero"}, "employeeId": employeeID,
		})
		pdl.must(t, http.StatusForbidden, "PUT", "/api/v1/users/"+target.id+"/roles", map[string]any{"roles": []string{"buero"}})
		pdl.must(t, http.StatusForbidden, "PUT", "/api/v1/users/"+target.id+"/role", map[string]any{"role": "office"})

		if userInList(t, office, target.id)["roles"].([]any)[0].(map[string]any)["key"] != "betreuungskraft" {
			t.Fatalf("login role changed: %v", userInList(t, office, target.id))
		}
		for _, u := range office.must(t, http.StatusOK, "GET", "/api/v1/users", nil).items(t) {
			if u["email"] == email {
				t.Fatalf("office login %v was created", u)
			}
		}
	})

	// Story: benutzerverwaltung: PDL setzt Büro-Zugang zurück
	t.Run("PDL setzt Büro-Zugang zurück", func(t *testing.T) {
		pdlAccount := inviteStoryAccount(t, office, "pdl")
		pdl := pdlAccount.signIn(t, base, pdlAccount.activate(t, base), http.StatusOK)
		officeID := office.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)["id"].(string)
		pdl.must(t, http.StatusForbidden, "POST", "/api/v1/users/"+officeID+"/password-reset", nil)
		// The office login keeps working with its own password.
		office.must(t, http.StatusOK, "GET", "/api/v1/me", nil)
	})

	// Story: benutzerverwaltung: Feldkraft verwaltet Zugänge
	t.Run("Feldkraft verwaltet Zugänge", func(t *testing.T) {
		fieldAccount := inviteStoryAccount(t, office, "betreuungskraft")
		field := fieldAccount.signIn(t, base, fieldAccount.activate(t, base), http.StatusOK)
		client := login(t, base, envOr("E2E_CLIENT_EMAIL", "kunde@matthias.de"))
		target := inviteStoryAccount(t, office, "betreuungskraft")
		for name, s := range map[string]*session{"field": field, "client": client} {
			s.must(t, http.StatusForbidden, "GET", "/api/v1/users", nil)
			s.must(t, http.StatusForbidden, "POST", "/api/v1/users", map[string]any{"email": "x@example.invalid", "roles": []string{"betreuungskraft"}})
			for _, action := range []string{"/block", "/unblock", "/password-reset"} {
				if res := s.send(t, "POST", "/api/v1/users/"+target.id+action, nil, nil); res.status != http.StatusForbidden {
					t.Fatalf("%s calls %s: status %d, want 403", name, action, res.status)
				}
			}
		}
	})

	// Story: benutzerverwaltung: Teamleitung außerhalb ihres Teams
	t.Run("Teamleitung außerhalb ihres Teams", func(t *testing.T) {
		nicole := storyTeamLead(t, base, office)
		stranger := inviteStoryAccountIn(t, office, e2ePrefix+" Andere", "betreuungskraft")
		password := stranger.activate(t, base)
		session := stranger.signIn(t, base, password, http.StatusOK)

		nicole.must(t, http.StatusForbidden, "POST", "/api/v1/users/"+stranger.id+"/block", nil)

		session.must(t, http.StatusOK, "GET", "/api/v1/me", nil)
		stranger.signIn(t, base, password, http.StatusOK)
	})

	// Story: benutzerverwaltung: Fremder Zugang
	t.Run("Fremder Zugang", func(t *testing.T) {
		var foreign map[string]any
		for _, u := range foreignOffice.must(t, http.StatusOK, "GET", "/api/v1/users", nil).items(t) {
			if u["active"] == true && u["email"] != envOr("E2E_TENANT_B_EMAIL", "office@nahbar-essen.de") {
				foreign = u
				break
			}
		}
		if foreign == nil {
			t.Fatal("the other tenant has no active login to probe")
		}
		id := foreign["id"].(string)
		office.must(t, http.StatusNotFound, "POST", "/api/v1/users/"+id+"/block", nil)
		office.must(t, http.StatusNotFound, "POST", "/api/v1/users/"+id+"/password-reset", nil)
		if kept := userInList(t, foreignOffice, id); kept == nil || kept["active"] != true {
			t.Fatalf("foreign login after the probe: %v, want still active", kept)
		}
	})

	// Story: benutzerverwaltung: Verknüpfung mit fremder Mitarbeiterin
	t.Run("Verknüpfung mit fremder Mitarbeiterin", func(t *testing.T) {
		foreignEmployees := foreignOffice.must(t, http.StatusOK, "GET", "/api/v1/employees", nil).items(t)
		if len(foreignEmployees) == 0 {
			t.Fatal("the other tenant has no employee to link")
		}
		email := "e2e-story-foreign-" + strings.ToLower(storyPassword()[4:12]) + "@example.invalid"
		res := office.send(t, "POST", "/api/v1/users", map[string]any{
			"email": email, "roles": []string{"betreuungskraft"}, "employeeId": foreignEmployees[0]["id"],
		}, nil)
		if res.status < 400 || res.status >= 500 {
			t.Fatalf("link to a foreign employee: status %d, want a rejection: %s", res.status, res.body)
		}
		for _, u := range office.must(t, http.StatusOK, "GET", "/api/v1/users", nil).items(t) {
			if u["email"] == email {
				t.Fatalf("login %v was created", u)
			}
		}
		for _, u := range foreignOffice.must(t, http.StatusOK, "GET", "/api/v1/users", nil).items(t) {
			if u["email"] == email {
				t.Fatalf("login %v was created in the other tenant", u)
			}
		}
	})
}
