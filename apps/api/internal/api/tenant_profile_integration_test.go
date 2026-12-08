package api

import (
	"strings"
	"testing"
)

func TestTenantProfile(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	profile := map[string]string{
		"name": " Betreuung Süd ", "street": "Neue Straße 5", "zip": "50667", "city": "Köln",
		"phone": "0221 123456", "email": "kontakt@sued.example",
	}

	e.expect(t, 403, "PUT", "/api/v1/tenant/profile", fx.Tokens["pdl"], profile)
	bad := e.expect(t, 422, "PUT", "/api/v1/tenant/profile", fx.Tokens["office"],
		map[string]string{"name": " ", "zip": "123", "email": "kontakt"})
	fields, _ := bad["fields"].(map[string]any)
	if fields["name"] != "required" || fields["zip"] != "invalid" || fields["email"] != "invalid" {
		t.Errorf("validation fields = %v", bad["fields"])
	}

	got := e.expect(t, 200, "PUT", "/api/v1/tenant/profile", fx.Tokens["office"], profile)
	if got["name"] != "Betreuung Süd" || got["city"] != "Köln" || got["slug"] != fx.Slug {
		t.Errorf("after update = %v", got)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM entity_changes
		WHERE entity = 'tenant' AND entity_id = $1 AND op = 'update' AND actor_user_id IS NOT NULL
		  AND changed_fields @> ARRAY['name','street','zip','city']`, fx.ID); n != "1" {
		t.Errorf("change history entries naming the office login = %s", n)
	}
}

// The profile carries neither slug nor tenant; such a request changes nothing.
func TestAppRoleCannotChangeTheSlug(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.newTenant(t)
	e.expect(t, 400, "PUT", "/api/v1/tenant/profile", fx.Tokens["office"],
		map[string]string{"name": "Nur der eigene", "slug": "gekapert", "id": other.ID})
	if slug := e.scalar(t, `SELECT slug FROM tenants WHERE id = $1`, fx.ID); slug != fx.Slug {
		t.Errorf("slug = %s", slug)
	}
	if name := e.scalar(t, `SELECT name FROM tenants WHERE id = $1`, other.ID); name == "Nur der eigene" {
		t.Error("another tenant was renamed")
	}
}

// Story: mandanten-einrichtung: Anschrift ändern
func TestChangedTenantAddressShowsOnNewInvoicesAndInTheChangeLog(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.setBankDetails(t, fx.ID)
	e.addVisit(t, fx, fx.ClientID, "completed", march, 60)

	e.expect(t, 200, "PUT", "/api/v1/tenant/profile", office, map[string]string{
		"name": "Betreuung Süd", "street": "Neue Straße 5", "zip": "50667", "city": "Köln"})

	draft := e.expect(t, 201, "POST", "/api/v1/invoices/generate", office, generateMarch(fx.ClientID))
	text := e.pdfText(t, "/api/v1/invoices/"+draft["id"].(string)+"/pdf", office)
	if !strings.Contains(text, "Neue Straße 5") || !strings.Contains(text, "50667 Köln") {
		t.Errorf("the new invoice does not show the new address:\n%s", text)
	}
	changed := e.scalar(t, `SELECT array_to_string(changed_fields, ',') FROM entity_changes
		WHERE entity = 'tenant' AND entity_id = $1 AND op = 'update' AND actor_user_id = (SELECT id FROM users WHERE tenant_id = $1 AND role = 'office')`, fx.ID)
	for _, field := range []string{"street", "zip", "city"} {
		if !strings.Contains(changed, field) {
			t.Errorf("the change log names %q, want %s among the fields", changed, field)
		}
	}
}

// Story: mandanten-einrichtung: Ohne Berechtigung
func TestTenantProfileNeedsMandantVerwalten(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	before := e.scalar(t, `SELECT name FROM tenants WHERE id = $1`, fx.ID)
	for _, role := range []string{"pdl", "teamlead", "field", "client"} {
		e.expect(t, 403, "PUT", "/api/v1/tenant/profile", fx.Tokens[role], map[string]string{"name": "Umbenannt " + role})
	}
	if after := e.scalar(t, `SELECT name FROM tenants WHERE id = $1`, fx.ID); after != before {
		t.Errorf("name = %q, a refused request changed it", after)
	}
}

// Story: mandanten-einrichtung: Leerer Name
func TestTenantProfileRefusesAnEmptyName(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	for _, name := range []string{"", "   "} {
		out := e.expect(t, 422, "PUT", "/api/v1/tenant/profile", fx.Tokens["office"], map[string]string{"name": name})
		if fields, _ := out["fields"].(map[string]any); fields["name"] != "required" {
			t.Errorf("name %q: fields = %v, want name required", name, out["fields"])
		}
	}
	if after := e.scalar(t, `SELECT name FROM tenants WHERE id = $1`, fx.ID); after != fx.Slug {
		t.Errorf("name = %q, a refused request changed it", after)
	}
}
