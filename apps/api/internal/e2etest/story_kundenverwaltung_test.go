//go:build e2e

package e2etest

import (
	"crypto/rand"
	"net/http"
	"net/url"
	"testing"
)

func TestStoriesKundenverwaltung(t *testing.T) {
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))

	// Story: kundenverwaltung: Kunden anlegen
	t.Run("Kunden anlegen", func(t *testing.T) {
		client := newStoryClient()
		id := createStoryClient(t, office, client)["id"]

		query := url.Values{"query": {client["lastName"].(string)}}.Encode()
		listed := office.must(t, http.StatusOK, "GET", "/api/v1/clients?"+query, nil).items(t)
		if len(listed) != 1 || listed[0]["id"] != id {
			t.Fatalf("client list for %q: %v, want only %s", client["lastName"], listed, id)
		}
	})

	// Story: kundenverwaltung: Pflichtfeld fehlt
	t.Run("Pflichtfeld fehlt", func(t *testing.T) {
		client := newStoryClient()
		delete(client, "lastName")
		res := office.must(t, http.StatusUnprocessableEntity, "POST", "/api/v1/clients", client).object(t)
		if fields, _ := res["fields"].(map[string]any); fields["lastName"] != "required" {
			t.Fatalf("validation answer %v, want lastName required", res)
		}
	})

	// Story: kundenverwaltung: Standardbudget übernehmen
	t.Run("Standardbudget übernehmen", func(t *testing.T) {
		client := newStoryClient()
		client["careLevel"] = 2
		got := createStoryClient(t, office, client)
		budget, _ := got["budget"].(map[string]any)
		if got["budgetCents"] != nil || budget["monthlyRateCents"] != float64(13100) {
			t.Fatalf("budgetCents %v, budget %v, want the legal 13100", got["budgetCents"], budget)
		}
	})

	// Story: kundenverwaltung: Versichertennummer normalisieren
	t.Run("Versichertennummer normalisieren", func(t *testing.T) {
		client := newStoryClient()
		client["insuranceNumber"] = " a123456780 "
		got := createStoryClient(t, office, client)
		if got["insuranceNumber"] != "A123456780" {
			t.Fatalf("insuranceNumber %q, want A123456780", got["insuranceNumber"])
		}
	})

	// Story: kundenverwaltung: Ungültige Versichertennummer
	t.Run("Ungültige Versichertennummer", func(t *testing.T) {
		client := newStoryClient()
		client["insuranceNumber"] = "12345"
		res := office.must(t, http.StatusUnprocessableEntity, "POST", "/api/v1/clients", client).object(t)
		if fields, _ := res["fields"].(map[string]any); fields["insuranceNumber"] != "invalid" {
			t.Fatalf("validation answer %v, want insuranceNumber invalid", res)
		}
	})
}

// newStoryClient returns a valid self-paying client with a unique E2E name.
func newStoryClient() map[string]any {
	return map[string]any{
		"firstName": e2ePrefix, "lastName": "Story " + rand.Text()[:8], "birthDate": "1940-01-01", "careLevel": 1,
		"street": "Teststraße 1", "zip": "40217", "city": "Düsseldorf",
		"billingMode": "private", "status": "active", "contacts": []any{},
	}
}

// createStoryClient creates the client, returns it as stored and ends it
// when the test finishes.
func createStoryClient(t *testing.T, office *session, client map[string]any) map[string]any {
	t.Helper()
	created := office.must(t, http.StatusCreated, "POST", "/api/v1/clients", client).object(t)
	t.Cleanup(func() {
		client["status"] = "ended"
		office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+created["id"].(string), client)
	})
	return created
}
