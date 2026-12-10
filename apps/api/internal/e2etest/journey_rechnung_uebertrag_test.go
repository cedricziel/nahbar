//go:build e2e

package e2etest

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/pdf/pdftest"
)

// carriedVisitDay plans one half-hour visit of the fixture on its current day,
// has the E2E employee work it, so the day can be billed on its own. The
// employee logs in on the first call.
func carriedVisitDay(t *testing.T, f *feldFixture, employee **session) {
	t.Helper()
	desk := feldSpot{51.22, 6.78}
	f.planFor(t, 30, 9)
	f.publish(t)
	if *employee == nil {
		*employee = f.login(t)
	}
	v := f.visits[9]
	feldSend(t, *employee, v, "checkin", "", feldBody(v.start, desk)).expectStatus(t, http.StatusOK)
	feldSend(t, *employee, v, "checkout", "", feldBody(v.start.Add(30*time.Minute), desk)).expectStatus(t, http.StatusOK)
}

// The journey of the deploy milestone of the change
// rechnung-mahnsperre-uebertrag (task 3.6), walked as one story through the
// public API: Frau Meier pays half of an invoice, Matthias carries the rest
// over, the next invoice shows it as its own line and the total adds up, and
// a dunning block on another invoice keeps the reminder from being sent. It
// carries no "Story:" tag: the scenarios are tagged on the finer tests of the
// api package.
func TestJourneyRechnungMahnsperreUebertrag(t *testing.T) {
	journey := t
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	f := newFeldFixture(t, office, feldSpot{51.22, 6.78}, feldSpot{51.20, 6.75})
	f.inLastMonth(t)
	// Both days stay in the previous month, whose invoices need no release.
	secondDay := f.day
	f.day = secondDay.AddDate(0, 0, -1)
	var employee *session
	carriedVisitDay(t, f, &employee)
	first := f.day
	f.day = secondDay
	carriedVisitDay(t, f, &employee)

	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !t.Run(name, run) {
			t.FailNow()
		}
	}
	generate := func(t *testing.T, d time.Time) map[string]any {
		t.Helper()
		return office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/generate", map[string]any{
			"clientId": f.clientID, "periodStart": day(d), "periodEnd": day(d),
		}).object(t)
	}
	issue := func(t *testing.T, id string) map[string]any {
		t.Helper()
		return office.must(t, http.StatusOK, "POST", "/api/v1/invoices/"+id+"/issue", map[string]any{"confirmUnsigned": true}).object(t)
	}
	carryovers := func(t *testing.T) []map[string]any {
		t.Helper()
		return office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+f.clientID+"/carryovers", nil).items(t)
	}

	var oldID, oldNumber, paymentID string
	var total, rest int
	step("Frau Meier zahlt die Hälfte der ausgestellten Rechnung", func(t *testing.T) {
		invoice := generate(t, first)
		oldID = invoice["id"].(string)
		oldNumber = issue(t, oldID)["number"].(string)
		// The invoices outlive the steps: they are cancelled when the journey ends.
		journey.Cleanup(func() {
			office.must(journey, http.StatusCreated, "POST", "/api/v1/invoices/"+oldID+"/cancel", map[string]any{"reason": e2ePrefix + " cleanup"})
		})
		total = int(invoice["totalCents"].(float64))
		paid := total / 2
		rest = total - paid
		if paid <= 0 || rest <= 0 {
			t.Fatalf("invoice over %d cents cannot be split in two", total)
		}

		got := office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/"+oldID+"/payments", map[string]any{
			"kind": "payment", "amountCents": paid, "date": day(time.Now()), "method": "ueberweisung",
		}).object(t)

		if got["paymentState"] != "partial" || got["openCents"] != float64(rest) {
			t.Fatalf("invoice after the payment = %v, want partial with %d open", got, rest)
		}
	})

	step("Matthias überträgt den Rest auf die Folgerechnung", func(t *testing.T) {
		got := office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/"+oldID+"/payments", map[string]any{
			"kind": "carryover", "date": day(time.Now()),
		}).object(t)
		for _, raw := range got["payments"].([]any) {
			if p := raw.(map[string]any); p["kind"] == "carryover" {
				paymentID = p["id"].(string)
			}
		}
		// The rest is taken back before the invoice is cancelled at the end.
		journey.Cleanup(func() {
			office.send(journey, "DELETE", "/api/v1/invoices/"+oldID+"/payments/"+paymentID, nil, nil)
		})

		if got["paymentState"] != "carried" || got["status"] != "paid" || got["openCents"] != 0.0 || got["carriedCents"] != float64(rest) {
			t.Fatalf("invoice after the carry-over = %v, want carried, paid, nothing open and %d carried", got, rest)
		}
		open := carryovers(t)
		if len(open) != 1 || open[0]["amountCents"] != float64(rest) || open[0]["invoiceNumber"] != oldNumber {
			t.Fatalf("open carry-overs = %v, want %d cents from %s", open, rest, oldNumber)
		}
		for _, item := range office.must(t, http.StatusOK, "GET", "/api/v1/dunning", nil).items(t) {
			if item["invoiceId"] == oldID {
				t.Fatalf("the carried invoice is on the dunning list: %v", item)
			}
		}
	})

	var newID string
	newCancelled := false
	step("Die Folgerechnung enthält den Übertrag als Position", func(t *testing.T) {
		invoice := generate(t, secondDay)
		newID = invoice["id"].(string)

		var carried []map[string]any
		var billed int
		for _, raw := range invoice["lines"].([]any) {
			line := raw.(map[string]any)
			if strings.HasPrefix(line["description"].(string), "Übertrag aus Rechnung") {
				carried = append(carried, line)
			} else {
				billed += int(line["amountCents"].(float64))
			}
		}
		if len(carried) != 1 || carried[0]["description"] != "Übertrag aus Rechnung "+oldNumber || carried[0]["amountCents"] != float64(rest) {
			t.Fatalf("carry-over lines = %v, want one over %d cents from %s", carried, rest, oldNumber)
		}
		if invoice["totalCents"] != float64(billed+rest) {
			t.Fatalf("total = %v, want the visits (%d) plus the carry-over (%d)", invoice["totalCents"], billed, rest)
		}
		if got := carryovers(t); len(got) != 0 {
			t.Fatalf("carry-overs %v are still open while the draft carries them", got)
		}

		issue(t, newID)
		journey.Cleanup(func() {
			if !newCancelled {
				office.must(journey, http.StatusCreated, "POST", "/api/v1/invoices/"+newID+"/cancel", map[string]any{"reason": e2ePrefix + " cleanup"})
			}
		})
		text := strings.Join(strings.Fields(pdftest.Text(office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+newID+"/pdf", nil).body)), " ")
		if !strings.Contains(text, "Übertrag aus Rechnung "+oldNumber) {
			t.Errorf("invoice PDF lacks the carry-over line:\n%s", text)
		}
	})

	step("Die Rechnung mit dem Übertrag lässt sich erst nach dem Zurücknehmen stornieren", func(t *testing.T) {
		office.must(t, http.StatusConflict, "DELETE", "/api/v1/invoices/"+oldID+"/payments/"+paymentID, nil)
		refused := office.must(t, http.StatusConflict, "POST", "/api/v1/invoices/"+oldID+"/cancel", map[string]any{"reason": "zu früh"}).object(t)
		if msg, _ := refused["message"].(string); !strings.Contains(msg, "Übertrag") {
			t.Fatalf("refusal %v, want the hint to take the carry-over back first", refused)
		}
	})

	step("Eine Mahnsperre verhindert die Mahnung", func(t *testing.T) {
		office.must(t, http.StatusOK, "PUT", "/api/v1/invoices/"+newID+"/dunning-block", map[string]any{"reason": "Klärung mit der Pflegekasse"})

		refused := office.must(t, http.StatusConflict, "POST", "/api/v1/invoices/"+newID+"/dunning", map[string]any{"fromLevel": 0}).object(t)

		if msg, _ := refused["message"].(string); !strings.Contains(msg, "Mahnsperre") || strings.Contains(msg, "Pflegekasse") {
			t.Fatalf("refusal %v, want the block without its reason", refused)
		}
		got := office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+newID, nil).object(t)
		if block, _ := got["dunningBlock"].(map[string]any); block["active"] != true {
			t.Fatalf("invoice = %v, want an active dunning block", got["dunningBlock"])
		}
		office.must(t, http.StatusOK, "DELETE", "/api/v1/invoices/"+newID+"/dunning-block", nil)
	})

	step("Der Übertrag ist nach dem Storno der Folgerechnung wieder offen", func(t *testing.T) {
		office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/"+newID+"/cancel", map[string]any{"reason": e2ePrefix + " Storno der Folgerechnung"})
		newCancelled = true

		open := carryovers(t)
		if len(open) != 1 || open[0]["amountCents"] != float64(rest) {
			t.Fatalf("open carry-overs after the cancel = %v, want the rest of %d cents again", open, rest)
		}
		got := office.must(t, http.StatusOK, "DELETE", "/api/v1/invoices/"+oldID+"/payments/"+paymentID, nil).object(t)
		if got["status"] != "issued" || got["openCents"] != float64(rest) {
			t.Fatalf("old invoice after taking the carry-over back = %v, want %d open", got, rest)
		}
	})
}
