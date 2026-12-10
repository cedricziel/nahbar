package api

import (
	"net/http"
	"testing"
)

// Story: anfahrtspauschale: Neuer Mandant hat die Anfahrtspauschale
func TestNewTenantHasTheAnfahrtspauschaleInItsCatalog(t *testing.T) {
	e := newEnv(t)
	slug := "af-neu-" + e.scalar(t, `SELECT substr(md5(random()::text),1,6)`)
	email := "buero@" + slug + ".test"
	link := e.onboard(t, slug, email)
	if status := e.setPassword(t, link, "a-strong-passphrase"); status != http.StatusNoContent {
		t.Fatalf("set-password: %d", status)
	}
	status, token := e.signIn(t, email, "a-strong-passphrase")
	if status != http.StatusOK {
		t.Fatalf("sign-in: %d", status)
	}

	items, _ := e.expect(t, 200, "GET", "/api/v1/service-types", token, nil)["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("the catalogue of a new tenant holds %d services, want only the Anfahrtspauschale: %v", len(items), items)
	}
	flat := items[0].(map[string]any)
	if flat["code"] != "AF" || flat["name"] != "Anfahrtspauschale" || flat["billingUnit"] != "per_visit" ||
		flat["priceCents"] != 500.0 || flat["category"] != "entlastung" || flat["active"] != true {
		t.Errorf("the default service = %v, want AF Anfahrtspauschale, per visit, 5,00 €, Entlastung, active", flat)
	}
	if flat["addonServiceTypeId"] != nil {
		t.Errorf("the default hangs on a service: %v", flat["addonServiceTypeId"])
	}
}
