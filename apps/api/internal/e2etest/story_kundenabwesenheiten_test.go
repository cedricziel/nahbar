//go:build e2e

package e2etest

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// absenceWorld is an E2E client with visits on a workday a few weeks ahead,
// where the office can still plan: one per hour, published or not. An absence
// from the day before to the day after covers them.
type absenceWorld struct {
	f *feldFixture
}

func newAbsenceWorld(t *testing.T, publish bool, hours ...int) *absenceWorld {
	t.Helper()
	w := newAbsenceWorldWithoutVisits(t)
	w.f.planFor(t, 60, hours...)
	if publish {
		w.f.publish(t)
	}
	return w
}

func newAbsenceWorldWithoutVisits(t *testing.T) *absenceWorld {
	t.Helper()
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	f := newFeldFixture(t, office, feldSpot{51.22, 6.78}, feldSpot{51.20, 6.75})
	f.day = (&planWorld{office: office}).workdayAhead(t)
	return &absenceWorld{f: f}
}

func (w *absenceWorld) path() string { return "/api/v1/clients/" + w.f.clientID + "/absences" }

// body is an absence from the day before the visits to the day after them.
func (w *absenceWorld) body(reason string) map[string]any {
	return map[string]any{"startDate": day(w.f.day.AddDate(0, 0, -1)), "endDate": day(w.f.day.AddDate(0, 0, 1)), "reason": reason}
}

func (w *absenceWorld) capture(t *testing.T, reason string) map[string]any {
	t.Helper()
	return w.f.office.must(t, http.StatusCreated, "POST", w.path(), w.body(reason)).object(t)
}

func (w *absenceWorld) stored(t *testing.T, hour int) map[string]any {
	t.Helper()
	return w.f.office.must(t, http.StatusOK, "GET", "/api/v1/visits/"+w.f.visits[hour].id, nil).object(t)
}

func (w *absenceWorld) wantSuspended(t *testing.T, hour int) {
	t.Helper()
	v := w.stored(t, hour)
	if v["status"] != "cancelled" || v["statusReason"] != "Kunde abwesend" || v["cancelledBy"] != "absence" || v["shortNotice"] != false {
		t.Fatalf("visit at %d = %v, want suspended because the client is absent, not a short-notice cancellation", hour, v)
	}
}

func TestStoriesKundenabwesenheiten(t *testing.T) {
	// Story: kundenabwesenheiten: Frau Meier ist im Krankenhaus
	t.Run("Frau Meier ist im Krankenhaus", func(t *testing.T) {
		w := newAbsenceWorldWithoutVisits(t)

		got := w.capture(t, "krankenhaus")

		absence := got["absence"].(map[string]any)
		if absence["startDate"] != day(w.f.day.AddDate(0, 0, -1)) || absence["endDate"] != day(w.f.day.AddDate(0, 0, 1)) ||
			absence["reason"] != "krankenhaus" || got["suspendedCount"] != float64(0) {
			t.Fatalf("captured absence = %v, want the span and the reason", got)
		}
		listed := w.f.office.must(t, http.StatusOK, "GET", w.path(), nil).items(t)
		if len(listed) != 1 || listed[0]["id"] != absence["id"] {
			t.Fatalf("absences of the client = %v, want the captured one", listed)
		}
		if res := w.f.office.send(t, "POST", w.path(), w.body("urlaub"), nil); res.status != http.StatusConflict {
			t.Fatalf("a second absence in the same span: status %d, want 409: %s", res.status, res.body)
		}
	})

	// Story: kundenabwesenheiten: Einsätze werden ausgesetzt
	t.Run("Einsätze werden ausgesetzt", func(t *testing.T) {
		w := newAbsenceWorld(t, false, 9, 10)

		got := w.capture(t, "krankenhaus")

		if got["suspendedCount"] != float64(2) {
			t.Fatalf("captured absence = %v, want two suspended visits", got)
		}
		w.wantSuspended(t, 9)
		w.wantSuspended(t, 10)
	})

	// Story: kundenabwesenheiten: Ausgesetzte Einsätze werden nicht abgerechnet
	t.Run("Ausgesetzte Einsätze werden nicht abgerechnet", func(t *testing.T) {
		w := newAbsenceWorld(t, true, 9)
		w.capture(t, "urlaub")
		w.wantSuspended(t, 9)

		query := fmt.Sprintf("clientId=%s&periodStart=%s&periodEnd=%s", w.f.clientID, day(w.f.day), day(w.f.day))
		preview := w.f.office.must(t, http.StatusOK, "GET", "/api/v1/invoices/billable?"+query, nil).object(t)
		if preview["visitCount"] != float64(0) {
			t.Fatalf("billing preview = %v, want no suspended visit in it", preview)
		}
	})

	// Story: kundenabwesenheiten: Serie läuft in die Abwesenheit hinein
	t.Run("Serie läuft in die Abwesenheit hinein", func(t *testing.T) {
		w := newAbsenceWorldWithoutVisits(t)
		w.capture(t, "reha")

		w.f.planFor(t, 60, 9)

		w.wantSuspended(t, 9)
	})

	// Story: kundenabwesenheiten: Petra erfährt von den ausgesetzten Einsätzen
	t.Run("Petra erfährt von den ausgesetzten Einsätzen", func(t *testing.T) {
		w := newAbsenceWorld(t, true, 9, 10)
		petra := w.f.login(t)

		w.capture(t, "krankenhaus")

		notices := petra.must(t, http.StatusOK, "GET", "/api/v1/notices", nil).items(t)
		if len(notices) != 1 {
			t.Fatalf("Petra's notices = %v, want one for both visits", notices)
		}
		n := notices[0]
		text, _ := n["text"].(string)
		want := fmt.Sprintf("%s ist vom %s bis %s abwesend, 2 Einsätze entfallen", w.f.clientName,
			w.f.day.AddDate(0, 0, -1).Format("02.01."), w.f.day.AddDate(0, 0, 1).Format("02.01."))
		if n["kind"] != "visits_suspended" || text != want || strings.Contains(strings.ToLower(text), "krankenhaus") {
			t.Fatalf("notice = %v, want %q without the reason of the absence", n, want)
		}
	})
}
