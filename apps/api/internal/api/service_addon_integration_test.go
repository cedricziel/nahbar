package api

import "testing"

// flatServiceBody is the catalog entry of a service billed per visit.
func flatServiceBody(code, name string, cents int) map[string]any {
	return map[string]any{"code": code, "name": name, "category": "einzelbetreuung", "unit": "Einsatz",
		"priceCents": cents, "active": true, "billingUnit": "per_visit", "validFrom": "2000-01-01"}
}

// timedServiceBody is the catalog entry of a service billed by time, with an
// optional add-on.
func timedServiceBody(code, name string, cents int, addon any) map[string]any {
	return map[string]any{"code": code, "name": name, "category": "einzelbetreuung", "unit": "hour",
		"priceCents": cents, "active": true, "billingUnit": "minutes", "addonServiceTypeId": addon}
}

// addFlatService creates a flat service and returns its id.
func (e *itEnv) addFlatService(t *testing.T, fx tenantFx, code string, cents int) string {
	t.Helper()
	return e.expect(t, 201, "POST", "/api/v1/service-types", fx.Tokens["office"], flatServiceBody(code, "Anfahrtspauschale "+code, cents))["id"].(string)
}

// withAddon gives the tenant's own service the flat service as add-on.
func (e *itEnv) withAddon(t *testing.T, fx tenantFx, addonID string) {
	t.Helper()
	e.expect(t, 200, "PUT", "/api/v1/service-types/"+fx.ServiceID, fx.Tokens["office"], timedServiceBody("EB", "Einzelbetreuung", 3000, addonID))
}

// Story: anfahrtspauschale: Anfahrtspauschale anlegen
func TestFlatServiceIsCreatedAndListedWithItsBillingUnit(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	id := e.addFlatService(t, fx, "AP", 500)

	got := e.expect(t, 200, "GET", "/api/v1/service-types", fx.Tokens["office"], nil)["items"].([]any)
	units := map[string]any{}
	for _, item := range got {
		row := item.(map[string]any)
		units[row["id"].(string)] = row["billingUnit"]
	}
	if units[id] != "per_visit" || units[fx.ServiceID] != "minutes" {
		t.Fatalf("billing units = %v, want per_visit for the new service and minutes for the existing one", units)
	}
}

// Story: anfahrtspauschale: Zusatzleistung wählen
func TestTimedServiceNamesAFlatServiceAsAddon(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	addon := e.addFlatService(t, fx, "AP", 500)
	updated := e.expect(t, 200, "PUT", "/api/v1/service-types/"+fx.ServiceID, fx.Tokens["office"],
		timedServiceBody("EB", "Einzelbetreuung", 3000, addon))
	if updated["addonServiceTypeId"] != addon || updated["addonServiceTypeName"] != "Anfahrtspauschale AP" {
		t.Fatalf("service = %v, want the add-on %s named", updated, addon)
	}
	cleared := e.expect(t, 200, "PUT", "/api/v1/service-types/"+fx.ServiceID, fx.Tokens["office"],
		timedServiceBody("EB", "Einzelbetreuung", 3000, nil))
	if cleared["addonServiceTypeId"] != nil {
		t.Fatalf("service = %v, want the add-on removed", cleared)
	}
}

// Story: anfahrtspauschale: Unzulässige Zusatzleistung
func TestUnsuitableAddonIsRefusedAtTheField(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.newTenant(t)
	office := fx.Tokens["office"]
	flat := e.addFlatService(t, fx, "AP", 500)
	second := e.addFlatService(t, fx, "AQ", 700)
	timed := e.expect(t, 201, "POST", "/api/v1/service-types", office, timedServiceBody("EZ", "Einzelbetreuung Plus", 3500, nil))["id"].(string)
	inactive := e.addFlatService(t, fx, "AI", 900)
	e.expect(t, 200, "PUT", "/api/v1/service-types/"+inactive, office, func() map[string]any {
		body := flatServiceBody("AI", "Anfahrtspauschale AI", 900)
		body["active"] = false
		return body
	}())
	foreign := e.addFlatService(t, other, "AP", 500)

	refused := func(name, path string, body map[string]any) {
		t.Helper()
		status, answer := e.call(t, "PUT", "/api/v1/service-types/"+path, office, body)
		fields, _ := answer["fields"].(map[string]any)
		if status != 422 || fields["addonServiceTypeId"] == nil {
			t.Fatalf("%s: status %d answer %v, want 422 with an error at addonServiceTypeId", name, status, answer)
		}
		if messages, _ := answer["messages"].(map[string]any); messages["addonServiceTypeId"] == nil {
			t.Fatalf("%s: answer %v carries no German message", name, answer)
		}
	}
	withAddon := flatServiceBody("AP", "Anfahrtspauschale AP", 500)
	withAddon["addonServiceTypeId"] = second
	refused("flat service with an add-on", flat, withAddon)
	refused("timed service as add-on", fx.ServiceID, timedServiceBody("EB", "Einzelbetreuung", 3000, timed))
	refused("the service itself as add-on", fx.ServiceID, timedServiceBody("EB", "Einzelbetreuung", 3000, fx.ServiceID))
	refused("inactive add-on", fx.ServiceID, timedServiceBody("EB", "Einzelbetreuung", 3000, inactive))
	refused("add-on of another tenant", fx.ServiceID, timedServiceBody("EB", "Einzelbetreuung", 3000, foreign))
	refused("unknown add-on", fx.ServiceID, timedServiceBody("EB", "Einzelbetreuung", 3000, "00000000-0000-0000-0000-000000000000"))

	e.withAddon(t, fx, flat)
	status, answer := e.call(t, "PUT", "/api/v1/service-types/"+flat, office, flatServiceBody("AP", "Anfahrtspauschale AP", 500))
	if status != 200 {
		t.Fatalf("keeping the add-on a flat service: status %d answer %v", status, answer)
	}
	timedAgain := timedServiceBody("AP", "Anfahrtspauschale AP", 500, nil)
	if status, answer = e.call(t, "PUT", "/api/v1/service-types/"+flat, office, timedAgain); status != 422 || answer["fields"].(map[string]any)["billingUnit"] == nil {
		t.Fatalf("turning a named add-on into a service by time: status %d answer %v, want 422 at billingUnit", status, answer)
	}
	if status, answer = e.call(t, "POST", "/api/v1/service-types", office, map[string]any{
		"code": "XX", "name": "Pauschal mit Zusatz", "category": "einzelbetreuung", "unit": "Einsatz", "priceCents": 100,
		"billingUnit": "per_visit", "addonServiceTypeId": flat}); status != 422 {
		t.Fatalf("creating a flat service with an add-on: status %d answer %v, want 422", status, answer)
	}
	if status, _ = e.call(t, "POST", "/api/v1/service-types", office, map[string]any{
		"code": "YY", "name": "Unbekannte Abrechnungsart", "category": "einzelbetreuung", "unit": "x", "priceCents": 100, "billingUnit": "weekly"}); status != 422 {
		t.Fatalf("unknown billing unit: status %d, want 422", status)
	}
}
