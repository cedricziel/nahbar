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

// absageWorld is an E2E client with visits on a past weekday that the office
// can still cancel: one per hour, each as long as minutes, published or not.
// Petra is the login of the employee who holds them.
type absageWorld struct {
	f     *feldFixture
	petra *session
}

func newAbsageWorld(t *testing.T, minutes int, publish bool, hours ...int) *absageWorld {
	t.Helper()
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	f := newFeldFixture(t, office, feldSpot{51.22, 6.78}, feldSpot{51.20, 6.75})
	f.inLastMonth()
	f.planFor(t, minutes, hours...)
	if publish {
		f.publish(t)
	}
	return &absageWorld{f: f, petra: f.login(t)}
}

// at is the clock time on the day of the visits, shifted by daysAfter days.
func (w *absageWorld) at(daysAfter, hour, minute int) time.Time {
	d := w.f.day.AddDate(0, 0, daysAfter)
	return time.Date(d.Year(), d.Month(), d.Day(), hour, minute, 0, 0, time.Local)
}

func cancelBody(by, reason string, at time.Time) map[string]any {
	body := map[string]any{"status": "cancelled", "cancelledBy": by, "reason": reason}
	if !at.IsZero() {
		body["cancelledAt"] = at.Format(time.RFC3339)
	}
	return body
}

func (w *absageWorld) cancel(t *testing.T, hour int, body map[string]any) response {
	t.Helper()
	return w.f.office.send(t, "POST", "/api/v1/visits/"+w.f.visits[hour].id+"/cancel", body, nil)
}

func (w *absageWorld) mustCancel(t *testing.T, hour int, body map[string]any) map[string]any {
	t.Helper()
	res := w.cancel(t, hour, body)
	if res.status != http.StatusOK {
		t.Fatalf("cancel the visit at %d: status %d: %s", hour, res.status, res.body)
	}
	return res.object(t)
}

func (w *absageWorld) stored(t *testing.T, hour int) map[string]any {
	t.Helper()
	return w.f.office.must(t, http.StatusOK, "GET", "/api/v1/visits/"+w.f.visits[hour].id, nil).object(t)
}

// billable is what the billing preview shows for the day of the visits.
func (w *absageWorld) billable(t *testing.T) map[string]any {
	t.Helper()
	query := fmt.Sprintf("clientId=%s&periodStart=%s&periodEnd=%s", w.f.clientID, day(w.f.day), day(w.f.day))
	return w.f.office.must(t, http.StatusOK, "GET", "/api/v1/invoices/billable?"+query, nil).object(t)
}

func (w *absageWorld) wantNothingBilled(t *testing.T) {
	t.Helper()
	if got := w.billable(t); got["visitCount"] != float64(0) {
		t.Fatalf("billing preview = %v, want no visit in it", got)
	}
}

// notices lists the notices Petra sees.
func (w *absageWorld) notices(t *testing.T) []map[string]any {
	t.Helper()
	return w.petra.must(t, http.StatusOK, "GET", "/api/v1/notices", nil).items(t)
}

// cancellationEvent is the audit entry of the cancellation of the visit.
func (w *absageWorld) cancellationEvent(t *testing.T, hour int) map[string]any {
	t.Helper()
	path := "/api/v1/changes?entityId=" + w.f.visits[hour].id + "&limit=100"
	for _, item := range w.f.office.must(t, http.StatusOK, "GET", path, nil).items(t) {
		if item["kind"] == "event" && item["action"] == "cancel" {
			return item
		}
	}
	return nil
}

// localWhen is how a notice names the start of a visit.
func localWhen(start time.Time) string {
	local := start.In(time.Local)
	weekdays := []string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"}
	return fmt.Sprintf("%s, %s Uhr", weekdays[local.Weekday()], local.Format("15:04"))
}

// lineOf is the single line of a billing preview.
func lineOf(t *testing.T, preview map[string]any) map[string]any {
	t.Helper()
	lines, _ := preview["lines"].([]any)
	if len(lines) != 1 {
		t.Fatalf("preview has %d lines, want one: %v", len(lines), preview)
	}
	return lines[0].(map[string]any)
}

func TestStoriesEinsatzkorrekturen(t *testing.T) {
	w := newPlanWorld(t)

	// Story: einsatzkorrekturen: Kunde sagt ab
	t.Run("Kunde sagt ab", func(t *testing.T) {
		a := newAbsageWorld(t, 60, false, 10)
		at := a.at(-1, 16, 30)

		got := a.mustCancel(t, 10, cancelBody("client", "Arzttermin", at))
		if got["status"] != "cancelled" || got["statusReason"] != "Arzttermin" || got["cancelledBy"] != "client" ||
			!parseTime(t, got["cancelledAt"]).Equal(at) {
			t.Fatalf("visit after the cancellation = %v, want cancelled by the client at %s with the reason", got, at)
		}
		if stored := a.stored(t, 10); stored["cancelledBy"] != "client" || stored["statusReason"] != "Arzttermin" {
			t.Fatalf("stored visit = %v, want who cancelled and why", stored)
		}
		after, _ := a.cancellationEvent(t, 10)["after"].(map[string]any)
		if after["reason"] != "Arzttermin" || after["cancelledBy"] != "client" {
			t.Fatalf("audit entry after = %v, want the reason and who cancelled", after)
		}
	})

	// Story: einsatzkorrekturen: Dienst sagt ab
	t.Run("Dienst sagt ab", func(t *testing.T) {
		a := newAbsageWorld(t, 60, false, 10)

		got := a.mustCancel(t, 10, cancelBody("service", "Keine Vertretung verfügbar", a.at(-1, 16, 30)))
		if got["status"] != "cancelled" || got["cancelledBy"] != "service" || got["statusReason"] != "Keine Vertretung verfügbar" {
			t.Fatalf("visit after the cancellation = %v, want cancelled by the service", got)
		}
	})

	// Story: einsatzkorrekturen: Ohne Grund
	t.Run("Ohne Grund", func(t *testing.T) {
		planned := w.plan(t, w.client(t)["id"].(string), w.employee(t, "E2E Team"), "09:00", "10:00")

		res := w.office.send(t, "POST", "/api/v1/visits/"+planned["id"].(string)+"/cancel",
			map[string]any{"status": "cancelled", "cancelledBy": "client", "reason": " "}, nil)
		if message, _ := res.object(t)["message"].(string); res.status != http.StatusBadRequest || !strings.Contains(message, "Grund") {
			t.Fatalf("cancelling without reason: status %d: %s, want 400 asking for a reason", res.status, res.body)
		}
		stored := w.office.must(t, http.StatusOK, "GET", "/api/v1/visits/"+planned["id"].(string), nil).object(t)
		if stored["status"] != "planned" {
			t.Fatalf("visit status %v, want it still planned", stored["status"])
		}
	})

	// Story: einsatzkorrekturen: Ohne Angabe, wer abgesagt hat
	t.Run("Ohne Angabe, wer abgesagt hat", func(t *testing.T) {
		a := newAbsageWorld(t, 60, false, 10)

		res := a.cancel(t, 10, cancelBody("", "Arzttermin", a.at(-1, 16, 30)))
		if message, _ := res.object(t)["message"].(string); res.status != http.StatusBadRequest || !strings.Contains(message, "Kunde") || !strings.Contains(message, "Dienst") {
			t.Fatalf("cancelling without a caller: status %d: %s, want 400 asking for client or service", res.status, res.body)
		}
		if got := a.stored(t, 10)["status"]; got != "planned" {
			t.Fatalf("visit status %v, want it still planned", got)
		}
	})

	// Story: einsatzkorrekturen: Absagezeitpunkt liegt in der Zukunft
	t.Run("Absagezeitpunkt liegt in der Zukunft", func(t *testing.T) {
		a := newAbsageWorld(t, 60, false, 10)

		res := a.cancel(t, 10, cancelBody("client", "Arzttermin", time.Now().Add(2*time.Hour)))
		if message, _ := res.object(t)["message"].(string); res.status != http.StatusBadRequest || !strings.Contains(message, "Zukunft") {
			t.Fatalf("cancelling in the future: status %d: %s, want 400 naming the future", res.status, res.body)
		}
		if got := a.stored(t, 10); got["status"] != "planned" || got["cancelledAt"] != nil {
			t.Fatalf("visit after the refusal = %v, want it unchanged", got)
		}
	})

	// Story: einsatzkorrekturen: Kundin sagt am Einsatztag ab
	t.Run("Kundin sagt am Einsatztag ab", func(t *testing.T) {
		a := newAbsageWorld(t, 90, false, 10)

		got := a.mustCancel(t, 10, cancelBody("client", "Arzttermin", a.at(0, 8, 15)))
		if got["status"] != "cancelled" || got["shortNotice"] != true {
			t.Fatalf("visit after the cancellation = %v, want an outage (cancelled, short notice)", got)
		}
		line := lineOf(t, a.billable(t))
		wantBilled(t, line, 90)
	})

	// Story: einsatzkorrekturen: Ausfall zählt eine Stunde auch bei kürzerem Einsatz
	t.Run("Ausfall zählt eine Stunde auch bei kürzerem Einsatz", func(t *testing.T) {
		a := newAbsageWorld(t, 30, false, 10)

		a.mustCancel(t, 10, cancelBody("client", "Arzttermin", a.at(0, 8, 15)))
		wantBilled(t, lineOf(t, a.billable(t)), 30)
	})

	// Story: einsatzkorrekturen: Dienst sagt am Einsatztag ab
	t.Run("Dienst sagt am Einsatztag ab", func(t *testing.T) {
		a := newAbsageWorld(t, 60, false, 10)

		got := a.mustCancel(t, 10, cancelBody("service", "Keine Vertretung verfügbar", a.at(0, 8, 15)))
		if got["status"] != "cancelled" || got["shortNotice"] != false {
			t.Fatalf("visit after the cancellation = %v, want cancelled but no outage", got)
		}
		a.wantNothingBilled(t)
	})

	// Story: einsatzkorrekturen: Ausfall steht in der Rechnung
	t.Run("Ausfall steht in der Rechnung", func(t *testing.T) {
		a := newAbsageWorld(t, 90, false, 10)
		a.mustCancel(t, 10, cancelBody("client", "Arzttermin", a.at(0, 8, 15)))

		invoice := a.f.office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/generate", map[string]any{
			"clientId": a.f.clientID, "periodStart": day(a.f.day), "periodEnd": day(a.f.day),
		}).object(t)
		invoiceID := invoice["id"].(string)
		issued := a.f.office.must(t, http.StatusOK, "POST", "/api/v1/invoices/"+invoiceID+"/issue", map[string]any{}).object(t)
		t.Cleanup(func() {
			a.f.office.must(t, http.StatusCreated, "POST", "/api/v1/invoices/"+invoiceID+"/cancel",
				map[string]any{"reason": e2ePrefix + " cleanup"})
		})
		stored := a.f.office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+invoiceID, nil).object(t)
		lines, _ := stored["lines"].([]any)
		if issued["status"] != "issued" || len(lines) != 1 {
			t.Fatalf("invoice = %v, want it issued without a signature with one line", stored)
		}
		line := lines[0].(map[string]any)
		wantBilled(t, line, 90)
		if want := "Ausfall am " + a.f.day.Format("02.01.2006") + " (90 Minuten)"; line["description"] != want {
			t.Fatalf("line text = %v, want %q", line["description"], want)
		}
		if got := a.stored(t, 10); got["invoiceId"] != invoiceID || got["status"] != "cancelled" {
			t.Fatalf("visit after invoicing = %v, want it cancelled and on the invoice", got)
		}
		proof := a.f.office.must(t, http.StatusOK, "GET", "/api/v1/invoices/"+invoiceID+"/proof.pdf", nil)
		if text := pdftest.Text(proof.body); !strings.Contains(strings.Join(strings.Fields(text), " "), "Ausfall (90 Minuten)") {
			t.Fatalf("proof lacks the outage:\n%s", text)
		}
	})

	// Story: einsatzkorrekturen: Kundin sagt am Vortag ab
	t.Run("Kundin sagt am Vortag ab", func(t *testing.T) {
		a := newAbsageWorld(t, 60, false, 10)

		got := a.mustCancel(t, 10, cancelBody("client", "Arzttermin", a.at(-1, 16, 30)))
		if got["status"] != "cancelled" || got["shortNotice"] != false {
			t.Fatalf("visit after the cancellation = %v, want cancelled but no outage", got)
		}
		a.wantNothingBilled(t)
	})

	// Story: einsatzkorrekturen: Gestrichener Einsatz bleibt sichtbar
	t.Run("Gestrichener Einsatz bleibt sichtbar", func(t *testing.T) {
		// 06:00, because the demo carer is a full-timer whose tours fill the
		// planning day from 08:00 on.
		planned := w.plan(t, w.client(t)["id"].(string), w.petra.employeeID, "06:00", "07:00")
		w.publish(t, w.nicole)

		w.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+planned["id"].(string)+"/cancel",
			cancelBody("client", e2ePrefix+" Absage", time.Time{}))

		seen := planFind(w.visits(t, w.petra), planned["id"].(string))
		if seen == nil || seen["status"] != "cancelled" {
			t.Fatalf("Petra's visit after the cancellation: %v, want it listed as cancelled", seen)
		}
	})

	// Story: einsatzkorrekturen: Petra erfährt von der Absage
	t.Run("Petra erfährt von der Absage", func(t *testing.T) {
		a := newAbsageWorld(t, 60, true, 10)
		if got := a.notices(t); len(got) != 0 {
			t.Fatalf("Petra's notices before the cancellation = %v, want none", got)
		}

		a.mustCancel(t, 10, cancelBody("client", "Frau Meier ist im Krankenhaus", a.at(-1, 16, 30)))

		got := a.notices(t)
		want := fmt.Sprintf("Einsatz bei %s am %s, wurde vom Kunden abgesagt", a.f.clientName, localWhen(a.f.visits[10].start))
		if len(got) != 1 || got[0]["text"] != want || got[0]["readAt"] != nil || got[0]["visitId"] != a.f.visits[10].id {
			t.Fatalf("Petra's notices = %v, want one unread notice %q for the visit", got, want)
		}
		if strings.Contains(fmt.Sprint(got[0]), "Krankenhaus") {
			t.Fatalf("notice = %v, want it without the reason", got[0])
		}
		if unread := a.petra.must(t, http.StatusOK, "GET", "/api/v1/notices", nil).object(t)["unread"]; unread != float64(1) {
			t.Fatalf("unread notices = %v, want 1", unread)
		}
	})

	// Story: einsatzkorrekturen: Absage eines Entwurfs
	t.Run("Absage eines Entwurfs", func(t *testing.T) {
		a := newAbsageWorld(t, 60, false, 10)

		a.mustCancel(t, 10, cancelBody("client", "Arzttermin", a.at(-1, 16, 30)))

		if got := a.notices(t); len(got) != 0 {
			t.Fatalf("Petra's notices after cancelling a draft = %v, want none", got)
		}
	})
}
