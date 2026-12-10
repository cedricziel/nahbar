//go:build e2e

package e2etest

import (
	"crypto/rand"
	"net/http"
	"strings"
	"testing"

	"matthias/api/internal/pdf/pdftest"
)

// The journey of the deploy milestone of the change anfahrtspauschale (task
// 1.7), walked as one story through the public API: Matthias puts the flat
// service "Anfahrtspauschale" into the catalog and names it as the add-on of
// "Unterstützung im Alltag", Frau Meier is cared for last month once by Petra
// alone and once by Petra and Sandra together, and the invoice bills the time
// of all and one Anfahrtspauschale per carer and visit. The budget counts the add-ons
// before the invoice exists, and the PDF shows "3 Einsätze" instead of hours.
// It carries no "Story:" tag: the scenarios are tagged on the finer
// integration tests of service_addon_*_integration_test.go.
func TestJourneyAnfahrtspauschale(t *testing.T) {
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	run := strings.ToLower(rand.Text()[:6])

	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !t.Run(name, run) {
			t.FailNow()
		}
	}
	service := func(body map[string]any) string {
		id := office.must(t, http.StatusCreated, "POST", "/api/v1/service-types", body).object(t)["id"].(string)
		t.Cleanup(func() {
			body["active"] = false
			office.must(t, http.StatusOK, "PUT", "/api/v1/service-types/"+id, body)
		})
		return id
	}
	flatBody := map[string]any{
		"code": "EP" + run, "name": e2ePrefix + " Anfahrtspauschale " + run, "category": "begleitung", "unit": "Einsatz",
		"priceCents": 500, "billingUnit": "per_visit", "validFrom": "2000-01-01", "active": true,
	}

	var flat, care string
	step("Matthias legt die Anfahrtspauschale an", func(t *testing.T) {
		flat = service(flatBody)

		var got map[string]any
		for _, item := range office.must(t, http.StatusOK, "GET", "/api/v1/service-types", nil).items(t) {
			if item["id"] == flat {
				got = item
			}
		}
		if got["billingUnit"] != "per_visit" || got["priceCents"] != 500.0 {
			t.Fatalf("service = %v, want 5,00 € per visit", got)
		}
	})

	step("Die Alltagsleistung nennt sie als Zusatzleistung", func(t *testing.T) {
		care = service(map[string]any{
			"code": "EU" + run, "name": e2ePrefix + " Unterstützung im Alltag " + run, "category": "begleitung", "unit": "hour",
			"priceCents": 3000, "billingUnit": "minutes", "validFrom": "2000-01-01", "active": true, "addonServiceTypeId": flat,
		})

		chained := map[string]any{}
		for k, v := range flatBody {
			chained[k] = v
		}
		chained["addonServiceTypeId"] = care
		if res := office.send(t, "PUT", "/api/v1/service-types/"+flat, chained, nil); res.status != http.StatusUnprocessableEntity {
			t.Fatalf("a flat service with an add-on: status %d: %s, want 422", res.status, res.body)
		}
	})

	var d *doubleWorld
	step("Petra besucht Frau Meier allein und mit Sandra gemeinsam", func(t *testing.T) {
		d = newDoubleWorldFor(t, office, lastMonthDay(), care, 120, false, 10)
		single := d.addSingle(t, 14, 60)
		d.f.publish(t)

		d.work(t, d.petra, single, 60)
		d.work(t, d.petra, d.petraVisits[10], 120)
		d.work(t, d.sandra, d.sandraVisits[10], 120)
	})

	step("Das Budget zählt die Pauschalen, bevor die Rechnung besteht", func(t *testing.T) {
		client := office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+d.f.clientID, nil).object(t)
		budget, _ := client["budget"].(map[string]any)

		// 1 + 2 + 2 hours at 30,00 € and an add-on of 5,00 € for each of the three carers' visits.
		if budget["pendingCents"] != 16500.0 {
			t.Fatalf("budget = %v, want 165,00 € pending with the three add-ons", budget)
		}
	})

	var invoiceID string
	step("Die Rechnung zeigt die Zeit und je Einsatz eine Pauschale", func(t *testing.T) {
		preview := d.billable(t)
		lines, _ := preview["lines"].([]any)
		if len(lines) != 3 || preview["totalCents"] != 16500.0 {
			t.Fatalf("preview = %v, want the single hour, the pair's four hours and one add-on line worth 165,00 €", preview)
		}
		var addon map[string]any
		for _, l := range lines {
			if line := l.(map[string]any); strings.Contains(line["description"].(string), "Anfahrtspauschale") {
				addon = line
			}
		}
		if addon == nil || addon["quantity"] != 3.0 || addon["quantityMinutes"] != 0.0 || addon["amountCents"] != 1500.0 {
			t.Fatalf("lines = %v, want one add-on line of three carers' visits worth 15,00 €", lines)
		}

		invoice := office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/generate", map[string]any{
			"clientId": d.f.clientID, "periodStart": day(d.f.day), "periodEnd": day(d.f.day),
		}).object(t)
		invoiceID = invoice["id"].(string)
		office.must(t, http.StatusOK, "POST", "/api/v1/invoices/"+invoiceID+"/issue", map[string]any{"confirmUnsigned": true})
		t.Cleanup(func() {
			office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/"+invoiceID+"/cancel", map[string]any{"reason": e2ePrefix + " cleanup"})
		})
	})

	step("Das Rechnungs-PDF nennt die Einsätze statt Stunden", func(t *testing.T) {
		text := strings.Join(strings.Fields(pdftest.Text(office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+invoiceID+"/pdf", nil).body)), " ")

		for _, want := range []string{"Anfahrtspauschale", "3 Einsätze", "165,00"} {
			if !strings.Contains(text, want) {
				t.Errorf("invoice PDF lacks %q:\n%s", want, text)
			}
		}
	})
}
