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

// The journey of the deploy milestone of the change anfahrtspauschale-abweichend
// (task 4.1), walked as one story through the public API: Herr and Frau Meier
// live in one household, so Matthias agrees 2,50 € instead of 5,00 € for the
// Anfahrtspauschale of Herrn Meier. Petra visits both on the same day, and
// Nicole bills the month. Herr Meier also cancels a visit of 90 minutes on its
// day: the outage bills its planned duration and carries the agreed fee, on his
// private invoice and not against the Entlastungsbetrag. The budget, the invoice with its PDF and the proof
// of Herrn Meier show 2,50 €, those of Frau Meier 5,00 €, and the agreement
// stands in the change history.
//
// The sample workbooks in testdata/matthias hold no household of two with
// visits to bill, so the two clients are created here. It carries no "Story:"
// tag: the scenarios are tagged on the finer tests of
// client_addon_price_integration_test.go and
// client_addon_price_billing_integration_test.go.
func TestJourneyAnfahrtspauschaleAbweichend(t *testing.T) {
	root := t // cleanups of the steps run when the journey ends, not when their step does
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
	flat := service(map[string]any{
		"code": "AP" + run, "name": e2ePrefix + " Anfahrtspauschale " + run, "category": "begleitung", "unit": "Einsatz",
		"priceCents": 500, "billingUnit": "per_visit", "validFrom": "2000-01-01", "active": true,
	})
	care := service(map[string]any{
		"code": "AU" + run, "name": e2ePrefix + " Unterstützung im Alltag " + run, "category": "begleitung", "unit": "hour",
		"priceCents": 3000, "billingUnit": "minutes", "validFrom": "2000-01-01", "active": true, "addonServiceTypeId": flat,
	})
	flatName := e2ePrefix + " Anfahrtspauschale " + run

	// Frau Meier is the fixture's client; Petra is its carer.
	frau := newDoubleWorldFor(t, office, lastMonthDay(), care, 60, false)
	petra := frau.f.employeeID
	visitDay := frau.f.day

	// Herr Meier lives in the same household, so he gets the same coordinates.
	today := truncateLocalDay(time.Now())
	herrBody := map[string]any{
		"firstName": e2ePrefix, "lastName": "Meier " + run, "birthDate": "1938-01-01", "careLevel": 2,
		"street": "Teststraße 1", "zip": "40217", "city": "Düsseldorf", "lat": 51.22, "lng": 6.78,
		"billingMode": "private", "status": "active", "startDate": day(today.AddDate(0, -3, 0)),
		"notes": "Automatischer End-to-End-Test, darf gelöscht werden", "contacts": []any{},
	}
	herr := office.must(t, http.StatusCreated, "POST", "/api/v1/clients", herrBody).object(t)["id"].(string)
	t.Cleanup(func() {
		herrBody["status"] = "ended"
		herrBody["endDate"] = day(today)
		office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+herr, herrBody)
	})

	var outageVisit feldVisit
	step("Petra besucht Frau Meier und Herrn Meier am selben Tag", func(t *testing.T) {
		frauVisit := frau.addSingle(t, 9, 60)

		plan := func(from, to string) {
			res := frau.f.createAssignment(t, map[string]any{
				"clientId": herr, "employeeId": petra, "serviceTypeId": care,
				"weekday": isoWeekday(visitDay), "startTime": from, "endTime": to,
				"validFrom": day(visitDay), "validTo": day(visitDay), "active": true, "notes": e2ePrefix + " " + run,
			}).object(t)
			id := res["id"].(string)
			root.Cleanup(func() { office.must(root, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+id, nil) })
		}
		plan("11:00", "12:00")
		plan("14:00", "15:30")
		path := fmt.Sprintf("/api/v1/visits?clientId=%s&employeeId=%s&date=%s", herr, petra, day(visitDay))
		items := office.must(t, http.StatusOK, "GET", path, nil).items(t)
		if len(items) != 2 {
			t.Fatalf("Herr Meier has %d visits on %s, want 2", len(items), day(visitDay))
		}
		var herrVisit feldVisit
		for _, item := range items {
			start, err := time.Parse(time.RFC3339, item["plannedStart"].(string))
			if err != nil {
				t.Fatal(err)
			}
			v := feldVisit{id: item["id"].(string), start: start}
			if start.In(time.Local).Hour() == 11 {
				herrVisit = v
			} else {
				outageVisit = v
			}
		}

		frau.f.publish(t)
		frau.work(t, frau.petra, frauVisit, 60)
		frau.work(t, frau.petra, herrVisit, 60)
	})

	step("Herr Meier sagt am Einsatztag den Besuch um 14:00 Uhr ab", func(t *testing.T) {
		at := time.Date(visitDay.Year(), visitDay.Month(), visitDay.Day(), 8, 15, 0, 0, time.Local)
		got := office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+outageVisit.id+"/cancel", cancelBody("client", "Arzttermin", at)).object(t)
		if got["status"] != "cancelled" || got["shortNotice"] != true {
			t.Fatalf("visit after the cancellation = %v, want an outage", got)
		}
	})

	var agreementID string
	step("Matthias vereinbart 2,50 € für Herrn Meier", func(t *testing.T) {
		monthStart := time.Date(visitDay.Year(), visitDay.Month(), 1, 0, 0, 0, 0, time.Local)
		created := office.must(t, http.StatusCreated, "POST", "/api/v1/clients/"+herr+"/addon-prices", map[string]any{
			"serviceTypeId": flat, "amountCents": 250, "validFrom": day(monthStart),
			"note": "gleicher Haushalt wie Frau Meier",
		}).object(t)
		agreementID = created["id"].(string)
		root.Cleanup(func() {
			office.must(root, http.StatusNoContent, "DELETE", "/api/v1/clients/"+herr+"/addon-prices/"+agreementID, nil)
		})
		if created["amountCents"] != 250.0 || created["serviceTypeName"] != flatName {
			t.Fatalf("agreement = %v, want 2,50 € for %s", created, flatName)
		}

		overlap := office.send(t, "POST", "/api/v1/clients/"+herr+"/addon-prices", map[string]any{
			"serviceTypeId": flat, "amountCents": 100, "validFrom": day(visitDay),
		}, nil)
		if overlap.status != http.StatusUnprocessableEntity {
			t.Fatalf("an overlapping agreement: status %d: %s, want 422", overlap.status, overlap.body)
		}
	})

	budgetPending := func(t *testing.T, client string) float64 {
		budget, _ := office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+client, nil).object(t)["budget"].(map[string]any)
		cents, _ := budget["pendingCents"].(float64)
		return cents
	}
	step("Das Budget zählt 2,50 € bei Herrn Meier und 5,00 € bei Frau Meier, der Ausfall nichts", func(t *testing.T) {
		// One hour at 30,00 € plus the add-on of the visit; the outage counts for nothing.
		if got := budgetPending(t, herr); got != 3250 {
			t.Errorf("Herr Meier: budget pending %v, want 32,50 €", got)
		}
		if got := budgetPending(t, frau.f.clientID); got != 3500 {
			t.Errorf("Frau Meier: budget pending %v, want 35,00 €", got)
		}
	})

	invoices := map[string]string{}
	bill := func(t *testing.T, client string, wantCents float64) {
		invoice := office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/generate", map[string]any{
			"clientId": client, "periodStart": day(visitDay), "periodEnd": day(visitDay),
		}).object(t)
		id := invoice["id"].(string)
		office.must(t, http.StatusOK, "POST", "/api/v1/invoices/"+id+"/issue", map[string]any{"confirmUnsigned": true})
		root.Cleanup(func() {
			office.must(root, http.StatusCreated, "POST", "/api/v1/invoices/"+id+"/cancel", map[string]any{"reason": e2ePrefix + " cleanup"})
		})
		invoices[client] = id
		if got := office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+id, nil).object(t)["totalCents"]; got != wantCents {
			t.Fatalf("invoice total %v, want %v", got, wantCents)
		}
	}
	step("Nicole rechnet beide Haushalte ab, der Ausfall trägt die vereinbarte Pauschale", func(t *testing.T) {
		// One hour, the outage planned for 90 minutes and the add-on of both visits at 2,50 €.
		bill(t, herr, 8000)
		bill(t, frau.f.clientID, 3500)

		lines := func(client string) []any {
			return office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+invoices[client], nil).object(t)["lines"].([]any)
		}
		var herrAddon, herrOutage map[string]any
		for _, l := range lines(herr) {
			line := l.(map[string]any)
			if strings.Contains(line["description"].(string), flatName) {
				herrAddon = line
			}
			if strings.HasPrefix(line["description"].(string), "Ausfall am ") {
				herrOutage = line
			}
		}
		if herrAddon == nil || !strings.Contains(herrAddon["description"].(string), "abweichende Vereinbarung") ||
			herrAddon["quantity"] != 2.0 || herrAddon["amountCents"] != 500.0 {
			t.Fatalf("lines of Herrn Meier = %v, want the add-on of both visits at 2,50 € named as agreed", lines(herr))
		}
		if want := "Ausfall am " + visitDay.Format("02.01.2006") + " (90 Minuten)"; herrOutage == nil || herrOutage["description"] != want || herrOutage["amountCents"] != 4500.0 {
			t.Fatalf("lines of Herrn Meier = %v, want %q worth 45,00 €", lines(herr), want)
		}
		for _, l := range lines(frau.f.clientID) {
			if line := l.(map[string]any); strings.Contains(line["description"].(string), "abweichende Vereinbarung") {
				t.Fatalf("Frau Meier's invoice names an agreement: %v", line)
			}
		}
	})

	text := func(t *testing.T, path string) string {
		return strings.Join(strings.Fields(pdftest.Text(office.must(t, http.StatusOK, "GET", path, nil).body)), " ")
	}
	step("Das Rechnungs-PDF nennt 2,50 € für Herrn Meier und 5,00 € für Frau Meier", func(t *testing.T) {
		herrPDF := text(t, "/api/v1/invoices/"+invoices[herr]+"/pdf")
		// The PDF cuts a long description, so only its start is certain.
		for _, want := range []string{flatName, "(abweichende", "Ausfall am", "(90 Minuten)", "2,50", "80,00"} {
			if !strings.Contains(herrPDF, want) {
				t.Errorf("invoice PDF of Herrn Meier lacks %q:\n%s", want, herrPDF)
			}
		}
		frauPDF := text(t, "/api/v1/invoices/"+invoices[frau.f.clientID]+"/pdf")
		for _, want := range []string{flatName, "5,00", "35,00"} {
			if !strings.Contains(frauPDF, want) {
				t.Errorf("invoice PDF of Frau Meier lacks %q:\n%s", want, frauPDF)
			}
		}
		if strings.Contains(frauPDF, "abweichende") {
			t.Errorf("invoice PDF of Frau Meier names an agreement:\n%s", frauPDF)
		}
	})

	step("Der Leistungsnachweis nennt die Vereinbarung nur bei Herrn Meier", func(t *testing.T) {
		herrProof := text(t, "/api/v1/invoices/"+invoices[herr]+"/proof.pdf")
		for _, want := range []string{"abweichend vereinbart: 2,50 € je Einsatz", "1 Ausfall", "abgerechnet: 2:30 Std."} {
			if !strings.Contains(herrProof, want) {
				t.Errorf("proof of Herrn Meier lacks %q:\n%s", want, herrProof)
			}
		}
		if frauProof := text(t, "/api/v1/invoices/"+invoices[frau.f.clientID]+"/proof.pdf"); strings.Contains(frauProof, "abweichend vereinbart") {
			t.Errorf("proof of Frau Meier names an agreement:\n%s", frauProof)
		}
	})

	step("Die Vereinbarung steht in der Änderungshistorie", func(t *testing.T) {
		versions, _ := office.must(t, http.StatusOK, "GET", "/api/v1/history/client_addon_price/"+agreementID, nil).object(t)["versions"].([]any)
		if len(versions) != 1 {
			t.Fatalf("history = %v, want the creation of the agreement", versions)
		}
	})
}
