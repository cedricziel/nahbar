//go:build e2e

package e2etest

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"matthias/api/internal/pdf/pdftest"
)

// The journey of the deploy milestone of the change anfahrtspauschale-vorgabe
// (task 3.1), walked through the public API: the catalogue of the tenant shows
// the Anfahrtspauschale at 5,00 € per visit, Nicole makes it the add-on of a
// service under § 45b, Petra serves Frau Meier twice, and the invoice to her
// Pflegekasse and her budget account both count the two flat amounts.
// It carries no "Story:" tag: the scenarios are tagged on the story and
// integration tests of the change.
func TestJourneyAnfahrtspauschaleVorgabe(t *testing.T) {
	w := newTravelWorld(t)
	root := t // cleanups of the steps run when the journey ends, not when their step does
	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !t.Run(name, run) {
			t.FailNow()
		}
	}

	var flatID, careID string
	step("Der Katalog zeigt die Anfahrtspauschale zu 5,00 € je Einsatz", func(t *testing.T) {
		for _, s := range w.office.must(t, http.StatusOK, "GET", "/api/v1/service-types", nil).items(t) {
			if s["code"] == "AF" {
				flatID = s["id"].(string)
				if s["name"] != "Anfahrtspauschale" || s["billingUnit"] != "per_visit" || s["priceCents"] != 500.0 || s["active"] != true {
					t.Fatalf("AF = %v, want the active Anfahrtspauschale at 5,00 € per visit", s)
				}
			}
		}
		if flatID == "" {
			t.Fatal("the catalogue has no service AF")
		}
	})

	step("Nicole macht sie zur Zusatzleistung einer Leistung nach § 45b", func(t *testing.T) {
		body := map[string]any{
			"code": "AJ" + w.f.run[:4], "name": e2ePrefix + " Alltagshilfe " + w.f.run, "category": "entlastung", "unit": "hour",
			"priceCents": 3000, "billingUnit": "minutes", "validFrom": "2000-01-01", "active": true, "addonServiceTypeId": flatID,
		}
		care := w.office.must(t, http.StatusCreated, "POST", "/api/v1/service-types", body).object(t)
		careID = care["id"].(string)
		root.Cleanup(func() {
			body["active"] = false
			w.office.must(root, http.StatusOK, "PUT", "/api/v1/service-types/"+careID, body)
		})
		if care["addonServiceTypeName"] != "Anfahrtspauschale" {
			t.Fatalf("service = %v, want the add-on Anfahrtspauschale", care)
		}
		w.f.serviceTypeID = careID
	})

	var invoiceID string
	step("Petra besucht Frau Meier zweimal, die Pflegekasse zahlt", func(t *testing.T) {
		w.days = w.days[:2]
		w.kasse(t)
		w.serve(t)

		client := w.office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+w.f.clientID, nil).object(t)
		if budget, _ := client["budget"].(map[string]any); budget["pendingCents"] != 7000.0 {
			t.Fatalf("budget = %v, want 70,00 € pending: 2 × 30,00 € and 2 × 5,00 €", budget)
		}
		invoice := w.office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/generate", map[string]any{
			"clientId": w.f.clientID, "periodStart": day(w.days[1]), "periodEnd": day(w.days[0]),
		}).object(t)
		invoiceID = invoice["id"].(string)
		w.office.must(t, http.StatusOK, "POST", "/api/v1/invoices/"+invoiceID+"/issue", map[string]any{"confirmUnsigned": true})
		root.Cleanup(func() {
			w.office.must(root, http.StatusCreated, "POST", "/api/v1/invoices/"+invoiceID+"/cancel", map[string]any{"reason": e2ePrefix + " cleanup"})
		})
	})

	step("Die Rechnung an die Pflegekasse nennt die Pauschale", func(t *testing.T) {
		text := strings.Join(strings.Fields(pdftest.Text(w.office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+invoiceID+"/pdf", nil).body)), " ")
		for _, want := range []string{"Anfahrtspauschale", "2 Einsätze", "70,00"} {
			if !strings.Contains(text, want) {
				t.Errorf("invoice PDF lacks %q:\n%s", want, text)
			}
		}
	})

	step("Das Budgetkonto zählt die Pauschalen zum Entlastungsbetrag", func(t *testing.T) {
		path := fmt.Sprintf("/api/v1/clients/%s/budget-account?year=%d", w.f.clientID, w.days[0].Year())
		account := w.office.must(t, http.StatusOK, "GET", path, nil).object(t)
		billed := 0.0
		for _, m := range account["months"].([]any) {
			billed += m.(map[string]any)["billedCents"].(float64)
		}
		if billed != 7000.0 {
			t.Errorf("the Entlastungsbetrag is billed with %v cents, want 70,00 € including both Anfahrtspauschalen", billed)
		}
		if respite, _ := account["verhinderung"].(map[string]any); respite["billedCents"] != 0.0 {
			t.Errorf("Verhinderungspflege = %v, want nothing billed", respite)
		}
	})
}
