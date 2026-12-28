package api

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

// What the field app may show of the Erstgespräch: the way to the house, the
// tasks, the agreements and the health notes. The GP, the outpatient service,
// the referral, the kind of insurance and the invoice e-mail stay in the office.
var (
	fieldIntakeKeys  = []string{"directions", "tasks", "tasksNote", "agreements", "healthNotes", "healthNote"}
	officeIntakeKeys = []string{"advanceDirective", "advanceDirectivePlace", "billingEmail", "homeCareService", "homeCareServiceName", "gpName", "gpPhone",
		"referral", "referralNote", "insuranceKind"}
)

// intakeVisitWorld is a tenant with a published visit of Petra (Team A) at
// Frau Meier, whose Erstgespräch is filled.
type intakeVisitWorld struct {
	e     *itEnv
	fx    tenantFx
	visit string
}

func newIntakeVisitWorld(t *testing.T) intakeVisitWorld {
	t.Helper()
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, http.StatusOK, "PUT", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"], clientWith(map[string]any{
		"billingEmail": "rechnung@beispiel.de", "directions": "Hinterhaus, zweite Klingel von oben",
		"homeCareService": "yes", "homeCareServiceName": "Pflegedienst Sonnenschein",
		"gpName": "Dr. Weber", "gpPhone": "02353 123456", "tasks": []string{"Saugen", "Bad"}, "tasksNote": "Blumen gießen",
		"agreements": "Schlüssel beim Nachbarn", "healthNotes": []string{"insulinpflichtig / Unterzuckerung möglich"},
		"healthNote": "Frühstück vor der Spritze", "referral": "Pflegeberatung", "insuranceKind": "private",
		"advanceDirective": "yes", "advanceDirectivePlace": "beim Sohn",
		"careHints": "Hund im Haus",
	}))
	visit := e.addVisit(t, fx, fx.ClientID, "planned", time.Now().AddDate(0, 0, 1), 60)
	e.exec(t, `UPDATE visits SET actual_start=NULL, actual_end=NULL, published_at=now() WHERE id=$1`, visit)
	return intakeVisitWorld{e: e, fx: fx, visit: visit}
}

// raw answers the body of a GET as the token.
func (w intakeVisitWorld) raw(t *testing.T, want int, path, token string) (map[string]any, string) {
	t.Helper()
	rec := w.e.getRaw(t, path, token)
	if rec.Code != want {
		t.Fatalf("GET %s: status %d, want %d: %s", path, rec.Code, want, rec.Body.String())
	}
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return out, rec.Body.String()
}

func requireNoKeys(t *testing.T, name string, answer map[string]any, keys ...string) {
	t.Helper()
	for _, key := range keys {
		if _, present := answer[key]; present {
			t.Errorf("%s enthält %s", name, key)
		}
	}
}

// Story: erstgespraech: Petra sieht das Erstgespräch im Einsatz
func TestFieldVisitCarriesTheIntakeOfItsOwnPublishedVisit(t *testing.T) {
	w := newIntakeVisitWorld(t)
	field := w.fx.Tokens["field"]

	check := func(t *testing.T, name string, visit map[string]any, body string) {
		t.Helper()
		want := map[string]any{
			"directions": "Hinterhaus, zweite Klingel von oben", "tasks": []any{"Saugen", "Bad"}, "tasksNote": "Blumen gießen",
			"agreements": "Schlüssel beim Nachbarn", "healthNotes": []any{"insulinpflichtig / Unterzuckerung möglich"},
			"healthNote": "Frühstück vor der Spritze",
		}
		for _, key := range fieldIntakeKeys {
			if !reflect.DeepEqual(visit[key], want[key]) {
				t.Errorf("%s: %s = %#v, erwartet %#v", name, key, visit[key], want[key])
			}
		}
		if visit["careHints"] != "Hund im Haus" {
			t.Errorf("%s: die Kundenhinweise fehlen neben dem Erstgespräch: %v", name, visit["careHints"])
		}
		requireNoKeys(t, name, visit, officeIntakeKeys...)
		for _, text := range []string{"Dr. Weber", "02353 123456", "Sonnenschein", "Pflegeberatung", "rechnung@beispiel.de"} {
			if strings.Contains(body, text) {
				t.Errorf("%s verrät %q an die Feld-App", name, text)
			}
		}
	}

	visit, body := w.raw(t, http.StatusOK, "/api/v1/visits/"+w.visit, field)
	check(t, "Einsatz", visit, body)

	listed, listBody := w.raw(t, http.StatusOK, "/api/v1/visits?date="+time.Now().AddDate(0, 0, 1).Format(dayLayout), field)
	items, _ := listed["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("Tagesplan mit %d Einsätzen, erwartet 1: %s", len(items), listBody)
	}
	check(t, "Tagesplan", items[0].(map[string]any), listBody)

	// The office reads the whole Erstgespräch on the client, not on the visit.
	officeVisit, _ := w.raw(t, http.StatusOK, "/api/v1/visits/"+w.visit, w.fx.Tokens["office"])
	if _, present := officeVisit["gpName"]; present {
		t.Errorf("der Einsatz des Büros trägt den Hausarzt")
	}
}

func TestFieldVisitWithoutIntakeCarriesNoIntake(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.addVisit(t, fx, fx.ClientID, "planned", time.Now().AddDate(0, 0, 1), 60)
	e.exec(t, `UPDATE visits SET actual_start=NULL, actual_end=NULL, published_at=now() WHERE id=$1`, visit)
	got := e.expect(t, http.StatusOK, "GET", "/api/v1/visits/"+visit, fx.Tokens["field"], nil)
	for _, key := range append(fieldIntakeKeys, officeIntakeKeys...) {
		if value, present := got[key]; present && value != "" && !reflect.DeepEqual(value, []any{}) {
			t.Errorf("Einsatz ohne Erstgespräch zeigt %s = %v", key, value)
		}
	}
}

// Story: erstgespraech: Kein Erstgespräch für Fremde
func TestFieldStaffGetsNoIntakeOfForeignVisits(t *testing.T) {
	w := newIntakeVisitWorld(t)
	// Control: Petra gets the Erstgespräch of the visit while it is hers.
	if own, _ := w.raw(t, http.StatusOK, "/api/v1/visits/"+w.visit, w.fx.Tokens["field"]); own["directions"] != "Hinterhaus, zweite Klingel von oben" {
		t.Fatalf("Petra sieht das Erstgespräch ihres eigenen Einsatzes nicht: %v", own["directions"])
	}
	otherCarer := w.e.addEmployee(t, w.fx.ID, "Team B")
	w.e.exec(t, `UPDATE visits SET employee_id=$2 WHERE id=$1`, w.visit, otherCarer)

	// A colleague's published visit at another client.
	_, body := w.raw(t, http.StatusForbidden, "/api/v1/visits/"+w.visit, w.fx.Tokens["field"])
	for _, text := range []string{"Hinterhaus", "Saugen", "insulinpflichtig", "Schlüssel", "directions", "healthNotes"} {
		if strings.Contains(body, text) {
			t.Errorf("die 403-Antwort verrät %q: %s", text, body)
		}
	}
	list, listBody := w.raw(t, http.StatusOK, "/api/v1/visits", w.fx.Tokens["field"])
	if items, _ := list["items"].([]any); len(items) != 0 {
		t.Errorf("der Tagesplan zeigt %d fremde Einsätze: %s", len(items), listBody)
	}
	w.raw(t, http.StatusForbidden, "/api/v1/clients/"+w.fx.ClientID, w.fx.Tokens["field"])

	// Her own visit as long as it is not published is not hers to see either.
	own := w.e.addVisit(t, w.fx, w.fx.ClientID, "planned", time.Now().AddDate(0, 0, 2), 60)
	w.e.exec(t, `UPDATE visits SET actual_start=NULL, actual_end=NULL, published_at=NULL WHERE id=$1`, own)
	_, draft := w.raw(t, http.StatusNotFound, "/api/v1/visits/"+own, w.fx.Tokens["field"])
	if strings.Contains(draft, "Hinterhaus") {
		t.Errorf("der unveröffentlichte Einsatz verrät das Erstgespräch: %s", draft)
	}
}

func TestClientLoginGetsNoIntakeOnItsVisits(t *testing.T) {
	w := newIntakeVisitWorld(t)
	// Control: the carer of the same visit gets the Erstgespräch.
	if own, _ := w.raw(t, http.StatusOK, "/api/v1/visits/"+w.visit, w.fx.Tokens["field"]); own["directions"] == nil {
		t.Fatalf("die Betreuungskraft sieht das Erstgespräch ihres Einsatzes nicht")
	}
	visit, body := w.raw(t, http.StatusOK, "/api/v1/visits/"+w.visit, w.fx.Tokens["client"])
	requireNoKeys(t, "Einsatz der Kundin", visit, append(fieldIntakeKeys, officeIntakeKeys...)...)
	for _, text := range []string{"Hinterhaus", "Dr. Weber", "insulinpflichtig", "Hund im Haus"} {
		if strings.Contains(body, text) {
			t.Errorf("der Einsatz der Kundin verrät %q", text)
		}
	}
}
