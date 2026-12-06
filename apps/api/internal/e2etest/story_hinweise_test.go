//go:build e2e

package e2etest

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

// hinweisWorld is an E2E employee with a login of their own and one planned
// visit on a workday ahead, so their notices hold only what the story causes.
type hinweisWorld struct {
	f     *feldFixture
	petra *session
	visit feldVisit
}

func newHinweisWorld(t *testing.T, w *planWorld, publish bool) *hinweisWorld {
	t.Helper()
	f := newFeldFixture(t, w.office, feldSpot{51.22, 6.78}, feldSpot{51.20, 6.75})
	f.day = w.day
	f.plan(t, 9)
	if publish {
		f.publish(t)
	}
	return &hinweisWorld{f: f, petra: f.login(t), visit: f.visits[9]}
}

// move reschedules the visit to the given day offset and clock time, and to
// employeeID when it is set.
func (h *hinweisWorld) move(t *testing.T, days int, clock, employeeID string) {
	t.Helper()
	d := h.f.day.AddDate(0, 0, days)
	start, _ := time.ParseInLocation("15:04", clock, time.Local)
	body := map[string]any{
		"date": day(d), "startTime": clock, "endTime": start.Add(time.Hour).Format("15:04"),
	}
	if employeeID != "" {
		body["employeeId"] = employeeID
	}
	h.f.office.must(t, http.StatusOK, "PUT", "/api/v1/visits/"+h.visit.id+"/reschedule", body)
}

// noticesOf answers the notices of s and how many of them are unread.
func noticesOf(t *testing.T, s *session) ([]map[string]any, float64) {
	t.Helper()
	res := s.must(t, http.StatusOK, "GET", "/api/v1/notices", nil)
	unread, _ := res.object(t)["unread"].(float64)
	return res.items(t), unread
}

// wantNotice fails unless s has exactly one notice, unread, with the text.
func wantNotice(t *testing.T, who string, s *session, text string) map[string]any {
	t.Helper()
	got, unread := noticesOf(t, s)
	if len(got) != 1 || got[0]["text"] != text || got[0]["readAt"] != nil || unread != 1 {
		t.Fatalf("%s's notices = %v (%v unread), want one unread %q", who, got, unread, text)
	}
	return got[0]
}

func TestStoriesHinweise(t *testing.T) {
	w := newPlanWorld(t)

	// Story: hinweise: Verschobener Einsatz
	t.Run("Verschobener Einsatz", func(t *testing.T) {
		h := newHinweisWorld(t, w, true)

		h.move(t, 0, "10:00", "")

		want := fmt.Sprintf("Einsatz bei %s am %s verschoben: 09:00 Uhr auf 10:00 Uhr", h.f.clientName, weekdayDe(h.f.day))
		if got := wantNotice(t, "Petra", h.petra, want); got["visitId"] != h.visit.id || got["kind"] != "visit_moved" {
			t.Fatalf("notice = %v, want kind visit_moved for the visit %s", got, h.visit.id)
		}
	})

	// Story: hinweise: Verschobener Einsatz
	t.Run("Verschoben auf einen anderen Tag", func(t *testing.T) {
		h := newHinweisWorld(t, w, true)

		// The planning day is a workday, so the next day is in the same week.
		h.move(t, 1, "10:00", "")

		moved := time.Date(h.f.day.Year(), h.f.day.Month(), h.f.day.Day()+1, 10, 0, 0, 0, time.Local)
		wantNotice(t, "Petra", h.petra, fmt.Sprintf("Einsatz bei %s verschoben: %s auf %s",
			h.f.clientName, localWhen(h.visit.start), localWhen(moved)))
	})

	// Story: hinweise: Entwurf ändern
	t.Run("Entwurf ändern", func(t *testing.T) {
		h := newHinweisWorld(t, w, false)

		h.move(t, 0, "10:00", "")

		if got, unread := noticesOf(t, h.petra); len(got) != 0 || unread != 0 {
			t.Fatalf("Petra's notices after a draft moved = %v, want none", got)
		}
	})

	// Story: hinweise: Wechsel der Mitarbeiterin
	t.Run("Wechsel der Mitarbeiterin", func(t *testing.T) {
		h := newHinweisWorld(t, w, true)
		anna := w.employee(t, h.f.team)
		annaLogin := h.f.loginAs(t, "field", map[string]any{"employeeId": anna})

		h.move(t, 0, "09:00", anna)

		removed := wantNotice(t, "Petra", h.petra, fmt.Sprintf("Einsatz bei %s am %s, entfällt", h.f.clientName, localWhen(h.visit.start)))
		if removed["visitId"] != h.visit.id || removed["kind"] != "visit_removed" {
			t.Fatalf("Petra's notice = %v, want kind visit_removed linked to the visit, so erasing the client erases it", removed)
		}
		added := wantNotice(t, "Anna", annaLogin, fmt.Sprintf("Neuer Einsatz bei %s, %s", h.f.clientName, localWhen(h.visit.start)))
		if added["visitId"] != h.visit.id {
			t.Fatalf("Anna's notice = %v, want it linked to the visit %s", added, h.visit.id)
		}
	})

	// Story: hinweise: Wechsel der Mitarbeiterin
	t.Run("Wechsel durch eine Vertretung", func(t *testing.T) {
		h := newHinweisWorld(t, w, true)
		anna := w.employee(t, h.f.team)
		annaLogin := h.f.loginAs(t, "field", map[string]any{"employeeId": anna})

		h.f.office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+h.visit.id+"/substitute", map[string]any{"employeeId": anna})

		wantNotice(t, "Petra", h.petra, fmt.Sprintf("Einsatz bei %s am %s, entfällt", h.f.clientName, localWhen(h.visit.start)))
		wantNotice(t, "Anna", annaLogin, fmt.Sprintf("Neuer Einsatz bei %s, %s", h.f.clientName, localWhen(h.visit.start)))
	})
}

// weekdayDe is the German name of the day as the notices write it.
func weekdayDe(d time.Time) string {
	return [...]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"}[d.In(time.Local).Weekday()]
}
