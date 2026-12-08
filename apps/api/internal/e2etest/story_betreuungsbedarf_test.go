//go:build e2e

package e2etest

import (
	"net/http"
	"reflect"
	"testing"
)

const careDemandMinutesMessage = "Die Dauer je Besuch muss zwischen 15 und 600 Minuten liegen"

func careDemandPath(clientID string) string { return "/api/v1/clients/" + clientID + "/care-demand" }

func demand(visits, intervalWeeks, minutes any) map[string]any {
	return map[string]any{"visits": visits, "intervalWeeks": intervalWeeks, "minutes": minutes}
}

// storedDemand reads the care demand of a client as the client page gets it.
func storedDemand(t *testing.T, s *session, clientID string) any {
	t.Helper()
	return s.must(t, http.StatusOK, "GET", "/api/v1/clients/"+clientID, nil).object(t)["careDemand"]
}

// wantRefused checks a 422 that names the field and shows its German reason.
func wantRefused(t *testing.T, res response, field string) {
	t.Helper()
	if res.status != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, want 422: %s", res.status, res.body)
	}
	body := res.object(t)
	fields, _ := body["fields"].(map[string]any)
	messages, _ := body["messages"].(map[string]any)
	if fields[field] == nil || messages[field] == nil {
		t.Fatalf("answer %v, want field %s with a German message", body, field)
	}
}

// Scenarios of openspec/changes/betreuungsbedarf: series that run every other week.
func TestStoriesVierzehntaegigeSerien(t *testing.T) {
	// Story: vierzehntaegige-serien: 14-tägige Serie anlegen
	t.Run("14-tägige Serie anlegen", func(t *testing.T) {
		pending(t, "Serien kennen nur den wöchentlichen Rhythmus (betreuungsbedarf, Task 1.2)")
	})

	// Story: vierzehntaegige-serien: Startwoche bestimmt die Wochen
	t.Run("Startwoche bestimmt die Wochen", func(t *testing.T) {
		pending(t, "Serien kennen nur den wöchentlichen Rhythmus (betreuungsbedarf, Task 1.2)")
	})

	// Story: vierzehntaegige-serien: Wochenansicht in der freien Woche
	t.Run("Wochenansicht in der freien Woche", func(t *testing.T) {
		pending(t, "Serien kennen nur den wöchentlichen Rhythmus (betreuungsbedarf, Task 1.2)")
	})

	// Story: vierzehntaegige-serien: Bestehende Serien bleiben wöchentlich
	t.Run("Bestehende Serien bleiben wöchentlich", func(t *testing.T) {
		pending(t, "Serien kennen nur den wöchentlichen Rhythmus (betreuungsbedarf, Task 1.2)")
	})

	// Story: vierzehntaegige-serien: Serie ab einem Datum ändern
	t.Run("Serie ab einem Datum ändern", func(t *testing.T) {
		pending(t, "Serien kennen nur den wöchentlichen Rhythmus (betreuungsbedarf, Task 1.2)")
	})

	// Story: vierzehntaegige-serien: Von wöchentlich auf 14-tägig umstellen
	t.Run("Von wöchentlich auf 14-tägig umstellen", func(t *testing.T) {
		pending(t, "Serien kennen nur den wöchentlichen Rhythmus (betreuungsbedarf, Task 1.2)")
	})

	// Story: vierzehntaegige-serien: Abwechselnde Serien ohne Doppelbelegung
	t.Run("Abwechselnde Serien ohne Doppelbelegung", func(t *testing.T) {
		pending(t, "Konfliktprüfung kennt keine 14-tägigen Serien (betreuungsbedarf, Task 1.3)")
	})

	// Story: vierzehntaegige-serien: Doppelbelegung in derselben Woche
	t.Run("Doppelbelegung in derselben Woche", func(t *testing.T) {
		pending(t, "Konfliktprüfung kennt keine 14-tägigen Serien (betreuungsbedarf, Task 1.3)")
	})

	// Story: vierzehntaegige-serien: Urlaub in der freien Woche
	t.Run("Urlaub in der freien Woche", func(t *testing.T) {
		pending(t, "Konfliktprüfung kennt keine 14-tägigen Serien (betreuungsbedarf, Task 1.3)")
	})

	// Story: vierzehntaegige-serien: Plan mit 14-tägiger Serie veröffentlichen
	t.Run("Plan mit 14-tägiger Serie veröffentlichen", func(t *testing.T) {
		pending(t, "Konfliktprüfung kennt keine 14-tägigen Serien (betreuungsbedarf, Task 1.3)")
	})

	// Story: vierzehntaegige-serien: Vertretung für einen 14-tägigen Besuch
	t.Run("Vertretung für einen 14-tägigen Besuch", func(t *testing.T) {
		pending(t, "Konfliktprüfung kennt keine 14-tägigen Serien (betreuungsbedarf, Task 1.3)")
	})
}

// Scenarios of openspec/changes/betreuungsbedarf: the care demand on the client,
// its import from testdata/matthias/matthias-testdaten-besuchsrhythmus.xlsx,
// the open demand in planning and turning it into series.
func TestStoriesBetreuungsbedarf(t *testing.T) {
	// Story: betreuungsbedarf: Bedarf erfassen
	t.Run("Bedarf erfassen", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		me := office.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)
		id := createStoryClient(t, office, newStoryClient())["id"].(string)

		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(2, 1, 90))

		want := map[string]any{"visits": float64(2), "intervalWeeks": float64(1), "minutes": float64(90)}
		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, want) {
			t.Fatalf("care demand = %v, want %v", got, want)
		}
		newest, _ := historyOf(t, office, "client", id)
		detail := versionOf(t, office, "client", id, int(newest[0]["version"].(float64)))
		state := detail["state"].(map[string]any)
		if newest[0]["actorUserId"] != me["id"] || state["care_visits"] != float64(2) ||
			state["care_interval_weeks"] != float64(1) || state["care_minutes"] != float64(90) {
			t.Fatalf("newest version = %v, state %v, want the editor and the new values", newest[0], state)
		}
	})

	// Story: betreuungsbedarf: Bedarf ändern und entfernen
	t.Run("Bedarf ändern und entfernen", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		id := createStoryClient(t, office, newStoryClient())["id"].(string)
		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(2, 1, 90))

		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(1, 2, 120))
		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, map[string]any{"visits": float64(1), "intervalWeeks": float64(2), "minutes": float64(120)}) {
			t.Fatalf("care demand = %v, want 14-tägig with 120 minutes", got)
		}

		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(1, 2, nil))
		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, map[string]any{"visits": float64(1), "intervalWeeks": float64(2), "minutes": nil}) {
			t.Fatalf("care demand = %v, want 14-tägig with the duration missing", got)
		}
	})

	// Story: betreuungsbedarf: Unplausible Dauer
	t.Run("Unplausible Dauer", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		id := createStoryClient(t, office, newStoryClient())["id"].(string)
		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(2, 1, 90))
		kept := storedDemand(t, office, id)

		for _, minutes := range []int{10, 601} {
			res := office.send(t, "PUT", careDemandPath(id), demand(2, 1, minutes), nil)
			wantRefused(t, res, "careDemand.minutes")
			if got := res.object(t)["messages"].(map[string]any)["careDemand.minutes"]; got != careDemandMinutesMessage {
				t.Fatalf("message for %d minutes = %q, want %q", minutes, got, careDemandMinutesMessage)
			}
		}
		client := newStoryClient()
		client["careDemand"] = demand(nil, nil, 10)
		wantRefused(t, office.send(t, "POST", "/api/v1/clients", client, nil), "careDemand.minutes")
		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, kept) {
			t.Fatalf("care demand = %v after the refusals, want %v", got, kept)
		}
	})

	// Story: betreuungsbedarf: Unzulässiger Rhythmus
	t.Run("Unzulässiger Rhythmus", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		id := createStoryClient(t, office, newStoryClient())["id"].(string)
		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(2, 1, 90))
		kept := storedDemand(t, office, id)

		for _, rhythm := range [][2]any{{2, 2}, {8, 1}, {0, 1}, {1, 3}, {1, nil}, {nil, 1}} {
			wantRefused(t, office.send(t, "PUT", careDemandPath(id), demand(rhythm[0], rhythm[1], 90), nil), "careDemand.rhythm")
		}
		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, kept) {
			t.Fatalf("care demand = %v after the refusals, want %v", got, kept)
		}
	})

	// Story: betreuungsbedarf: Kunde ohne Bedarf
	t.Run("Kunde ohne Bedarf", func(t *testing.T) {
		office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		id := createStoryClient(t, office, newStoryClient())["id"].(string)

		page := office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+id, nil).object(t)
		if value, present := page["careDemand"]; !present || value != nil {
			t.Fatalf("client without demand = %v, want careDemand null", page)
		}
		pending(t, "Der Kunde fehlt im offenen Bedarf, die Liste fehlt noch (betreuungsbedarf, Task 6.1)")
	})

	// Story: betreuungsbedarf: Matthias' Kundenliste mit Bedarf
	t.Run("Matthias' Kundenliste mit Bedarf", func(t *testing.T) {
		pending(t, "der Kundenimport kennt Besuchsrhythmus und Dauer noch nicht (betreuungsbedarf, Task 4.2)")
	})

	// Story: betreuungsbedarf: Schreibweisen des Rhythmus
	t.Run("Schreibweisen des Rhythmus", func(t *testing.T) {
		pending(t, "der Kundenimport kennt Besuchsrhythmus und Dauer noch nicht (betreuungsbedarf, Task 4.2)")
	})

	// Story: betreuungsbedarf: Unbekannter Rhythmus
	t.Run("Unbekannter Rhythmus", func(t *testing.T) {
		pending(t, "der Kundenimport kennt Besuchsrhythmus und Dauer noch nicht (betreuungsbedarf, Task 4.2)")
	})

	// Story: betreuungsbedarf: Unplausible Dauer im Import
	t.Run("Unplausible Dauer im Import", func(t *testing.T) {
		pending(t, "der Kundenimport kennt Besuchsrhythmus und Dauer noch nicht (betreuungsbedarf, Task 4.2)")
	})

	// Story: betreuungsbedarf: Fehlende Angaben im Import
	t.Run("Fehlende Angaben im Import", func(t *testing.T) {
		pending(t, "der Kundenimport kennt Besuchsrhythmus und Dauer noch nicht (betreuungsbedarf, Task 4.2)")
	})

	// Story: betreuungsbedarf: Ungeplanter Kunde erscheint
	t.Run("Ungeplanter Kunde erscheint", func(t *testing.T) {
		pending(t, "die Liste des offenen Bedarfs fehlt (betreuungsbedarf, Task 6.1)")
	})

	// Story: betreuungsbedarf: 14-tägiger Bedarf zählt halb
	t.Run("14-tägiger Bedarf zählt halb", func(t *testing.T) {
		pending(t, "die Liste des offenen Bedarfs fehlt (betreuungsbedarf, Task 6.1)")
	})

	// Story: betreuungsbedarf: Teilweise gedeckter Bedarf
	t.Run("Teilweise gedeckter Bedarf", func(t *testing.T) {
		pending(t, "die Liste des offenen Bedarfs fehlt (betreuungsbedarf, Task 6.1)")
	})

	// Story: betreuungsbedarf: Zu kurze Serie
	t.Run("Zu kurze Serie", func(t *testing.T) {
		pending(t, "die Liste des offenen Bedarfs fehlt (betreuungsbedarf, Task 6.1)")
	})

	// Story: betreuungsbedarf: Liste aktualisiert sich
	t.Run("Liste aktualisiert sich", func(t *testing.T) {
		pending(t, "die Liste des offenen Bedarfs fehlt (betreuungsbedarf, Task 6.1)")
	})

	// Story: betreuungsbedarf: Bedarf ohne Dauer
	t.Run("Bedarf ohne Dauer", func(t *testing.T) {
		pending(t, "die Liste des offenen Bedarfs fehlt (betreuungsbedarf, Task 6.1)")
	})

	// Story: betreuungsbedarf: Inaktive Kunden fehlen
	t.Run("Inaktive Kunden fehlen", func(t *testing.T) {
		pending(t, "die Liste des offenen Bedarfs fehlt (betreuungsbedarf, Task 6.1)")
	})

	// Story: betreuungsbedarf: Zwei Wochentage einplanen
	t.Run("Zwei Wochentage einplanen", func(t *testing.T) {
		pending(t, "Bedarf lässt sich noch nicht in Serien einplanen (betreuungsbedarf, Task 7.1)")
	})

	// Story: betreuungsbedarf: 14-tägigen Bedarf einplanen
	t.Run("14-tägigen Bedarf einplanen", func(t *testing.T) {
		pending(t, "Bedarf lässt sich noch nicht in Serien einplanen (betreuungsbedarf, Task 7.1)")
	})

	// Story: betreuungsbedarf: Vorschläge für die Betreuungskraft
	t.Run("Vorschläge für die Betreuungskraft", func(t *testing.T) {
		pending(t, "Bedarf lässt sich noch nicht in Serien einplanen (betreuungsbedarf, Task 7.1)")
	})

	// Story: betreuungsbedarf: Konflikt verhindert alle Serien
	t.Run("Konflikt verhindert alle Serien", func(t *testing.T) {
		pending(t, "Bedarf lässt sich noch nicht in Serien einplanen (betreuungsbedarf, Task 7.1)")
	})

	// Story: betreuungsbedarf: Mehr Wochentage als Bedarf
	t.Run("Mehr Wochentage als Bedarf", func(t *testing.T) {
		pending(t, "Bedarf lässt sich noch nicht in Serien einplanen (betreuungsbedarf, Task 7.1)")
	})

	// Story: betreuungsbedarf: Bedarf auf zwei Betreuungskräfte verteilen
	t.Run("Bedarf auf zwei Betreuungskräfte verteilen", func(t *testing.T) {
		pending(t, "Bedarf lässt sich noch nicht in Serien einplanen (betreuungsbedarf, Task 7.1)")
	})

	// Story: betreuungsbedarf: Teamleitung pflegt den Bedarf
	t.Run("Teamleitung pflegt den Bedarf", func(t *testing.T) {
		base := baseURL(t)
		office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		teamlead := login(t, base, envOr("E2E_TEAMLEAD_EMAIL", "team@matthias.de"))
		client := newStoryClient()
		id := createStoryClient(t, office, client)["id"].(string)
		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(2, 1, 90))

		teamlead.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(2, 1, 120))

		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, map[string]any{"visits": float64(2), "intervalWeeks": float64(1), "minutes": float64(120)}) {
			t.Fatalf("care demand = %v, want 120 minutes", got)
		}
		teamlead.must(t, http.StatusForbidden, "PUT", "/api/v1/clients/"+id, map[string]any{"phone": "0211 555555"})
	})

	// Story: betreuungsbedarf: Betreuungskraft ohne Zugriff
	t.Run("Betreuungskraft ohne Zugriff", func(t *testing.T) {
		base := baseURL(t)
		office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		field := login(t, base, envOr("E2E_FIELD_EMAIL", "feld@matthias.de"))
		id := createStoryClient(t, office, newStoryClient())["id"].(string)
		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(2, 1, 90))

		field.must(t, http.StatusForbidden, "PUT", careDemandPath(id), demand(1, 1, 60))

		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, map[string]any{"visits": float64(2), "intervalWeeks": float64(1), "minutes": float64(90)}) {
			t.Fatalf("care demand = %v, want it unchanged", got)
		}
		pending(t, "Petra ruft den offenen Bedarf ab, die Liste fehlt noch (betreuungsbedarf, Task 6.1)")
	})

	// Story: betreuungsbedarf: Kundin sieht ihren Bedarf
	t.Run("Kundin sieht ihren Bedarf", func(t *testing.T) {
		base := baseURL(t)
		office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
		customer := login(t, base, envOr("E2E_CLIENT_EMAIL", "kunde@matthias.de"))
		own := customer.must(t, http.StatusOK, "GET", "/api/v1/clients", nil).items(t)
		if len(own) != 1 {
			t.Fatalf("clients of the customer login = %v, want only the own record", own)
		}
		id := own[0]["id"].(string)
		t.Cleanup(func() { office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(nil, nil, nil)) })
		office.must(t, http.StatusOK, "PUT", careDemandPath(id), demand(2, 1, 90))

		want := map[string]any{"visits": float64(2), "intervalWeeks": float64(1), "minutes": float64(90)}
		if got := storedDemand(t, customer, id); !reflect.DeepEqual(got, want) {
			t.Fatalf("care demand in the customer's own data = %v, want %v", got, want)
		}
		customer.must(t, http.StatusForbidden, "PUT", careDemandPath(id), demand(1, 1, 60))
		customer.must(t, http.StatusForbidden, "PUT", "/api/v1/clients/"+id, map[string]any{"careDemand": demand(1, 1, 60)})
		if got := storedDemand(t, office, id); !reflect.DeepEqual(got, want) {
			t.Fatalf("care demand = %v after the refused changes, want %v", got, want)
		}
	})

	// Story: betreuungsbedarf: Teamleitung plant nur ihr Team ein
	t.Run("Teamleitung plant nur ihr Team ein", func(t *testing.T) {
		pending(t, "Bedarf lässt sich noch nicht in Serien einplanen (betreuungsbedarf, Task 7.1)")
	})
}
