//go:build e2e

package e2etest

import (
	"fmt"
	"math"
	"net/http"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/pdf/pdftest"
)

// taktVisit is a visit that starts on the hour, with the check-in and the
// check-out given as minutes after it.
type taktVisit struct{ hour, in, out int }

// taktWorld plans a half-hour visit for each of visits for a fresh E2E client
// and has the E2E employee check in and out at the recorded times. The client
// is alone in its billing period, so a preview shows only these visits.
func taktWorld(t *testing.T, visits ...taktVisit) *feldFixture {
	t.Helper()
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	desk := feldSpot{51.22, 6.78}
	f := newFeldFixture(t, office, desk, feldSpot{51.20, 6.75})
	hours := make([]int, len(visits))
	for i, v := range visits {
		hours[i] = v.hour
	}
	f.planFor(t, 30, hours...)
	f.publish(t)
	employee := f.login(t)
	for _, tv := range visits {
		v := f.visits[tv.hour]
		for _, step := range []struct {
			action string
			after  int
		}{{"checkin", tv.in}, {"checkout", tv.out}} {
			at := v.start.Add(time.Duration(step.after) * time.Minute)
			if got := feldSend(t, employee, v, step.action, "", feldBody(at, desk)); got.status != http.StatusOK {
				t.Fatalf("%s at %s: status %d: %s", step.action, at.Format("15:04"), got.status, got.body)
			}
		}
	}
	return f
}

// billedLine is the single line the billing preview shows for the fixture's client.
func (f *feldFixture) billedLine(t *testing.T) map[string]any {
	t.Helper()
	query := fmt.Sprintf("clientId=%s&periodStart=%s&periodEnd=%s", f.clientID, day(f.day), day(f.day))
	preview := f.office.must(t, http.StatusOK, "GET", "/api/v1/invoices/billable?"+query, nil).object(t)
	lines, _ := preview["lines"].([]any)
	if len(lines) != 1 {
		t.Fatalf("preview has %d lines, want one: %v", len(lines), preview)
	}
	return lines[0].(map[string]any)
}

// wantBilled checks the minutes of a billing line and the amount they cost.
func wantBilled(t *testing.T, line map[string]any, minutes int) {
	t.Helper()
	price, _ := line["unitPriceCents"].(float64)
	wantAmount := math.Round(float64(minutes) * price / 60)
	if line["quantityMinutes"] != float64(minutes) || line["amountCents"] != wantAmount {
		t.Fatalf("billing line = %v, want %d minutes costing %v cents", line, minutes, wantAmount)
	}
}

func TestStoriesAbrechnungstakt(t *testing.T) {
	// Story: abrechnungstakt: Angefangene Viertelstunde wird berechnet
	t.Run("Angefangene Viertelstunde wird berechnet", func(t *testing.T) {
		f := taktWorld(t, taktVisit{10, 2, 40})
		wantBilled(t, f.billedLine(t), 45)
	})

	// Story: abrechnungstakt: Volle Viertelstunde bleibt unverändert
	t.Run("Volle Viertelstunde bleibt unverändert", func(t *testing.T) {
		f := taktWorld(t, taktVisit{10, 0, 45})
		wantBilled(t, f.billedLine(t), 45)
	})

	// Story: abrechnungstakt: Aufrunden je Einsatz
	t.Run("Aufrunden je Einsatz", func(t *testing.T) {
		f := taktWorld(t, taktVisit{10, 0, 20}, taktVisit{11, 0, 20})
		line := f.billedLine(t)
		wantBilled(t, line, 60)
		if line["visitCount"] != float64(2) {
			t.Fatalf("billing line = %v, want both visits in it", line)
		}
	})

	// Story: abrechnungstakt: Ist-Zeit bleibt gespeichert
	t.Run("Ist-Zeit bleibt gespeichert", func(t *testing.T) {
		f := taktWorld(t, taktVisit{10, 2, 40})

		invoice := f.office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/generate", map[string]any{
			"clientId": f.clientID, "periodStart": day(f.day), "periodEnd": day(f.day),
		}).object(t)
		invoiceID := invoice["id"].(string)
		f.office.must(t, http.StatusOK, "POST", "/api/v1/invoices/"+invoiceID+"/issue", map[string]any{"confirmUnsigned": true})
		t.Cleanup(func() {
			f.office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/"+invoiceID+"/cancel",
				map[string]any{"reason": e2ePrefix + " cleanup"})
		})
		stored := f.office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+invoiceID, nil).object(t)
		lines, _ := stored["lines"].([]any)
		if len(lines) != 1 {
			t.Fatalf("invoice lines = %v, want one", stored["lines"])
		}
		wantBilled(t, lines[0].(map[string]any), 45)

		visit := f.office.must(t, http.StatusOK, "GET", "/api/v1/visits/"+f.visits[10].id, nil).object(t)
		got := parseTime(t, visit["actualStart"]).In(time.Local).Format("15:04") + "-" +
			parseTime(t, visit["actualEnd"]).In(time.Local).Format("15:04")
		if got != "10:02-10:40" {
			t.Fatalf("visit ran %s, want the checked times 10:02-10:40", got)
		}

		proof := f.office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+invoiceID+"/proof.pdf", nil)
		text := pdftest.Text(proof.body)
		for _, want := range []string{"10:02", "10:40", "0:38"} {
			if !strings.Contains(text, want) {
				t.Errorf("proof lacks %q, want the checked times and their 38 minutes:\n%s", want, text)
			}
		}
	})

	// Story: feldapp: Zu langer Einsatz braucht einen Kommentar
	t.Run("Zu langer Einsatz braucht einen Kommentar", func(t *testing.T) {
		pending(t, "Check-out kennt keinen Kommentar zur Abweichung")
	})

	// Story: feldapp: Zu kurzer Einsatz braucht einen Kommentar
	t.Run("Zu kurzer Einsatz braucht einen Kommentar", func(t *testing.T) {
		pending(t, "Check-out kennt keinen Kommentar zur Abweichung")
	})

	// Story: feldapp: Abweichung bis 30 Minuten
	t.Run("Abweichung bis 30 Minuten", func(t *testing.T) {
		pending(t, "Check-out kennt keinen Kommentar zur Abweichung")
	})
}
