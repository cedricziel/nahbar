//go:build e2e

package e2etest

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/pdf/pdftest"
)

// The journey of the deploy milestone of the change leistungsnachweis-vordruck
// (task 1.7), walked through the public API: a month of Frau Meier with a
// double staffing at 09:00 and 13:00 and a visit of Petra alone at 16:00, all
// done on one day. The invoice bills the month, and the proof of the invoice
// shows the Monatsblatt whose grid, hand signs and sums agree with the invoice.
// It carries no "Story:" tag: the scenarios are tagged on the finer tests of
// pdf/proof_sheet_test.go and api/proof_sheet_integration_test.go.
func TestJourneyLeistungsnachweisVordruck(t *testing.T) {
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	run := time.Now().Format("150405")
	service := func(body map[string]any) string {
		id := office.must(t, http.StatusCreated, "POST", "/api/v1/service-types", body).object(t)["id"].(string)
		t.Cleanup(func() {
			body["active"] = false
			office.must(t, http.StatusOK, "PUT", "/api/v1/service-types/"+id, body)
		})
		return id
	}
	flat := service(map[string]any{
		"code": "LP" + run, "name": e2ePrefix + " Anfahrtspauschale " + run, "category": "begleitung", "unit": "Einsatz",
		"priceCents": 500, "billingUnit": "per_visit", "validFrom": "2000-01-01", "active": true,
	})
	care := service(map[string]any{
		"code": "LU" + run, "name": e2ePrefix + " Unterstützung im Alltag " + run, "category": "begleitung", "unit": "hour",
		"priceCents": 3000, "billingUnit": "minutes", "validFrom": "2000-01-01", "active": true, "addonServiceTypeId": flat,
	})
	d := newDoubleWorldFor(t, office, lastMonthDay(), care, 120, true, 9, 13)
	petra, sandra := d.f.employeeID, d.sandraID
	d.addSingle(t, 16, 60)
	d.f.publish(t)

	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !t.Run(name, run) {
			t.FailNow()
		}
	}

	step("Beide Kräfte erledigen die Einsätze des Tages", func(t *testing.T) {
		for _, hour := range []int{9, 13} {
			d.work(t, d.petra, d.petraVisits[hour], 120)
			d.work(t, d.sandra, d.sandraVisits[hour], 120)
		}
		d.work(t, d.petra, d.petraVisits[16], 60)
	})

	var invoiceID string
	var billedMinutes, travel int
	step("Die Rechnung des Monats wird ausgestellt", func(t *testing.T) {
		invoice := office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/generate", map[string]any{
			"clientId": d.f.clientID, "periodStart": day(d.f.day), "periodEnd": day(d.f.day),
		}).object(t)
		invoiceID = invoice["id"].(string)
		office.must(t, http.StatusOK, "POST", "/api/v1/invoices/"+invoiceID+"/issue", map[string]any{"confirmUnsigned": true})
		t.Cleanup(func() {
			office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/"+invoiceID+"/cancel", map[string]any{"reason": e2ePrefix + " cleanup"})
		})
		for _, l := range office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+invoiceID, nil).object(t)["lines"].([]any) {
			line := l.(map[string]any)
			billedMinutes += int(line["quantityMinutes"].(float64))
			if q, ok := line["quantity"].(float64); ok {
				travel += int(q)
			}
		}
		if billedMinutes != 2*120+2*120+60 {
			t.Fatalf("the invoice bills %d minutes, want 540", billedMinutes)
		}
		if travel != 3 {
			t.Fatalf("the invoice bills %d Anfahrtspauschalen, want 3 (a double staffing counts once)", travel)
		}
	})

	step("Der Nachweis zeigt Raster, Handzeichen und die abgerechneten Stunden der Rechnung", func(t *testing.T) {
		text := strings.Join(strings.Fields(pdftest.Text(office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+invoiceID+"/proof.pdf", nil).body)), " ")

		for _, want := range []string{
			fmt.Sprintf("abgerechnet: %d:%02d Std.", billedMinutes/60, billedMinutes%60),
			d.nameOf(t, petra), d.nameOf(t, sandra), "Doppelbesetzung", "3 Einsätze",
			"Anfahrt "+strings.Repeat("1 ", travel)+fmt.Sprint(travel),
			"Uhrzeit Beginn 09:00 13:00 16:00", "Uhrzeit Ende 11:00 15:00 17:00",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("proof lacks %q:\n%s", want, text)
			}
		}
	})
}
