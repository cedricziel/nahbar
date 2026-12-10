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
	f.inLastMonth(t)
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
		const comment = "Frau Meier wollte noch spazieren gehen"
		d := newDeviationWorld(t, 10)
		d.wantCommentRequired(t, 100)
		done := d.checkout(t, 100, comment)
		if done.status != http.StatusOK || done.object(t)["deviationComment"] != comment || done.object(t)["notes"] != "" {
			t.Fatalf("check-out with a comment: status %d: %s, want it stored apart from the notes", done.status, done.body)
		}
		stored := d.f.office.must(t, http.StatusOK, "GET", "/api/v1/visits/"+d.visit.id, nil).object(t)
		if stored["status"] != "completed" || stored["deviationComment"] != comment {
			t.Fatalf("visit the office sees = %v, want completed with the comment", stored)
		}
	})

	// Story: feldapp: Zu kurzer Einsatz braucht einen Kommentar
	t.Run("Zu kurzer Einsatz braucht einen Kommentar", func(t *testing.T) {
		newDeviationWorld(t, 10).wantCommentRequired(t, 25)
	})

	// Story: feldapp: Abweichung bis 30 Minuten
	t.Run("Abweichung bis 30 Minuten", func(t *testing.T) {
		for _, minutes := range []int{90, 30} {
			got := newDeviationWorld(t, 10).checkout(t, minutes, "")
			if got.status != http.StatusOK || got.object(t)["status"] != "completed" {
				t.Fatalf("check-out after %d minutes without a comment: status %d: %s, want 200", minutes, got.status, got.body)
			}
		}
	})
}

// deviationWorld is a visit at Frau Meier's from hour:00 to hour+1:00 that
// the E2E employee has started on time.
type deviationWorld struct {
	f        *feldFixture
	employee *session
	visit    feldVisit
	desk     feldSpot
}

func newDeviationWorld(t *testing.T, hour int) *deviationWorld {
	t.Helper()
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	d := &deviationWorld{desk: feldSpot{51.22, 6.78}}
	d.f = newFeldFixture(t, office, d.desk, feldSpot{51.20, 6.75})
	d.f.plan(t, hour)
	d.f.publish(t)
	d.employee = d.f.login(t)
	d.visit = d.f.visits[hour]
	if got := feldSend(t, d.employee, d.visit, "checkin", "", feldBody(d.visit.start, d.desk)); got.status != http.StatusOK {
		t.Fatalf("check-in: status %d: %s", got.status, got.body)
	}
	return d
}

// checkout stops the visit the given minutes after its start.
func (d *deviationWorld) checkout(t *testing.T, minutes int, comment string) response {
	t.Helper()
	body := feldBody(d.visit.start.Add(time.Duration(minutes)*time.Minute), d.desk)
	if comment != "" {
		body["deviationComment"] = comment
	}
	return feldSend(t, d.employee, d.visit, "checkout", "", body)
}

// wantCommentRequired checks that stopping after minutes is refused for the
// missing comment and leaves the visit running.
func (d *deviationWorld) wantCommentRequired(t *testing.T, minutes int) {
	t.Helper()
	got := d.checkout(t, minutes, "")
	fields, _ := got.object(t)["fields"].(map[string]any)
	if got.status != http.StatusUnprocessableEntity || fields["deviationComment"] != "required" {
		t.Fatalf("check-out after %d minutes without a comment: status %d: %s, want 422 for deviationComment", minutes, got.status, got.body)
	}
	if status := d.f.office.must(t, http.StatusOK, "GET", "/api/v1/visits/"+d.visit.id, nil).object(t)["status"]; status != "in_progress" {
		t.Fatalf("visit after the refused check-out is %v, want in_progress", status)
	}
}
