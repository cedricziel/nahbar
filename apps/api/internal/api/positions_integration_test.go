package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// newRegister puts invented streets of an invented town into the register.
// The points lie on longitude 6 like those of newGeoTenant.
func (e *itEnv) newRegister(t *testing.T) {
	t.Helper()
	e.exec(t, `INSERT INTO address_register_state (loaded_at, data_date, addresses) VALUES (now(), '2026-10-01', 3) ON CONFLICT DO NOTHING`)
	e.exec(t, `INSERT INTO address_register_streets (place_key, street_key, houses) VALUES
		('prueffstadt', 'musterstr', '12a:51.030000,6.000000;14:51.040000,6.000000;20:51.010000,6.000000'),
		('prueffstadt', 'doppelstr', '1:51.030000,6.000000;1:51.060000,6.000000') ON CONFLICT DO NOTHING`)
}

func (e *itEnv) position(t *testing.T, table, lat, lng, id string) string {
	t.Helper()
	return e.scalar(t, fmt.Sprintf(`SELECT %s || ',' || %s || ' ' || geo_status FROM %s WHERE id=$1`, lat, lng, table), id)
}

func (e *itEnv) clientPosition(t *testing.T, id string) string {
	t.Helper()
	return e.position(t, "clients", "lat", "lng", id)
}

func clientAt(street string) map[string]any {
	return map[string]any{"firstName": "Klara", "lastName": "Muster", "birthDate": "1940-02-01", "careLevel": 2,
		"street": street, "zip": "", "city": "Prüffstadt", "billingMode": "private", "status": "active", "startDate": "2030-01-01"}
}

// Story: adresskoordinaten: Adresse gefunden
// Story: adresskoordinaten: Umzug hebt die Position von Hand auf
// Story: adresskoordinaten: Andere Änderung lässt die Position stehen
// Story: adresskoordinaten: Position mit Koordinaten setzen
// Story: adresskoordinaten: Position über eine nahe Adresse setzen
// Story: adresskoordinaten: Ungültige Koordinaten
func TestClientPositionFollowsTheAddress(t *testing.T) {
	e := newEnv(t)
	e.newRegister(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	created := e.expect(t, http.StatusCreated, "POST", "/api/v1/clients", office, clientAt("Musterstr. 12a"))
	id := created["id"].(string)
	path := "/api/v1/clients/" + id
	if got := e.clientPosition(t, id); got != "51.03,6 found" || created["positionStatus"] != "found" {
		t.Fatalf("after create: %s, answer %v", got, created["positionStatus"])
	}

	steps := []struct {
		name, path string
		body       map[string]any
		status     int
		want       string
	}{
		{"unknown number", path, map[string]any{"street": "Musterstr. 13"}, 200, "0,0 not_found"},
		{"ambiguous", path, map[string]any{"street": "Doppelstr. 1"}, 200, "0,0 ambiguous"},
		{"address nearby is ambiguous too", path + "/position", map[string]any{"street": "Doppelstraße 1", "city": "Prüffstadt"}, 422, "0,0 ambiguous"},
		{"address nearby", path + "/position", map[string]any{"street": "Musterstr. 14", "city": "Prüffstadt"}, 200, "51.04,6 manual"},
		{"other field", path, map[string]any{"phone": "0211 1"}, 200, "51.04,6 manual"},
		{"swapped coordinates", path + "/position", map[string]any{"lat": 6.77, "lng": 51.2}, 422, "51.04,6 manual"},
		{"zero coordinates", path + "/position", map[string]any{"lat": 0, "lng": 0}, 422, "51.04,6 manual"},
		{"nothing given", path + "/position", map[string]any{}, 422, "51.04,6 manual"},
		{"coordinates", path + "/position", map[string]any{"lat": 51.5, "lng": 7.5}, 200, "51.5,7.5 manual"},
		{"move", path, map[string]any{"street": "Musterstr. 14"}, 200, "51.04,6 found"},
		{"by hand again", path + "/position", map[string]any{"lat": 51.5, "lng": 7.5}, 200, "51.5,7.5 manual"},
		{"back to the lookup", path + "/position", map[string]any{"automatic": true}, 200, "51.04,6 found"},
	}
	for _, step := range steps {
		if status, out := e.call(t, "PUT", step.path, office, step.body); status != step.status {
			t.Fatalf("%s: status %d, want %d: %v", step.name, status, step.status, out)
		}
		if got := e.clientPosition(t, id); got != step.want {
			t.Fatalf("%s: position %s, want %s", step.name, got, step.want)
		}
	}
	if street := e.scalar(t, `SELECT street FROM clients WHERE id=$1`, id); street != "Musterstr. 14" {
		t.Errorf("setting a position changed the address to %q", street)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE entity_id=$1 AND action='set_position' AND user_id IS NOT NULL`, id); n != "4" {
		t.Errorf("%s audit entries for positions set by hand, want 4", n)
	}
}

// Story: adresskoordinaten: Protokoll ohne Koordinaten
func TestPositionsStayOutOfTheTrail(t *testing.T) {
	e := newEnv(t)
	e.newRegister(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	client := e.expect(t, 201, "POST", "/api/v1/clients", office, clientAt("Musterstr. 12a"))["id"].(string)
	e.expect(t, 200, "PUT", "/api/v1/clients/"+client, office, map[string]any{"street": "Musterstr. 14"})
	e.expect(t, 200, "PUT", "/api/v1/clients/"+client+"/position", office, map[string]any{"lat": 51.512345, "lng": 7.512345})
	e.expect(t, 200, "PUT", "/api/v1/clients/"+client, office, map[string]any{"phone": "0211 1"})

	history := e.scalar(t, `SELECT string_agg(coalesce(before::text,'') || coalesce(after::text,''), ' ') FROM entity_changes WHERE tenant_id=$1`, fx.ID)
	audit := e.scalar(t, `SELECT string_agg(coalesce(before::text,'') || coalesce(after::text,''), ' ') FROM audit_log WHERE tenant_id=$1`, fx.ID)
	if !strings.Contains(history, "Musterstr. 14") {
		t.Error("the history misses the new address")
	}
	for _, forbidden := range []string{"51.03", "51.04", "51.512345", "7.512345", "geo_status", `"lat"`, `"lng"`} {
		if strings.Contains(history, forbidden) || strings.Contains(audit, forbidden) {
			t.Errorf("history or audit trail holds %q", forbidden)
		}
	}
}

// Story: adresskoordinaten: Private Anschrift der Mitarbeitenden
func TestEmployeePositionFollowsThePrivateAddress(t *testing.T) {
	e := newEnv(t)
	e.newRegister(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	path := "/api/v1/employees/" + fx.EmployeeID
	at := func() string { return e.position(t, "employees", "home_lat", "home_lng", fx.EmployeeID) }

	out := e.expect(t, 200, "PUT", path, office, map[string]any{"personnel": map[string]any{"street": "Musterstr. 14", "city": "Prüffstadt"}})
	if got := at(); got != "51.04,6 found" || out["positionStatus"] != "found" {
		t.Fatalf("private address: %s, answer %v", got, out["positionStatus"])
	}
	e.expect(t, 200, "PUT", path, office, map[string]any{"planningNote": "nur vormittags"})
	if got := at(); got != "51.04,6 found" {
		t.Fatalf("after another change: %s", got)
	}
	// The coordinates would give away the address to people without personalakte.lesen.
	for role, token := range map[string]string{"office": office, "teamlead": fx.Tokens["teamlead"]} {
		seen := e.expect(t, 200, "GET", path, token, nil)
		if _, ok := seen["homeLat"]; ok || seen["positionStatus"] != "found" {
			t.Errorf("%s sees homeLat %v and status %v", role, seen["homeLat"], seen["positionStatus"])
		}
	}
	e.expect(t, 200, "PUT", path, office, map[string]any{"personnel": map[string]any{"street": "", "city": ""}, "homeAddress": "Musterstraße 20, Prüffstadt"})
	if got := at(); got != "51.01,6 found" {
		t.Fatalf("single-line address: %s", got)
	}
}

// Story: adresskoordinaten: Anschrift des Trägers
// Story: adresskoordinaten: Ohne Recht
func TestOfficePositionFollowsTheTenantAddress(t *testing.T) {
	e := newEnv(t)
	e.newRegister(t)
	fx := e.newTenant(t)
	at := func() string { return e.position(t, "tenants", "office_lat", "office_lng", fx.ID) }
	if got := at(); got != "0,0 open" {
		t.Fatalf("a new tenant starts at %s, want no position", got)
	}
	out := e.expect(t, 200, "PUT", "/api/v1/tenant/profile", fx.Tokens["office"],
		map[string]any{"name": "Muster GmbH", "street": "Musterstr. 20", "city": "Prüffstadt"})
	if got := at(); got != "51.01,6 found" || out["positionStatus"] != "found" {
		t.Fatalf("position %s, answer %v", got, out["positionStatus"])
	}
	for _, path := range []string{"/tenant", "/clients/" + fx.ClientID, "/employees/" + fx.EmployeeID} {
		if status, _ := e.call(t, "PUT", "/api/v1"+path+"/position", fx.Tokens["field"], map[string]any{"lat": 51.5, "lng": 7.5}); status != http.StatusForbidden {
			t.Errorf("field staff set the position of %s: %d", path, status)
		}
	}
	other := e.newTenant(t)
	if status, _ := e.call(t, "PUT", "/api/v1/clients/"+other.ClientID+"/position", fx.Tokens["office"], map[string]any{"lat": 51.5, "lng": 7.5}); status != http.StatusNotFound {
		t.Errorf("position of another tenant's client: %d, want 404", status)
	}
}

// Story: adresskoordinaten: Kundenimport ermittelt Positionen
func TestClientImportLooksUpPositions(t *testing.T) {
	e := newEnv(t)
	e.newRegister(t)
	fx := e.newTenant(t)
	mapping := map[string]string{"lastName": "Nachname", "firstName": "Vorname", "birthDate": "Geb.-Datum", "street": "Straße", "city": "Ort"}
	file := "Nachname;Vorname;Geb.-Datum;Straße;Ort\nGefunden;Anna;01.02.1940;Musterstr. 12a;Prüffstadt\nFehlt;Berta;01.02.1941;Musterstr. 99;Prüffstadt\n"
	e.expect(t, http.StatusOK, "POST", "/api/v1/import/clients", fx.Tokens["office"], importPayload("kunden.csv", file, mapping, ""))
	for name, want := range map[string]string{"Gefunden": "51.03,6 found", "Fehlt": "0,0 not_found"} {
		if got := e.clientPosition(t, e.scalar(t, `SELECT id::text FROM clients WHERE tenant_id=$1 AND last_name=$2`, fx.ID, name)); got != want {
			t.Errorf("%s: %s, want %s", name, got, want)
		}
	}
}

// Story: adresskoordinaten: Büro ohne Position
// Story: adresskoordinaten: Wohnort ohne Position
// Story: adresskoordinaten: Kundenadresse ohne Position
// Story: fahrtkosten: Fehlende Position
func TestTripsNeedKnownPositions(t *testing.T) {
	geotag := map[string]any{"lat": 51.03, "lng": 6.0, "accuracy": 10}
	for _, tc := range []struct {
		name, clear   string
		first, middle string
	}{
		{"office unknown", `UPDATE tenants SET office_lat=0, office_lng=0 WHERE id=$1`, "incomplete", "complete"},
		{"home unknown", `UPDATE employees SET home_lat=0, home_lng=0 WHERE tenant_id=$1`, "incomplete", "complete"},
		{"clients unknown", `UPDATE clients SET lat=0, lng=0 WHERE tenant_id=$1`, "incomplete", "incomplete"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			e.withRouting("", 1.3)
			fx := e.newGeoTenant(t, 51.01, 51.02, 51.03, 51.04)
			e.exec(t, tc.clear, fx.ID)
			v1 := e.plannedVisit(t, fx.tenantFx, fx.ClientID, "2030-06-10T06:00:00Z")
			v2 := e.plannedVisit(t, fx.tenantFx, fx.ClientB, "2030-06-10T08:00:00Z")
			e.checkIn(t, fx.tenantFx, v1, "2030-06-10T06:00:00Z", geotag)
			e.checkOut(t, fx.tenantFx, v1, "2030-06-10T07:00:00Z")
			e.checkIn(t, fx.tenantFx, v2, "2030-06-10T08:00:00Z", nil)
			e.checkOut(t, fx.tenantFx, v2, "2030-06-10T09:00:00Z")
			trips := e.trips(t, fx.ID)
			if len(trips) != 3 {
				t.Fatalf("trips %+v, want 3", trips)
			}
			for i, want := range []string{tc.first, tc.middle, tc.first} {
				if trips[i].Status != want || (trips[i].Km > 0) != (want == "complete") {
					t.Errorf("trip %d = %+v, want %s", i, trips[i], want)
				}
			}
		})
	}
}

func TestPositionOfAnArchivedClientIsReadOnly(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE clients SET archived_at=$2 WHERE id=$1`, fx.ClientID, time.Now())
	if status, _ := e.call(t, "PUT", "/api/v1/clients/"+fx.ClientID+"/position", fx.Tokens["office"], map[string]any{"lat": 51.5, "lng": 7.5}); status != http.StatusConflict {
		t.Errorf("status %d, want 409", status)
	}
}
