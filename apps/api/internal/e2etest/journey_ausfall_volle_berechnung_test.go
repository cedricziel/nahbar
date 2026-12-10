//go:build e2e

package e2etest

import (
	"net/http"
	"strings"
	"testing"

	"matthias/api/internal/pdf/pdftest"
)

// The journey of the deploy milestone of the change ausfall-volle-berechnung,
// walked through the public API: a client cancels a visit planned for 90
// minutes on the day of the visit, and the office bills the month. The outage
// bills the planned 90 minutes, shows as "Ausfall (90 Minuten)" on the proof
// and leaves the Entlastungsbetrag untouched.
// It carries no "Story:" tag: the scenarios are tagged on TestStoriesEinsatzkorrekturen.
func TestJourneyAusfallVolleBerechnung(t *testing.T) {
	a := newAbsageWorld(t, 90, false, 10)
	office := a.f.office
	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !t.Run(name, run) {
			t.FailNow()
		}
	}

	step("Die Kundin sagt am Einsatztag ab", func(t *testing.T) {
		got := a.mustCancel(t, 10, cancelBody("client", "Arzttermin", a.at(0, 8, 15)))
		if got["status"] != "cancelled" || got["shortNotice"] != true {
			t.Fatalf("visit after the cancellation = %v, want an outage", got)
		}
	})

	step("Die Abrechnungsvorschau zeigt 90 Minuten", func(t *testing.T) {
		wantBilled(t, lineOf(t, a.billable(t)), 90)
	})

	var invoiceID string
	step("Die Rechnung enthält den Ausfall mit der geplanten Dauer", func(t *testing.T) {
		invoice := office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/generate", map[string]any{
			"clientId": a.f.clientID, "periodStart": day(a.f.day), "periodEnd": day(a.f.day),
		}).object(t)
		invoiceID = invoice["id"].(string)
		office.must(t, http.StatusOK, "POST", "/api/v1/invoices/"+invoiceID+"/issue", map[string]any{})
		t.Cleanup(func() {
			office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/"+invoiceID+"/cancel", map[string]any{"reason": e2ePrefix + " cleanup"})
		})
		lines, _ := office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+invoiceID, nil).object(t)["lines"].([]any)
		if len(lines) != 1 {
			t.Fatalf("invoice lines = %v, want the outage alone", lines)
		}
		line := lines[0].(map[string]any)
		wantBilled(t, line, 90)
		if want := "Ausfall am " + a.f.day.Format("02.01.2006") + " (90 Minuten)"; line["description"] != want {
			t.Fatalf("line text = %v, want %q", line["description"], want)
		}
	})

	step("Der Leistungsnachweis zeigt „Ausfall (90 Minuten)“", func(t *testing.T) {
		proof := office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+invoiceID+"/proof.pdf", nil)
		if text := strings.Join(strings.Fields(pdftest.Text(proof.body)), " "); !strings.Contains(text, "Ausfall (90 Minuten)") {
			t.Fatalf("proof lacks the outage:\n%s", text)
		}
	})

	step("Der Entlastungsbetrag bleibt unberührt", func(t *testing.T) {
		client := office.must(t, http.StatusOK, "GET", "/api/v1/clients/"+a.f.clientID, nil).object(t)
		if budget, _ := client["budget"].(map[string]any); budget["pendingCents"] != 0.0 {
			t.Fatalf("budget = %v, want the outage to count for nothing", budget)
		}
	})
}
