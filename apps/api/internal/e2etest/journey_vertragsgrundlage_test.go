//go:build e2e

package e2etest

import (
	"net/http"
	"strings"
	"testing"
)

// The journey of the deploy milestone of the change vertragsgrundlage-auf-rechnung
// (task 3.1), walked through the public API: Frau Meier is cared for on two
// days of last month. The first day goes to her Pflegekasse, then she moves to
// private billing and the second day is billed to her. Both invoices name
// their Vertragsgrundlage in the PDF and in the detail, and the
// Leistungsnachweis of the month, opened without an invoice, names both.
// It carries no "Story:" tag: the scenarios are tagged on the story tests of
// story_vertragsgrundlage_test.go.
func TestJourneyVertragsgrundlage(t *testing.T) {
	w := newVertragWorld(t)
	last := lastMonthDay()
	earlier := last.AddDate(0, 0, -1)
	for isoWeekday(earlier) > 5 {
		earlier = earlier.AddDate(0, 0, -1)
	}
	step := func(name string, run func(t *testing.T)) {
		t.Helper()
		if !t.Run(name, run) {
			t.FailNow()
		}
	}

	var kasse, private string
	step("Der erste Tag geht an die Pflegekasse", func(t *testing.T) {
		w.bill(t, "assignment")
		w.serve(t, earlier, w.f.serviceTypeID)
		kasse = w.invoice(t, earlier)
	})
	step("Der zweite Tag wird privat abgerechnet", func(t *testing.T) {
		w.bill(t, "private")
		w.serve(t, last, w.f.serviceTypeID)
		private = w.invoice(t, last)
	})

	step("Beide Rechnungen nennen ihre Vertragsgrundlage im PDF", func(t *testing.T) {
		if text := w.text(t, "/api/v1/invoices/"+kasse+"/pdf"); !strings.Contains(text, "Vertragsgrundlage: § 45b SGB XI") ||
			!strings.Contains(text, "Abrechnung aufgrund Abtretungserklärung") {
			t.Errorf("Kassenrechnung:\n%s", text)
		}
		if text := w.text(t, "/api/v1/invoices/"+private+"/pdf"); !strings.Contains(text, "Vertragsgrundlage: Privat") ||
			strings.Contains(text, "Abtretungserklärung") || strings.Contains(text, "§ 45b SGB XI") {
			t.Errorf("Privatrechnung:\n%s", text)
		}
	})

	step("Das Rechnungsdetail liefert dieselben Werte", func(t *testing.T) {
		for id, want := range map[string]string{kasse: "§ 45b SGB XI", private: "Privat"} {
			detail := w.office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+id, nil).object(t)
			if basis, _ := detail["contractBasis"].([]any); len(basis) != 1 || basis[0] != want {
				t.Errorf("contractBasis = %v, want [%s]", detail["contractBasis"], want)
			}
		}
	})

	step("Der Leistungsnachweis des Monats nennt beide Grundlagen", func(t *testing.T) {
		text := w.text(t, "/api/v1/clients/"+w.f.clientID+"/proof.pdf?month="+last.Format("2006-01"))
		if want := w.payerName + " – § 45b SGB XI, Privat"; !strings.Contains(text, want) {
			t.Errorf("proof lacks %q:\n%s", want, text)
		}
	})

	step("Die Nachweise der Rechnungen nennen je ihre eigene Grundlage", func(t *testing.T) {
		if text := w.text(t, "/api/v1/invoices/"+kasse+"/proof.pdf"); !strings.Contains(text, "– § 45b SGB XI") || strings.Contains(text, "Privat") {
			t.Errorf("proof of the Kassenrechnung:\n%s", text)
		}
		if text := w.text(t, "/api/v1/invoices/"+private+"/proof.pdf"); !strings.Contains(text, "– Privat") || strings.Contains(text, "§ 45b SGB XI") {
			t.Errorf("proof of the Privatrechnung:\n%s", text)
		}
	})
}
