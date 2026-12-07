//go:build e2e

package e2etest

import (
	"net/http"
	"reflect"
	"testing"
)

func TestStoriesFeldkontakte(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	field := login(t, base, envOr("E2E_FIELD_EMAIL", "feld@matthias.de"))

	// Story: feldkontakte: Kontakte im Einsatz
	t.Run("Kontakte im Einsatz", func(t *testing.T) {
		customer := login(t, base, envOr("E2E_CLIENT_EMAIL", "kunde@matthias.de"))
		accountVisits := customer.must(t, http.StatusOK, "GET", "/api/v1/visits", nil).items(t)
		if len(accountVisits) == 0 {
			t.Fatal("Kundenzugang hat keinen veröffentlichten Einsatz")
		}
		id := accountVisits[0]["clientId"].(string)
		path := "/api/v1/clients/" + id
		original := office.must(t, http.StatusOK, "GET", path, nil).object(t)
		t.Cleanup(func() {
			hint, _ := original["careHints"].(string)
			office.must(t, http.StatusOK, "PUT", path, map[string]any{
				"phone": original["phone"], "contacts": original["contacts"], "careHints": hint,
			})
		})
		contacts := []any{
			map[string]any{"name": "Sabine Meier", "relation": "Tochter", "phone": "0211 1234567", "authorized": true},
			map[string]any{"name": "Herr Kaya", "relation": "Nachbar", "phone": "0171 7654321", "authorized": false},
		}
		const phone, hint = "0211 9876543", "Hund im Haus"
		office.must(t, http.StatusOK, "PUT", path, map[string]any{
			"phone": phone, "careHints": hint,
			"contacts": []any{
				map[string]any{"name": "Sabine Meier", "relation": "Tochter", "phone": "0211 1234567", "authorized": true, "email": "sabine@example.test"},
				contacts[1],
			},
		})
		visits := field.must(t, http.StatusOK, "GET", "/api/v1/visits?clientId="+id, nil).items(t)
		if len(visits) == 0 {
			t.Fatal("Petra hat keinen veröffentlichten Einsatz bei diesem Kunden")
		}
		visitPath := "/api/v1/visits/" + visits[0]["id"].(string)
		detail := field.must(t, http.StatusOK, "GET", visitPath, nil).object(t)
		for _, got := range []map[string]any{visits[0], detail} {
			if got["clientPhone"] != phone || got["careHints"] != hint || !reflect.DeepEqual(got["clientContacts"], contacts) {
				t.Fatalf("Einsatzdaten: Telefon %v, Hinweis %v, Kontakte %v", got["clientPhone"], got["careHints"], got["clientContacts"])
			}
		}
		privateDetail := customer.must(t, http.StatusOK, "GET", visitPath, nil).object(t)
		for _, got := range []map[string]any{
			privateDetail,
			customer.must(t, http.StatusOK, "GET", "/api/v1/visits", nil).items(t)[0],
		} {
			for _, key := range []string{"careHints", "teamHint", "clientPhone", "clientContacts"} {
				if value, ok := got[key]; ok {
					t.Errorf("Kundenzugang sieht %s: %v", key, value)
				}
			}
		}
		if _, ok := customer.must(t, http.StatusOK, "GET", path, nil).object(t)["careHints"]; ok {
			t.Error("Kundenakte enthält den Betreuungshinweis für den Kundenzugang")
		}
	})

	// Story: feldkontakte: Keine Kontakte fremder Kunden
	t.Run("Keine Kontakte fremder Kunden", func(t *testing.T) {
		clients := office.must(t, http.StatusOK, "GET", "/api/v1/clients?limit=1", nil).items(t)
		if len(clients) == 0 {
			t.Fatal("demo tenant has no client")
		}
		field.must(t, http.StatusForbidden, "GET", "/api/v1/clients", nil)
		field.must(t, http.StatusForbidden, "GET", "/api/v1/clients/"+clients[0]["id"].(string), nil)
	})
}
