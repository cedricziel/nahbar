//go:build e2e

package e2etest

import (
	"net/http"
	"testing"
)

func TestStoriesFeldkontakte(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	field := login(t, base, envOr("E2E_FIELD_EMAIL", "feld@matthias.de"))

	// Story: feldkontakte: Kontakte im Einsatz
	t.Run("Kontakte im Einsatz", func(t *testing.T) {
		pending(t, "Einsatzantwort enthält nur die Telefonnummer des Kunden, nicht seine Kontakte")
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
