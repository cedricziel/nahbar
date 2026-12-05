package api

import "testing"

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
