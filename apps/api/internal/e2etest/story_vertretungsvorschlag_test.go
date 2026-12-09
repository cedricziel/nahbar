//go:build e2e

package e2etest

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestStoriesVertretungsvorschlag(t *testing.T) {
	w := newPlanWorld(t)

	// Story: vertretungsvorschlag: Betroffene Einsätze sofort sichtbar
	t.Run("Betroffene Einsätze sofort sichtbar", func(t *testing.T) {
		employee := w.employee(t, "E2E Team")
		first := w.plan(t, w.client(t)["id"].(string), employee, "08:00", "09:00")
		second := w.plan(t, w.client(t)["id"].(string), employee, "09:00", "10:00")
		cancelled := w.plan(t, w.client(t)["id"].(string), employee, "10:00", "11:00")
		w.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+cancelled["id"].(string)+"/cancel",
			map[string]any{"status": "missed", "reason": e2ePrefix + " Absage"})

		sick := w.office.must(t, http.StatusCreated, "POST", "/api/v1/absences", map[string]any{
			"employeeId": employee, "type": "sick", "startDate": day(w.day), "endDate": day(w.day), "note": e2ePrefix,
		}).object(t)
		t.Cleanup(func() {
			w.office.must(t, http.StatusOK, "POST", "/api/v1/absences/"+sick["id"].(string)+"/cancel", map[string]any{})
		})

		list := w.office.must(t, http.StatusOK, "GET", "/api/v1/absences/"+sick["id"].(string)+"/affected-visits", nil).items(t)
		if len(list) != 2 || list[0]["id"] != first["id"] || list[1]["id"] != second["id"] {
			t.Fatalf("affected visits %v, want %v then %v and not the cancelled one", list, first["id"], second["id"])
		}
		for _, v := range list {
			if v["clientName"] == "" || v["serviceName"] == "" || v["plannedStart"] == "" {
				t.Fatalf("affected visit %v lacks client, service or time", v)
			}
		}
	})

	// Story: vertretungsvorschlag: Wünsche am Kunden speichern
	t.Run("Wünsche am Kunden speichern", func(t *testing.T) {
		client := w.client(t)
		clientID := client["id"].(string)
		anna := w.employee(t, "E2E Team")
		ben := w.employee(t, "E2E Team")

		w.office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+clientID, map[string]any{
			"substituteWanted": true, "preferredEmployeeIds": []string{anna}, "excludedEmployeeIds": []string{ben},
		})
		stored := w.office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+clientID, nil).object(t)
		if stored["substituteWanted"] != true ||
			!sameIDs(stored["preferredEmployeeIds"], anna) || !sameIDs(stored["excludedEmployeeIds"], ben) {
			t.Fatalf("client wishes = %v, want true, %s preferred and %s excluded", stored, anna, ben)
		}

		// The same client fetched by a carer shows no wishes at all; a carer may
		// not read client master data.
		w.petra.must(t, http.StatusForbidden, "GET", "/api/v1/clients/"+clientID, nil)
		if body := w.petra.send(t, "GET", "/api/v1/clients/"+clientID, nil, nil).body; strings.Contains(string(body), "preferredEmployeeIds") {
			t.Fatalf("carer saw substitute wishes: %s", body)
		}
		// A team lead may read the client but not edit it; the wishes stay hidden.
		hidden := w.nicole.must(t, http.StatusOK, "GET", "/api/v1/clients/"+clientID, nil).object(t)
		if _, ok := hidden["preferredEmployeeIds"]; ok {
			t.Fatalf("team lead saw substitute wishes: %v", hidden)
		}
	})

	// Story: vertretungsvorschlag: Betreuungskräfte sehen die Wünsche nicht
	t.Run("Betreuungskräfte sehen die Wünsche nicht", func(t *testing.T) {
		h := newHinweisWorld(t, w, true)
		anna := w.employee(t, h.f.team)
		ben := w.employee(t, h.f.team)
		w.office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+h.f.clientID, map[string]any{
			"substituteWanted": true, "preferredEmployeeIds": []string{anna}, "excludedEmployeeIds": []string{ben},
		})

		// Every route that carries the client to Petra, whether she may call it or not.
		for _, path := range []string{
			"/api/v1/clients/" + h.f.clientID,
			"/api/v1/clients?query=" + url.QueryEscape(h.f.clientName),
			"/api/v1/visits/" + h.visit.id,
			"/api/v1/visits?clientId=" + h.f.clientID,
		} {
			body := string(h.petra.send(t, "GET", path, nil, nil).body)
			for _, wish := range []string{"preferredEmployeeIds", "excludedEmployeeIds", "substituteWanted", anna, ben} {
				if strings.Contains(body, wish) {
					t.Fatalf("GET %s shows Petra %q: %s", path, wish, body)
				}
			}
		}
		if own := h.petra.must(t, http.StatusOK, "GET", "/api/v1/visits/"+h.visit.id, nil).object(t); own["clientName"] == nil {
			t.Fatalf("Petra's visit lacks the client, so the check above proves nothing: %v", own)
		}
	})

	// Story: vertretungsvorschlag: Bevorzugt und ausgeschlossen zugleich
	t.Run("Bevorzugt und ausgeschlossen zugleich", func(t *testing.T) {
		clientID := w.client(t)["id"].(string)
		anna := w.employee(t, "E2E Team")
		ben := w.employee(t, "E2E Team")
		w.office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+clientID, map[string]any{
			"substituteWanted": true, "preferredEmployeeIds": []string{anna}, "excludedEmployeeIds": []string{ben},
		})

		res := w.office.send(t, "PUT", "/api/v1/clients/"+clientID, map[string]any{
			"preferredEmployeeIds": []string{anna}, "excludedEmployeeIds": []string{anna},
		}, nil)
		if res.status != http.StatusUnprocessableEntity {
			t.Fatalf("overlap: status %d, want 422: %s", res.status, res.body)
		}
		out := res.object(t)
		fields, _ := out["fields"].(map[string]any)
		messages, _ := out["messages"].(map[string]any)
		if fields["excludedEmployeeIds"] != "duplicate" {
			t.Fatalf("overlap answer = %v, want a duplicate at excludedEmployeeIds", out)
		}
		if text, _ := messages["excludedEmployeeIds"].(string); !strings.Contains(text, "bevorzugt") {
			t.Fatalf("overlap message = %v, want German wording", out["messages"])
		}

		stored := w.office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+clientID, nil).object(t)
		if !sameIDs(stored["preferredEmployeeIds"], anna) || !sameIDs(stored["excludedEmployeeIds"], ben) {
			t.Fatalf("wishes after refusal = %v, want the previous ones unchanged", stored)
		}
	})

	// Story: vertretungsvorschlag: Nur verfügbare Vertretungen
	t.Run("Nur verfügbare Vertretungen", func(t *testing.T) {
		world := newSubstituteWorld(t, w)
		anna := w.employee(t, world.team)
		ben := w.employee(t, world.team)
		clara := w.employee(t, world.team)
		dora := w.employee(t, world.team)
		w.plan(t, world.clientID, ben, "09:00", "10:00")
		absence := w.office.must(t, http.StatusCreated, "POST", "/api/v1/absences", map[string]any{
			"employeeId": clara, "type": "vacation", "startDate": day(w.day), "endDate": day(w.day), "note": e2ePrefix,
		}).object(t)
		t.Cleanup(func() {
			w.office.must(t, http.StatusOK, "POST", "/api/v1/absences/"+absence["id"].(string)+"/cancel", map[string]any{})
		})
		w.office.must(t, http.StatusOK, "POST", "/api/v1/absences/"+absence["id"].(string)+"/approve", map[string]any{})
		w.office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+dora, map[string]any{"exitDate": day(w.day.AddDate(0, -1, 0))})

		items := world.suggestions(t)
		if len(items) != 1 || items[0]["employeeId"] != anna {
			t.Fatalf("suggestions = %v, want only Anna", items)
		}
	})

	// Story: vertretungsvorschlag: Bevorzugte Vertretung steht oben
	t.Run("Bevorzugte Vertretung steht oben", func(t *testing.T) {
		world := newSubstituteWorld(t, w)
		emil := w.employee(t, world.team)
		fiona := w.employee(t, world.team)
		world.completeVisits(t, fiona, 5)
		world.wish(t, map[string]any{"preferredEmployeeIds": []string{emil}})

		items := world.suggestions(t)
		if len(items) != 2 || items[0]["employeeId"] != emil || items[1]["employeeId"] != fiona {
			t.Fatalf("suggestions = %v, want Emil then Fiona", items)
		}
		if reasons := stringsOf(items[0]["reasons"]); len(reasons) == 0 || reasons[0] != "bevorzugt" {
			t.Fatalf("Emil's reasons = %v, want bevorzugt", items[0]["reasons"])
		}
	})

	// Story: vertretungsvorschlag: Bekannte Betreuungskraft steht vor Unbekannten
	t.Run("Bekannte Betreuungskraft steht vor Unbekannten", func(t *testing.T) {
		world := newSubstituteWorld(t, w)
		gerda := w.employee(t, world.team)
		hans := w.employee(t, world.team)
		ines := w.employee(t, world.team)
		world.completeVisits(t, gerda, 5)
		world.completeVisits(t, hans, 2)

		items := world.suggestions(t)
		if len(items) != 3 || items[0]["employeeId"] != gerda || items[1]["employeeId"] != hans || items[2]["employeeId"] != ines {
			t.Fatalf("suggestions = %v, want Gerda, Hans, Ines", items)
		}
		if reasons := stringsOf(items[0]["reasons"]); len(reasons) == 0 || reasons[0] != "war 5-mal bei diesem Kunden" {
			t.Fatalf("Gerda's reasons = %v", items[0]["reasons"])
		}
		if reasons := stringsOf(items[1]["reasons"]); len(reasons) == 0 || reasons[0] != "war 2-mal bei diesem Kunden" {
			t.Fatalf("Hans's reasons = %v", items[1]["reasons"])
		}
	})

	// Story: vertretungsvorschlag: Ausgeschlossene werden nie vorgeschlagen
	t.Run("Ausgeschlossene werden nie vorgeschlagen", func(t *testing.T) {
		world := newSubstituteWorld(t, w)
		ben := w.employee(t, world.team)
		world.wish(t, map[string]any{"excludedEmployeeIds": []string{ben}})

		answer := world.suggestionAnswer(t)
		if items, _ := answer["items"].([]any); len(items) != 0 || answer["hint"] != "Keine Vertretung verfügbar" {
			t.Fatalf("suggestions = %v, want none and the hint", answer)
		}
	})

	// Story: vertretungsvorschlag: Ausgeschlossene manuell zuweisen
	t.Run("Ausgeschlossene manuell zuweisen", func(t *testing.T) {
		world := newSubstituteWorld(t, w)
		ben := w.employee(t, world.team)
		world.wish(t, map[string]any{"excludedEmployeeIds": []string{ben}})

		out := w.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+world.visitID+"/substitute",
			map[string]any{"employeeId": ben}).object(t)
		if visit := out["visit"].(map[string]any); visit["employeeId"] != ben {
			t.Fatalf("visit after assignment = %v, want Ben", visit)
		}
		if warnings := stringsOf(out["warnings"]); !contains(warnings, "Der Kunde möchte diese Betreuungskraft nicht") {
			t.Fatalf("warnings = %v, want the client's exclusion", warnings)
		}
	})

	// Story: vertretungsvorschlag: Vertretung nicht gewünscht
	t.Run("Vertretung nicht gewünscht", func(t *testing.T) {
		world := newSubstituteWorld(t, w)
		world.wish(t, map[string]any{"substituteWanted": false})

		answer := world.suggestionAnswer(t)
		if items, _ := answer["items"].([]any); len(items) != 0 || answer["hint"] != "Kunde wünscht keine Vertretung" {
			t.Fatalf("suggestions = %v, want none and the client's wish", answer)
		}
	})

	// Story: vertretungsvorschlag: Vertretung informiert die Mitarbeitenden
	t.Run("Vertretung informiert die Mitarbeitenden", func(t *testing.T) {
		h := newHinweisWorld(t, w, true)
		anna := w.employee(t, h.f.team)
		annaLogin := h.f.loginAs(t, "field", map[string]any{"employeeId": anna})

		h.f.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+h.visit.id+"/substitute", map[string]any{"employeeId": anna})

		wantNotice(t, "Petra", h.petra, fmt.Sprintf("Einsatz bei %s am %s, entfällt", h.f.clientName, localWhen(h.visit.start)))
		wantNotice(t, "Anna", annaLogin, fmt.Sprintf("Neuer Einsatz bei %s, %s", h.f.clientName, localWhen(h.visit.start)))
	})

	// Story: vertretungsvorschlag: Vertretung informiert die Kundin in der App
	t.Run("Vertretung informiert die Kundin in der App", func(t *testing.T) {
		h := newHinweisWorld(t, w, true)
		anna := w.employee(t, h.f.team)
		clientLogin := h.f.loginAs(t, "client", map[string]any{"clientId": h.f.clientID})
		w.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+h.visit.id+"/substitute", map[string]any{"employeeId": anna})

		when := h.visit.start.In(time.Local)
		want := fmt.Sprintf("Ihr Termin am %s um %s Uhr wird von %s übernommen",
			weekdayDe(when), when.Format("15:04"), "E2E")
		got := wantNotice(t, "Frau Meier", clientLogin, want)
		if got["kind"] != "visit_substituted" {
			t.Fatalf("client notice = %v, want kind visit_substituted", got)
		}
	})

	// Story: vertretungsvorschlag: Kunde ohne App-Zugang
	t.Run("Kunde ohne App-Zugang", func(t *testing.T) {
		h := newHinweisWorld(t, w, true)
		anna := w.employee(t, h.f.team)
		phone := "0211 3000021"
		h.f.office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+h.f.clientID, map[string]any{"phone": phone})
		h.f.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+h.visit.id+"/substitute", map[string]any{"employeeId": anna})

		visit := h.f.office.must(t, http.StatusOK, "GET", "/api/v1/visits/"+h.visit.id, nil).object(t)
		if visit["clientHasApp"] != false || visit["clientPhone"] != phone || visit["clientInformedAt"] != nil {
			t.Fatalf("visit after assignment = %v, want the phone, no app login and not informed yet", visit)
		}
		informed := h.f.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+h.visit.id+"/client-informed", nil).object(t)
		if informed["clientInformedAt"] == nil {
			t.Fatalf("visit after marking the client informed = %v, want a time", informed)
		}
	})

	// Story: vertretungsvorschlag: Zuweisung im Entwurf
	t.Run("Zuweisung im Entwurf", func(t *testing.T) {
		h := newHinweisWorld(t, w, false)
		anna := w.employee(t, h.f.team)
		annaLogin := h.f.loginAs(t, "field", map[string]any{"employeeId": anna})
		clientLogin := h.f.loginAs(t, "client", map[string]any{"clientId": h.f.clientID})

		h.f.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+h.visit.id+"/substitute", map[string]any{"employeeId": anna})

		for _, who := range []struct {
			name string
			s    *session
		}{{"Petra", h.petra}, {"Anna", annaLogin}, {"der Kunde", clientLogin}} {
			if items, unread := noticesOf(t, who.s); len(items) != 0 || unread != 0 {
				t.Fatalf("%s got notices for a draft: %v", who.name, items)
			}
		}
	})
}

// substituteWorld is a fresh team with one visit of a sick carer, so a team
// lead's suggestions hold only the employees this story creates.
type substituteWorld struct {
	w                  *planWorld
	team, clientID     string
	visitID, currentID string
	lead               *session
}

func newSubstituteWorld(t *testing.T, w *planWorld) *substituteWorld {
	t.Helper()
	world := &substituteWorld{w: w, team: e2ePrefix + " Vertretung " + strings.ToLower(rand.Text()[:8])}
	world.clientID = w.client(t)["id"].(string)
	world.currentID = w.employee(t, world.team)
	world.visitID = w.plan(t, world.clientID, world.currentID, "09:00", "10:00")["id"].(string)
	world.lead = storyLoginAs(t, w.office, "teamlead", world.currentID, "")
	return world
}

// wish stores the client's substitute wishes.
func (w *substituteWorld) wish(t *testing.T, body map[string]any) {
	t.Helper()
	w.w.office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+w.clientID, body)
}

// suggestionAnswer asks the team lead for the ranked substitutes.
func (w *substituteWorld) suggestionAnswer(t *testing.T) map[string]any {
	t.Helper()
	return w.lead.must(t, http.StatusOK, "GET", "/api/v1/visits/"+w.visitID+"/substitute-suggestions", nil).object(t)
}

func (w *substituteWorld) suggestions(t *testing.T) []map[string]any {
	t.Helper()
	return w.lead.must(t, http.StatusOK, "GET", "/api/v1/visits/"+w.visitID+"/substitute-suggestions", nil).items(t)
}

// completeVisits records count completed visits of the employee at the world's
// client, which makes them a known carer.
func (w *substituteWorld) completeVisits(t *testing.T, employeeID string, count int) {
	t.Helper()
	end := time.Now().In(time.Local).AddDate(0, 0, -1)
	for i := 0; i < count; i++ {
		finish := end.Add(-time.Duration(i) * 2 * time.Hour)
		w.w.office.must(t, http.StatusCreated, "POST", "/api/v1/visits", map[string]any{
			"clientId": w.clientID, "employeeId": employeeID, "serviceTypeId": w.w.serviceID,
			"actualStart": finish.Add(-30 * time.Minute).Format(time.RFC3339),
			"actualEnd":   finish.Format(time.RFC3339),
			"reason":      e2ePrefix + " Vertretung",
		})
	}
}

// storyLoginAs invites and signs in a login linked as given.
func storyLoginAs(t *testing.T, office *session, role, employeeID, clientID string) *session {
	t.Helper()
	email := "e2e-" + role + "-" + strings.ToLower(rand.Text()[:10]) + "@example.invalid"
	body := map[string]any{"email": email, "role": role}
	if employeeID != "" {
		body["employeeId"] = employeeID
	}
	if clientID != "" {
		body["clientId"] = clientID
	}
	created := office.must(t, http.StatusCreated, "POST", "/api/v1/users", body).object(t)
	userID := created["user"].(map[string]any)["id"].(string)
	t.Cleanup(func() { office.must(t, http.StatusOK, "POST", "/api/v1/users/"+userID+"/block", nil) })

	password := "E2E-" + rand.Text()
	anon := &session{base: office.base}
	anon.must(t, http.StatusNoContent, "POST", "/api/v1/auth/set-password",
		map[string]string{"token": created["link"].(map[string]any)["token"].(string), "password": password})
	user := &session{base: office.base, email: email}
	res := user.must(t, http.StatusOK, "POST", "/api/v1/auth/login", map[string]string{"email": email, "password": password})
	user.token = res.object(t)["token"].(string)
	return user
}

func sameIDs(raw any, want string) bool {
	ids := stringsOf(raw)
	return len(ids) == 1 && ids[0] == want
}

func stringsOf(raw any) []string {
	values, _ := raw.([]any)
	out := make([]string, 0, len(values))
	for _, value := range values {
		if text, ok := value.(string); ok {
			out = append(out, text)
		}
	}
	return out
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
