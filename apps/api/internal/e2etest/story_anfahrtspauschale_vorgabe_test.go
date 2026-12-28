//go:build e2e

package e2etest

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/pdf/pdftest"
)

// Story tests of the change anfahrtspauschale-vorgabe: the demo tenants bill
// the Anfahrtspauschale to the Pflegekasse against the § 45b budget. The
// scenarios about a new tenant and an existing own flat are tested where the
// database is reachable: api/anfahrtspauschale_vorgabe_integration_test.go and
// db/default_travel_flat_migration_test.go.

// travelWorld is Frau Meier with a Pflegekasse in the demo tenant, whom Petra
// serves one hour of the demo's "Einzelbetreuung" on each of the last weekdays
// of the previous month.
type travelWorld struct {
	root    *testing.T // cleanups outlive the steps of a journey
	f       *feldFixture
	office  *session
	petra   *session
	service map[string]any
	days    []time.Time
}

func newTravelWorld(t *testing.T) *travelWorld {
	t.Helper()
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	f := newFeldFixture(t, office, feldSpot{51.22, 6.78}, feldSpot{51.20, 6.75})
	w := &travelWorld{root: t, f: f, office: office}
	for _, s := range office.must(t, http.StatusOK, "GET", "/api/v1/service-types", nil).items(t) {
		if s["code"] == "EB" {
			w.service = s
		}
	}
	if w.service == nil {
		t.Fatal("the demo tenant has no service EB (Einzelbetreuung)")
	}
	f.serviceTypeID = w.service["id"].(string)
	for d := lastMonthDay(); len(w.days) < 4; d = d.AddDate(0, 0, -1) {
		if isoWeekday(d) <= 5 {
			w.days = append(w.days, d)
		}
	}
	w.petra = f.login(t)
	return w
}

// kasse moves the client to the Pflegekasse with an Abtretung.
func (w *travelWorld) kasse(t *testing.T) {
	t.Helper()
	f := w.f
	payer := w.office.must(t, http.StatusCreated, "POST", "/api/v1/payers",
		map[string]any{"name": e2ePrefix + " Pflegekasse Anfahrt " + f.run, "type": "pflegekasse"}).object(t)["id"].(string)
	w.root.Cleanup(func() { w.office.send(w.root, "DELETE", "/api/v1/payers/"+payer, nil, nil) })
	w.office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+f.clientID, map[string]any{
		"firstName": e2ePrefix, "lastName": "Feld " + f.run, "birthDate": "1940-01-01", "careLevel": 2,
		"street": "Teststraße 1", "zip": "40217", "city": "Düsseldorf", "lat": 51.22, "lng": 6.78,
		"billingMode": "assignment", "assignmentSigned": true, "assignmentValidFrom": "2024-01-01", "payerId": payer, "insuranceNumber": "A123456780",
		"status": "active", "startDate": day(truncateLocalDay(time.Now()).AddDate(0, -3, 0)), "contacts": []any{},
	})
}

// serve has Petra do the one-hour visit of the service on every day of the world.
func (w *travelWorld) serve(t *testing.T) {
	t.Helper()
	f := w.f
	desk := feldSpot{51.22, 6.78}
	for _, on := range w.days {
		f.day = on
		f.plan(t, 9)
		f.publish(t)
		v := f.visits[9]
		feldSend(t, w.petra, v, "checkin", "", feldBody(v.start, desk)).expectStatus(t, http.StatusOK)
		feldSend(t, w.petra, v, "checkout", "", feldBody(v.start.Add(time.Hour), desk)).expectStatus(t, http.StatusOK)
	}
}

// Story: anfahrtspauschale: Demorechnung an die Pflegekasse mit Anfahrt
func TestStoryDemorechnungMitAnfahrt(t *testing.T) {
	w := newTravelWorld(t)
	w.kasse(t)
	w.serve(t)

	// 4 hours at 35,00 € and four visits at 5,00 €: the budget counts the add-ons.
	client := w.office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+w.f.clientID, nil).object(t)
	if budget, _ := client["budget"].(map[string]any); budget["pendingCents"] != 16000.0 {
		t.Errorf("budget = %v, want 160,00 € pending: 4 × 35,00 € and 4 × 5,00 € Anfahrtspauschale", budget)
	}

	first, last := w.days[len(w.days)-1], w.days[0]
	invoice := w.office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/generate", map[string]any{
		"clientId": w.f.clientID, "periodStart": day(first), "periodEnd": day(last),
	}).object(t)
	id := invoice["id"].(string)
	w.office.must(t, http.StatusOK, "POST", "/api/v1/invoices/"+id+"/issue", map[string]any{"confirmUnsigned": true})
	t.Cleanup(func() {
		w.office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/"+id+"/cancel", map[string]any{"reason": e2ePrefix + " cleanup"})
	})

	var addon map[string]any
	for _, l := range w.office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+id, nil).object(t)["lines"].([]any) {
		if line := l.(map[string]any); strings.Contains(line["description"].(string), "Anfahrtspauschale") {
			addon = line
		}
	}
	if addon == nil || addon["quantity"] != 4.0 || addon["amountCents"] != 2000.0 {
		t.Errorf("the add-on line = %v, want 4 visits worth 20,00 €", addon)
	}
	text := strings.Join(strings.Fields(pdftest.Text(w.office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+id+"/pdf", nil).body)), " ")
	if !strings.Contains(text, "Anfahrtspauschale") || !strings.Contains(text, "4 Einsätze") {
		t.Errorf("the PDF to the Pflegekasse lacks the Anfahrtspauschale:\n%s", text)
	}
}
