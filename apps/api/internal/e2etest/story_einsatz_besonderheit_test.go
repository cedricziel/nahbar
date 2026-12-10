//go:build e2e

package e2etest

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/pdf/pdftest"
)

// besonderheitWorld is Frau Meier with a published visit for every hour of
// the day, Petra, Nicole and Frau Meier's own login. Every subtest uses its
// own visit, so the order of the subtests does not matter, except where one
// walks on with the visit of the one before (marked there).
type besonderheitWorld struct {
	*proofWorld
}

func newBesonderheitWorld(t *testing.T, visits int) *besonderheitWorld {
	t.Helper()
	return &besonderheitWorld{newProofWorld(t, 0, visits)}
}

func (w *besonderheitWorld) notesPath(v feldVisit) string {
	return "/api/v1/visits/" + v.id + "/notes"
}

// checkIn starts Petra's visit at the planned time plus two minutes.
func (w *besonderheitWorld) checkIn(t *testing.T, v feldVisit) {
	t.Helper()
	if got := feldSend(t, w.petra, v, "checkin", "", feldBody(v.start.Add(2*time.Minute), w.desk)); got.status != http.StatusOK {
		t.Fatalf("check-in: status %d: %s", got.status, got.body)
	}
}

// checkOut ends Petra's visit 58 minutes after the plan with the given
// Besonderheit and answers the visit as the API returns it.
func (w *besonderheitWorld) checkOut(t *testing.T, v feldVisit, notes string) (map[string]any, time.Time) {
	t.Helper()
	at := v.start.Add(58 * time.Minute)
	body := feldBody(at, w.desk)
	if notes != "" {
		body["notes"] = notes
	}
	got := feldSend(t, w.petra, v, "checkout", "", body)
	if got.status != http.StatusOK {
		t.Fatalf("check-out: status %d: %s", got.status, got.body)
	}
	return got.object(t), at
}

// detail is the visit as s sees it.
func (w *besonderheitWorld) detail(t *testing.T, s *session, v feldVisit) map[string]any {
	t.Helper()
	return s.must(t, http.StatusOK, "GET", "/api/v1/visits/"+v.id, nil).object(t)
}

// petraName is the name the API shows as Petra's.
func (w *besonderheitWorld) petraName() string { return e2ePrefix + " Feld " + w.f.run }

func TestStoriesEinsatzBesonderheit(t *testing.T) {
	w := newBesonderheitWorld(t, 12)

	// Story: einsatz-besonderheit: Arztfahrt beim Check-out
	t.Run("Arztfahrt beim Check-out", func(t *testing.T) {
		v := w.visit(8)
		w.checkIn(t, v)
		out, at := w.checkOut(t, v, "Arztfahrt")

		if out["status"] != "completed" || out["notes"] != "Arztfahrt" || out["notesBy"] != w.petraName() {
			t.Fatalf("visit after the check-out: %v", out)
		}
		if got := parseTime(t, out["notesAt"]); !got.Equal(at) {
			t.Fatalf("notesAt = %s, want the time of the check-out %s", got, at)
		}
	})

	// Story: einsatz-besonderheit: Besonderheit während des Einsatzes
	t.Run("Besonderheit während des Einsatzes", func(t *testing.T) {
		v := w.visit(9)
		w.checkIn(t, v)
		running := w.petra.must(t, http.StatusOK, "PUT", w.notesPath(v), map[string]string{"notes": "Einkauf erledigt"}).object(t)
		if running["status"] != "in_progress" || running["notes"] != "Einkauf erledigt" || running["notesBy"] != w.petraName() {
			t.Fatalf("running visit after saving: %v", running)
		}

		out, _ := w.checkOut(t, v, "")
		if out["notes"] != "Einkauf erledigt" {
			t.Fatalf("a check-out without text changed the Besonderheit: %v", out["notes"])
		}
	})

	// Story: einsatz-besonderheit: Nachtrag nach dem Check-out
	t.Run("Nachtrag nach dem Check-out", func(t *testing.T) {
		v := w.visit(10)
		w.checkIn(t, v)
		w.checkOut(t, v, "Arztfahrt")

		out := w.petra.must(t, http.StatusOK, "PUT", w.notesPath(v), map[string]string{"notes": "Arztfahrt, Termin dauerte länger"}).object(t)
		if out["notes"] != "Arztfahrt, Termin dauerte länger" {
			t.Fatalf("visit after the Nachtrag: %v", out)
		}

		versions := w.f.office.must(t, http.StatusOK, "GET", "/api/v1/history/visit/"+v.id, nil).object(t)["versions"].([]any)
		version := versions[0].(map[string]any)["version"]
		change := w.f.office.must(t, http.StatusOK, "GET", fmt.Sprintf("/api/v1/history/visit/%s/%v", v.id, version), nil).object(t)
		before, after := change["previousState"].(map[string]any), change["state"].(map[string]any)
		if before["notes"] != "Arztfahrt" || after["notes"] != "Arztfahrt, Termin dauerte länger" {
			t.Fatalf("history of the Nachtrag: before %v, after %v", before["notes"], after["notes"])
		}
		if got, _ := versions[0].(map[string]any)["actorName"].(string); got != w.petraName() {
			t.Fatalf("the history names %q as the author of the Nachtrag, want %q", got, w.petraName())
		}
	})

	// Story: einsatz-besonderheit: Nach der Prüfung gesperrt
	t.Run("Nach der Prüfung gesperrt", func(t *testing.T) {
		v := w.visit(11)
		w.checkIn(t, v)
		w.checkOut(t, v, "Arztfahrt")
		w.nicole.must(t, http.StatusOK, "POST", "/api/v1/visit-review/release", map[string]any{"visitIds": []string{v.id}})

		refused := w.petra.must(t, http.StatusConflict, "PUT", w.notesPath(v), map[string]string{"notes": "Arztfahrt und Einkauf"}).object(t)
		if refused["reason"] != "reviewed" || refused["message"] != "Der Einsatz ist bereits geprüft." {
			t.Fatalf("answer to a change after the review: %v", refused)
		}
		after := w.detail(t, w.petra, v)
		if after["notes"] != "Arztfahrt" {
			t.Fatalf("the Besonderheit after the refused change = %v", after["notes"])
		}
		if after["reviewedAt"] == nil || after["reviewedBy"] == nil || after["reviewedBy"] == "" {
			t.Fatalf("the visit does not tell the carer who reviewed it: %v", after)
		}
	})

	// Story: einsatz-besonderheit: Vor dem Start nicht möglich
	t.Run("Vor dem Start nicht möglich", func(t *testing.T) {
		v := w.visit(12)
		refused := w.petra.must(t, http.StatusConflict, "PUT", w.notesPath(v), map[string]string{"notes": "Arztfahrt"}).object(t)
		if refused["reason"] != "not_started" {
			t.Fatalf("answer to a Besonderheit before the start: %v", refused)
		}
		if got := w.detail(t, w.petra, v)["notes"]; got != "" {
			t.Fatalf("the planned visit carries %q", got)
		}
	})

	// Story: einsatz-besonderheit: Zu lange Besonderheit
	t.Run("Zu lange Besonderheit", func(t *testing.T) {
		v := w.visit(13)
		w.checkIn(t, v)
		tooLong := strings.Repeat("ü", 501)

		saved := w.petra.must(t, http.StatusUnprocessableEntity, "PUT", w.notesPath(v), map[string]string{"notes": tooLong}).object(t)
		if saved["messages"].(map[string]any)["notes"] != "Die Besonderheit darf höchstens 500 Zeichen lang sein." {
			t.Fatalf("answer to a Besonderheit with 501 characters: %v", saved)
		}
		body := feldBody(v.start.Add(58*time.Minute), w.desk)
		body["notes"] = tooLong
		if got := feldSend(t, w.petra, v, "checkout", "", body); got.status != http.StatusUnprocessableEntity {
			t.Fatalf("check-out with 501 characters: status %d: %s", got.status, got.body)
		}
		if got := w.detail(t, w.petra, v); got["status"] != "in_progress" || got["notes"] != "" {
			t.Fatalf("visit after the refused requests: status %v, notes %q", got["status"], got["notes"])
		}
		w.petra.must(t, http.StatusOK, "PUT", w.notesPath(v), map[string]string{"notes": strings.Repeat("ü", 500)})
	})

	// Story: einsatz-besonderheit: Büro schreibt keine Besonderheit der Betreuungskraft
	t.Run("Büro schreibt keine Besonderheit der Betreuungskraft", func(t *testing.T) {
		v := w.visit(14)
		w.checkIn(t, v)
		w.f.office.must(t, http.StatusForbidden, "PUT", w.notesPath(v), map[string]string{"notes": "Arztfahrt"})
		w.nicole.must(t, http.StatusForbidden, "PUT", w.notesPath(v), map[string]string{"notes": "Arztfahrt"})
		if got := w.detail(t, w.f.office, v)["notes"]; got != "" {
			t.Fatalf("the Besonderheit of the carer after the refused requests: %q", got)
		}
	})

	// The next four subtests walk on with the visit at 15 o'clock.
	v := w.visit(15)

	// Story: einsatz-besonderheit: Besonderheit vom Büro ergänzen
	t.Run("Besonderheit vom Büro ergänzen", func(t *testing.T) {
		w.nicole.must(t, http.StatusNoContent, "PUT", "/api/v1/visits/"+v.id+"/hint", map[string]string{"hint": "Arztfahrt"})
		w.checkIn(t, v)
		out, _ := w.checkOut(t, v, "Arzttermin verschoben, nur Apotheke")

		if out["teamHint"] != "Arztfahrt" || out["teamHintBy"] == "" || out["teamHintBy"] == nil {
			t.Fatalf("Besonderheit vom Büro after the check-out: %v", out)
		}
		if out["notes"] != "Arzttermin verschoben, nur Apotheke" || out["notesBy"] != w.petraName() {
			t.Fatalf("Besonderheit of the carer after the check-out: %v", out)
		}
	})

	// Story: einsatz-besonderheit: Nicole sieht beide Besonderheiten
	t.Run("Nicole sieht beide Besonderheiten", func(t *testing.T) {
		out := w.detail(t, w.nicole, v)
		if out["teamHint"] != "Arztfahrt" || out["teamHintBy"] == "" || out["teamHintBy"] == nil || out["teamHintAt"] == nil {
			t.Fatalf("Besonderheit vom Büro in Nicoles detail: %v", out)
		}
		if out["notes"] != "Arzttermin verschoben, nur Apotheke" || out["notesBy"] != w.petraName() || out["notesAt"] == nil {
			t.Fatalf("Besonderheit of the carer in Nicoles detail: %v", out)
		}
	})

	// Story: einsatz-besonderheit: Teamleitung eines anderen Teams
	t.Run("Teamleitung eines anderen Teams", func(t *testing.T) {
		// A team lead reads the visits of every team (teamuebergreifende-einsicht):
		// the visit opens, but without either Besonderheit.
		other := w.f.teamLeadIn(t, "E2E Fremdes Team "+strings.ToLower(rand.Text()[:6]))
		got := other.must(t, http.StatusOK, "GET", "/api/v1/visits/"+v.id, nil)
		for _, secret := range []string{"Arztfahrt", "Apotheke", "notesBy", "teamHintBy"} {
			if strings.Contains(string(got.body), secret) {
				t.Fatalf("the visit of another team leaks %q: %s", secret, got.body)
			}
		}
		if got.object(t)["id"] != v.id {
			t.Fatalf("the visit of another team does not open: %s", got.body)
		}
	})

	// Story: einsatz-besonderheit: Kollegin sieht keine Besonderheit
	t.Run("Kollegin sieht keine Besonderheit", func(t *testing.T) {
		colleague := w.colleague(t)
		got := colleague.send(t, "GET", "/api/v1/visits/"+v.id, nil, nil)
		if got.status != http.StatusForbidden || strings.Contains(string(got.body), "Apotheke") {
			t.Fatalf("a colleague gets status %d: %s", got.status, got.body)
		}
		for _, item := range colleague.must(t, http.StatusOK, "GET",
			fmt.Sprintf("/api/v1/visits?from=%s&to=%s", day(w.f.day), day(w.f.day)), nil).items(t) {
			if item["id"] == v.id {
				t.Fatalf("the visit of Petra is in the list of her colleague: %v", item)
			}
		}
	})

	// Story: einsatz-besonderheit: Kundin sieht keine Besonderheit
	t.Run("Kundin sieht keine Besonderheit", func(t *testing.T) {
		list := w.meier.must(t, http.StatusOK, "GET", fmt.Sprintf("/api/v1/visits?from=%s&to=%s", day(w.f.day), day(w.f.day)), nil)
		proof := w.meier.must(t, http.StatusOK, "GET", "/api/v1/clients/"+w.f.clientID+"/proof.pdf?month="+w.month, nil)
		if !strings.Contains(string(list.body), v.id) {
			t.Fatalf("Frau Meier's visits lack the visit: %s", list.body)
		}
		for name, body := range map[string]string{"Einsätze": string(list.body), "Leistungsnachweis": pdftest.Text(proof.body)} {
			for _, secret := range []string{"Arztfahrt", "Apotheke", "teamHint", "notesBy"} {
				if strings.Contains(body, secret) {
					t.Fatalf("%s of Frau Meier contain %q", name, secret)
				}
			}
		}
	})

	// Journey: Petra checks out with "Arztfahrt", and Nicole finds it with
	// Petra's name in the day review of that day.
	// Story: einsatz-besonderheit: Arztfahrt in der Tagesprüfung
	t.Run("Arztfahrt in der Tagesprüfung", func(t *testing.T) {
		v := w.visit(16)
		w.checkIn(t, v)
		w.checkOut(t, v, "Arztfahrt")

		var found map[string]any
		for _, item := range w.nicole.must(t, http.StatusOK, "GET", "/api/v1/visit-review?date="+day(w.f.day), nil).object(t)["items"].([]any) {
			if item.(map[string]any)["id"] == v.id {
				found = item.(map[string]any)
			}
		}
		if found == nil {
			t.Fatal("the day review lacks the visit")
		}
		if found["notes"] != "Arztfahrt" || found["notesBy"] != w.petraName() {
			t.Fatalf("day review item: notes %v by %v, want Arztfahrt by %s", found["notes"], found["notesBy"], w.petraName())
		}
	})
}

// colleague logs in a second carer of the fixture's team.
func (w *besonderheitWorld) colleague(t *testing.T) *session {
	t.Helper()
	today := time.Now().In(time.Local)
	employee := map[string]any{
		"firstName": e2ePrefix, "lastName": "Kollegin " + strings.ToLower(rand.Text()[:8]), "email": "",
		"employmentType": "full_time", "weeklyHours": 40, "vacationDays": 30, "qualifications": []any{},
		"team": w.f.team, "location": "Düsseldorf", "homeAddress": w.f.homeLabel,
		"startDate": day(today.AddDate(0, -3, 0)), "active": true,
	}
	id := w.f.office.must(t, http.StatusCreated, "POST", "/api/v1/employees", employee).object(t)["id"].(string)
	t.Cleanup(func() {
		employee["active"] = false
		w.f.office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+id, employee)
	})
	return w.f.loginAs(t, "field", map[string]any{"employeeId": id})
}
