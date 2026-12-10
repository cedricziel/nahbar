//go:build e2e

package e2etest

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

const catalogRefusal = "Bitte eine aktive Leistung aus dem Katalog wählen"

// storyServiceType adds a service type to the catalog of the session's tenant
// and deactivates it again when the test finishes.
func storyServiceType(t *testing.T, s *session, name string) string {
	t.Helper()
	id, _, _ := storyServiceTypeNamed(t, s, name, "E"+rand.Text()[:6])
	return id
}

// storyServiceTypeNamed is storyServiceType with a chosen code; it returns the
// id, the full name and the code.
func storyServiceTypeNamed(t *testing.T, s *session, name, code string) (string, string, string) {
	t.Helper()
	body := map[string]any{
		"code": code, "name": name + " " + rand.Text()[:4], "category": "begleitung",
		"unit": "hour", "priceCents": 3000, "active": true,
	}
	id := s.must(t, http.StatusCreated, "POST", "/api/v1/service-types", body).object(t)["id"].(string)
	t.Cleanup(func() {
		body["active"] = false
		s.must(t, http.StatusOK, "PUT", "/api/v1/service-types/"+id, body)
	})
	return id, body["name"].(string), code
}

const serviceImportHeader = "Nachname;Vorname;Geburtsdatum;Besuchsrhythmus;Dauer je Besuch (Minuten);Leistung"

// serviceImport is a client list with a service type column; the last names
// share a per-test prefix so the clients can be found and removed.
type serviceImport struct {
	prefix string
	rows   [][]string
}

func (c *serviceImport) add(serviceType string) {
	name := fmt.Sprintf("%s %d", c.prefix, len(c.rows)+1)
	c.rows = append(c.rows, []string{name, "Kunde", "01.02.1940", "wöchentlich 2x", "90", serviceType})
}

func (c *serviceImport) content() string { return csvFile(serviceImportHeader, c.rows) }

func (c *serviceImport) cleanup(t *testing.T, s *session) {
	t.Cleanup(func() {
		for _, client := range clientsNamed(t, s, c.prefix) {
			eraseRecord(t, s, "clients", client["id"].(string), fullName(client))
		}
	})
}

func serviceTypeNamed(t *testing.T, s *session, id string) string {
	t.Helper()
	for _, st := range s.must(t, http.StatusOK, "GET", "/api/v1/service-types", nil).items(t) {
		if st["id"] == id {
			return st["name"].(string)
		}
	}
	t.Fatalf("service type %s is not in the catalog", id)
	return ""
}

func setServiceTypeActive(t *testing.T, s *session, id string, active bool) {
	t.Helper()
	for _, st := range s.must(t, http.StatusOK, "GET", "/api/v1/service-types", nil).items(t) {
		if st["id"] == id {
			body := map[string]any{"active": active}
			for _, key := range []string{"code", "name", "category", "unit", "priceCents"} {
				body[key] = st[key]
			}
			s.must(t, http.StatusOK, "PUT", "/api/v1/service-types/"+id, body)
			return
		}
	}
	t.Fatalf("service type %s is not in the catalog", id)
}

// typedDemandClient creates an E2E client with a care demand of two weekly
// visits of 90 minutes and the service type; "" leaves the service type empty.
func (w *planWorld) typedDemandClient(t *testing.T, serviceTypeID string) string {
	t.Helper()
	client := newStoryClient()
	client["status"] = "active"
	var typeID any
	if serviceTypeID != "" {
		typeID = serviceTypeID
	}
	client["careDemand"] = demandWithType(2, 1, 90, typeID)
	return createStoryClient(t, w.office, client)["id"].(string)
}

// careBody is careSeriesBody without a service type: the office leaves the choice to the demand.
func (w *planWorld) careBody(employeeID, start string, weekdays ...int) map[string]any {
	body := w.careSeriesBody(employeeID, start, weekdays...)
	delete(body, "serviceTypeId")
	return body
}

func wantSeriesType(t *testing.T, res response, typeID string, count int) {
	t.Helper()
	series := res.items(t)
	if len(series) != count {
		t.Fatalf("answer %s, want %d series", res.body, count)
	}
	for _, s := range series {
		if s["serviceTypeId"] != typeID {
			t.Fatalf("series %v, want the service type %s", s, typeID)
		}
	}
}

func demandWithType(visits, intervalWeeks, minutes, serviceTypeID any) map[string]any {
	d := demand(visits, intervalWeeks, minutes)
	d["serviceTypeId"] = serviceTypeID
	return d
}

// storedDemandMap is the care demand of a client as the client page gets it.
func storedDemandMap(t *testing.T, s *session, clientID string) map[string]any {
	t.Helper()
	got, _ := storedDemand(t, s, clientID).(map[string]any)
	if got == nil {
		t.Fatalf("client %s has no care demand", clientID)
	}
	return got
}

// Scenarios of openspec/changes/bedarf-leistungsart: the care demand names a service type that its series take over.
func TestStoriesBedarfLeistungsart(t *testing.T) {
	// Story: betreuungsbedarf: Leistungsart erfassen
	t.Run("Leistungsart erfassen", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		me := office.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)
		id := createStoryClient(t, office, newStoryClient())["id"].(string)
		typeID := storyServiceType(t, office, "Alltagsbegleitung")

		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demandWithType(2, 1, 90, typeID))

		got := storedDemandMap(t, office, id)
		if got["serviceTypeId"] != typeID || got["serviceTypeName"] != serviceTypeNamed(t, office, typeID) ||
			got["serviceTypeActive"] != true || got["visits"] != float64(2) || got["minutes"] != float64(90) {
			t.Fatalf("care demand = %v, want rhythm, duration and the service type", got)
		}
		slot := firstCareSlotID(t, office, id)
		newest, _ := historyOf(t, office, "client_care_slot", slot)
		state := versionOf(t, office, "client_care_slot", slot, int(newest[0]["version"].(float64)))["state"].(map[string]any)
		if newest[0]["actorUserId"] != me["id"] || state["care_service_type_id"] != typeID {
			t.Fatalf("newest version = %v, state %v, want the editor and the new service type", newest[0], state)
		}
		// The client form carries the service type along with the rest of the demand.
		other := newStoryClient()
		other["careDemand"] = demandWithType(1, 2, 60, typeID)
		created := createStoryClient(t, office, other)
		if got := storedDemandMap(t, office, created["id"].(string)); got["serviceTypeId"] != typeID {
			t.Fatalf("created client demand = %v, want the service type", got)
		}
	})

	// Story: betreuungsbedarf: Leistungsart nachpflegen und entfernen
	t.Run("Leistungsart nachpflegen und entfernen", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		id := createStoryClient(t, office, newStoryClient())["id"].(string)
		typeID := storyServiceType(t, office, "Hauswirtschaft")
		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demandWithType(2, 1, 90, nil))

		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demandWithType(2, 1, 90, typeID))
		if got := storedDemandMap(t, office, id); got["serviceTypeId"] != typeID || got["visits"] != float64(2) || got["minutes"] != float64(90) {
			t.Fatalf("care demand = %v, want the service type with rhythm and duration unchanged", got)
		}

		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demandWithType(2, 1, 90, nil))
		want := map[string]any{"visits": float64(2), "intervalWeeks": float64(1), "minutes": float64(90), "staff": float64(1)}
		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, want) {
			t.Fatalf("care demand = %v, want %v without a service type", got, want)
		}
	})

	// Story: betreuungsbedarf: Nur Leistungen des Katalogs
	t.Run("Nur Leistungen des Katalogs", func(t *testing.T) {
		base := baseURL(t)
		office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		foreign := login(t, base, envOr("E2E_TENANT_B_EMAIL", "office@nahbar-essen.de"))
		id := createStoryClient(t, office, newStoryClient())["id"].(string)
		kept := storyServiceType(t, office, "Alltagsbegleitung")
		inactive := storyServiceType(t, office, "Gruppenangebot")
		setServiceTypeActive(t, office, inactive, false)
		foreignType := storyServiceType(t, foreign, "Fremde Leistung")
		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demandWithType(2, 1, 90, kept))
		before := storedDemand(t, office, id)

		for name, typeID := range map[string]string{"inactive": inactive, "foreign tenant": foreignType, "no uuid": "keine-leistung"} {
			res := office.send(t, "PUT", careDemandPath(id), demandWithType(2, 1, 90, typeID), nil)
			wantRefused(t, res, "careDemand.serviceTypeId")
			if got := res.object(t)["messages"].(map[string]any)["careDemand.serviceTypeId"]; got != catalogRefusal {
				t.Fatalf("message for %s = %q, want %q", name, got, catalogRefusal)
			}
		}
		client := newStoryClient()
		client["careDemand"] = demandWithType(2, 1, 90, inactive)
		wantRefused(t, office.send(t, "POST", "/api/v1/clients", client, nil), "careDemand.serviceTypeId")
		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, before) {
			t.Fatalf("care demand = %v after the refusals, want %v", got, before)
		}

		// A service type deactivated later may stay while the rest of the demand changes.
		setServiceTypeActive(t, office, kept, false)
		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demandWithType(1, 2, 120, kept))
		got := storedDemandMap(t, office, id)
		if got["serviceTypeId"] != kept || got["serviceTypeActive"] != false || got["minutes"] != float64(120) {
			t.Fatalf("care demand = %v, want the inactive service type kept with the new duration", got)
		}
	})

	// Story: betreuungsbedarf: Leistungsart importieren
	t.Run("Leistungsart importieren", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		alltagID, alltag, _ := storyServiceTypeNamed(t, office, "Alltagsbegleitung", "E"+rand.Text()[:6])
		hausID, haus, _ := storyServiceTypeNamed(t, office, "Hauswirtschaft", "E"+rand.Text()[:6])
		einzelID, _, einzelCode := storyServiceTypeNamed(t, office, "Einzelbetreuung", "EB"+rand.Text()[:4])
		list := &serviceImport{prefix: "E2E Leistung " + rand.Text()[:6]}
		list.add(alltag)
		list.add(strings.ToLower(haus))
		list.add(strings.ToLower(einzelCode))
		list.add("")
		list.cleanup(t, office)

		preview := importPreview(t, office, "clients", "kunden-leistung.csv", list.content(), nil, "").
			expectStatus(t, http.StatusOK).object(t)
		mapping := preview["mapping"].(map[string]any)
		if mapping["careServiceType"] != "Leistung" || preview["errorCount"] != 0.0 {
			t.Fatalf("preview mapping %v, errors %v, want the Leistung column mapped to the service type", mapping, preview["errors"])
		}
		importRun(t, office, "clients", "kunden-leistung.csv", list.content(), nil, "").expectStatus(t, http.StatusOK)

		for i, want := range []any{alltagID, hausID, einzelID, nil} {
			found := clientsNamed(t, office, fmt.Sprintf("%s %d", list.prefix, i+1))
			if len(found) != 1 {
				t.Fatalf("clients named %s %d: %v, want the one imported", list.prefix, i+1, found)
			}
			got, _ := found[0]["careDemand"].(map[string]any)
			if got == nil || got["serviceTypeId"] != want || got["visits"] != float64(2) {
				t.Fatalf("row %d: care demand %v, want service type %v with the rhythm", i+1, found[0]["careDemand"], want)
			}
		}
	})

	// Story: betreuungsbedarf: Unbekannte Leistungsart im Import
	t.Run("Unbekannte Leistungsart im Import", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		_, known, _ := storyServiceTypeNamed(t, office, "Alltagsbegleitung", "E"+rand.Text()[:6])
		inactiveID, inactive, _ := storyServiceTypeNamed(t, office, "Gruppenangebot", "E"+rand.Text()[:6])
		setServiceTypeActive(t, office, inactiveID, false)
		list := &serviceImport{prefix: "E2E Leistung " + rand.Text()[:6]}
		for _, value := range []string{known, known, known, known, "Gartenpflege"} {
			list.add(value)
		}
		list.cleanup(t, office)

		preview := importPreview(t, office, "clients", "kunden-leistung.csv", list.content(), nil, "").
			expectStatus(t, http.StatusOK).object(t)
		issue := issueAt(t, preview, 5)
		if issue["column"] != "Leistung" || issue["reason"] != "Leistungsart „Gartenpflege“ nicht gefunden" || preview["errorCount"] != 1.0 {
			t.Fatalf("preview %v, want only row 5 refused with the unknown service type", preview)
		}
		res := importRun(t, office, "clients", "kunden-leistung.csv", list.content(), nil, "").
			expectStatus(t, http.StatusUnprocessableEntity).object(t)
		if issueAt(t, res, 5) == nil || res["errorRows"] != 1.0 {
			t.Fatalf("answer %v, want row 5 refused", res)
		}
		if created := clientsNamed(t, office, list.prefix); len(created) != 0 {
			t.Fatalf("a refused import created %d clients", len(created))
		}

		// An inactive service type is as unknown as one that is not in the catalog.
		list = &serviceImport{prefix: "E2E Leistung " + rand.Text()[:6]}
		list.add(inactive)
		list.cleanup(t, office)
		res = importRun(t, office, "clients", "kunden-leistung.csv", list.content(), nil, "").
			expectStatus(t, http.StatusUnprocessableEntity).object(t)
		if issue := issueAt(t, res, 1); issue == nil || issue["column"] != "Leistung" {
			t.Fatalf("answer %v, want the inactive service type refused", res)
		}
	})

	// Story: betreuungsbedarf: Serien übernehmen die Leistungsart
	t.Run("Serien übernehmen die Leistungsart", func(t *testing.T) {
		w := newPlanWorld(t)
		alltag := storyServiceType(t, w.office, "Alltagsbegleitung")
		id := w.typedDemandClient(t, alltag)
		petra := w.employee(t, "E2E Team")
		entry := openEntry(t, w.office, w.demandWeek(), id)
		if entry == nil || entry["serviceTypeId"] != alltag || entry["serviceTypeName"] != serviceTypeNamed(t, w.office, alltag) {
			t.Fatalf("open demand = %v, want the service type of the demand", entry)
		}

		res := w.planDemand(t, w.office, id, w.careBody(petra, "10:00", 1, 4))

		res.expectStatus(t, http.StatusCreated)
		wantSeriesType(t, res, alltag, 2)
		// A later change of the demand leaves the series alone.
		other := storyServiceType(t, w.office, "Hauswirtschaft")
		w.office.must(t, http.StatusOK, "PUT", careDemandPath(id), demandWithType(2, 1, 90, other))
		for _, s := range w.office.must(t, http.StatusOK, "GET", "/api/v1/assignments?clientId="+id, nil).items(t) {
			if s["serviceTypeId"] != alltag {
				t.Fatalf("series %v changed with the demand, want %s", s, alltag)
			}
		}
	})

	// Story: betreuungsbedarf: Abweichende Leistung beim Einplanen
	t.Run("Abweichende Leistung beim Einplanen", func(t *testing.T) {
		w := newPlanWorld(t)
		alltag := storyServiceType(t, w.office, "Alltagsbegleitung")
		hauswirtschaft := storyServiceType(t, w.office, "Hauswirtschaft")
		id := w.typedDemandClient(t, alltag)
		petra := w.employee(t, "E2E Team")
		body := w.careBody(petra, "10:00", 1)
		body["serviceTypeId"] = hauswirtschaft

		res := w.planDemand(t, w.office, id, body)

		res.expectStatus(t, http.StatusCreated)
		wantSeriesType(t, res, hauswirtschaft, 1)
		if got := storedDemandMap(t, w.office, id); got["serviceTypeId"] != alltag {
			t.Fatalf("care demand = %v, want the service type unchanged", got)
		}
		wantCoverage(t, openEntry(t, w.office, w.demandWeek(), id), 1, 2, 90, 180.0)
		// The missing visit keeps the service type of the demand.
		rest := w.planDemand(t, w.office, id, w.careBody(petra, "10:00", 4))
		rest.expectStatus(t, http.StatusCreated)
		wantSeriesType(t, rest, alltag, 1)
	})

	// Story: betreuungsbedarf: Einplanen ohne Leistungsart am Bedarf
	t.Run("Einplanen ohne Leistungsart am Bedarf", func(t *testing.T) {
		w := newPlanWorld(t)
		id := w.typedDemandClient(t, "")
		petra := w.employee(t, "E2E Team")
		if entry := openEntry(t, w.office, w.demandWeek(), id); entry == nil || entry["serviceTypeId"] != nil || entry["serviceTypeName"] != nil {
			t.Fatalf("open demand = %v, want no service type", entry)
		}

		res := w.planDemand(t, w.office, id, w.careBody(petra, "10:00", 1))

		if res.status != http.StatusUnprocessableEntity || res.object(t)["error"] != "Bitte eine Leistung wählen" {
			t.Fatalf("answer %d %s, want 422 \"Bitte eine Leistung wählen\"", res.status, res.body)
		}
		wantCoverage(t, openEntry(t, w.office, w.demandWeek(), id), 0, 2, 0, 180.0)
	})

	// Story: betreuungsbedarf: Inaktive Leistungsart am Bedarf
	t.Run("Inaktive Leistungsart am Bedarf", func(t *testing.T) {
		w := newPlanWorld(t)
		alltag := storyServiceType(t, w.office, "Alltagsbegleitung")
		other := storyServiceType(t, w.office, "Hauswirtschaft")
		id := w.typedDemandClient(t, alltag)
		petra := w.employee(t, "E2E Team")
		setServiceTypeActive(t, w.office, alltag, false)

		if got := storedDemandMap(t, w.office, id); got["serviceTypeId"] != alltag || got["serviceTypeActive"] != false {
			t.Fatalf("care demand = %v, want the inactive service type shown", got)
		}
		res := w.planDemand(t, w.office, id, w.careBody(petra, "10:00", 1))
		if res.status != http.StatusUnprocessableEntity || res.object(t)["error"] != "Bitte eine Leistung wählen" {
			t.Fatalf("answer %d %s, want 422 without a service type", res.status, res.body)
		}

		body := w.careBody(petra, "10:00", 1)
		body["serviceTypeId"] = other
		res = w.planDemand(t, w.office, id, body)
		res.expectStatus(t, http.StatusCreated)
		wantSeriesType(t, res, other, 1)
	})

	// Story: betreuungsbedarf: Leistungsart im offenen Bedarf
	t.Run("Leistungsart im offenen Bedarf", func(t *testing.T) {
		// The filter and the export of the column are checked by open_demand_test.dart.
		w := newPlanWorld(t)
		alltag := storyServiceType(t, w.office, "Alltagsbegleitung")
		haus := storyServiceType(t, w.office, "Hauswirtschaft")
		withAlltag, withHaus, without := w.typedDemandClient(t, alltag), w.typedDemandClient(t, haus), w.typedDemandClient(t, "")

		for id, want := range map[string]any{withAlltag: alltag, withHaus: haus, without: nil} {
			entry := openEntry(t, w.office, w.demandWeek(), id)
			if entry == nil || entry["serviceTypeId"] != want {
				t.Fatalf("open demand = %v, want service type %v", entry, want)
			}
			if want != nil && entry["serviceTypeName"] != serviceTypeNamed(t, w.office, want.(string)) {
				t.Fatalf("open demand = %v, want the name of %v", entry, want)
			}
		}
	})
}
