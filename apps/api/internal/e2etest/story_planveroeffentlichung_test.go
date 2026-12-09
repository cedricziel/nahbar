//go:build e2e

package e2etest

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestStoriesPlanveroeffentlichung(t *testing.T) {
	w := newPlanWorld(t)

	// Story: planveroeffentlichung: Entwurf bleibt für Mitarbeitende unsichtbar
	t.Run("Entwurf bleibt für Mitarbeitende unsichtbar", func(t *testing.T) {
		draft := w.plan(t, w.client(t)["id"].(string), w.petra.employeeID, "04:00", "04:30")
		id := draft["id"].(string)
		start, _ := planTimes(t, draft)
		if draft["publishState"] != "draft" || planFind(w.visits(t, w.petra), id) != nil {
			t.Fatalf("new visit: state %v, want draft and hidden from Petra", draft["publishState"])
		}

		moved := w.reschedule(t, w.nicole, draft, 30*time.Minute)
		movedStart, _ := planTimes(t, moved)
		if moved["publishState"] != "draft" || !movedStart.Equal(start.Add(30*time.Minute)) || planFind(w.visits(t, w.petra), id) != nil {
			t.Fatalf("edited draft: state %v, start %v, want draft at %v and hidden from Petra", moved["publishState"], movedStart, start.Add(30*time.Minute))
		}

		w.publish(t, w.nicole)
		seen := planFind(w.visits(t, w.petra), id)
		if seen == nil {
			t.Fatal("Petra does not see the visit after the week was published")
		}
		if seenStart, _ := planTimes(t, seen); !seenStart.Equal(movedStart) {
			t.Fatalf("Petra sees start %v, want the edited %v", seenStart, movedStart)
		}
	})

	// Story: planveroeffentlichung: Mitarbeitende sehen nur eigene Einsätze
	t.Run("Mitarbeitende sehen nur eigene Einsätze", func(t *testing.T) {
		// From tomorrow, so the week does not lean on the seeded visit under
		// way today, which is the only one left on the day after the seed ran.
		from := time.Now().In(time.Local).AddDate(0, 0, 1)
		path := "/api/v1/visits?from=" + day(from) + "&to=" + day(from.AddDate(0, 0, 7))
		own := w.petra.must(t, http.StatusOK, "GET", path, nil).items(t)
		all := w.office.must(t, http.StatusOK, "GET", path, nil).items(t)

		if len(own) == 0 {
			t.Fatal("Petra sees no visit in the coming week; the demo data should give her some")
		}
		for _, v := range own {
			if v["employeeId"] != w.petra.employeeID || v["publishState"] == "draft" {
				t.Fatalf("Petra sees %v of employee %v in state %v", v["id"], v["employeeId"], v["publishState"])
			}
		}
		foreign := 0
		for _, v := range all {
			if v["employeeId"] != w.petra.employeeID {
				foreign++
			}
		}
		if foreign == 0 {
			t.Fatalf("the office sees no visit of another employee in %s, so the check proves nothing", path)
		}
	})

	// Story: planveroeffentlichung: Einsatzangaben im veröffentlichten Plan
	t.Run("Einsatzangaben im veröffentlichten Plan", func(t *testing.T) {
		client := w.client(t)
		planned := w.plan(t, client["id"].(string), w.petra.employeeID, "05:00", "06:30")
		w.publish(t, w.nicole)

		v := planFind(w.visits(t, w.petra), planned["id"].(string))
		if v == nil {
			t.Fatal("Petra does not see the published visit")
		}
		start, end := planTimes(t, v)
		if start.In(time.Local).Format(dateLayout) != day(w.day) || end.Sub(start) != 90*time.Minute {
			t.Fatalf("visit runs %v to %v, want 90 minutes on %s", start, end, day(w.day))
		}
		if name, _ := v["clientName"].(string); !strings.HasSuffix(name, client["lastName"].(string)) {
			t.Fatalf("clientName %q, want the client %v", name, client["lastName"])
		}
		if v["clientStreet"] != client["street"] || v["clientZip"] != client["zip"] || v["clientCity"] != client["city"] {
			t.Fatalf("address %v, %v %v, want %v, %v %v", v["clientStreet"], v["clientZip"], v["clientCity"], client["street"], client["zip"], client["city"])
		}
	})

	// Story: planveroeffentlichung: Verbindlicher Plan erkennbar
	t.Run("Veröffentlichungszeitpunkt je Einsatz", func(t *testing.T) {
		planned := w.plan(t, w.client(t)["id"].(string), w.petra.employeeID, "07:00", "07:30")
		if planned["publishedAt"] != nil {
			t.Fatalf("draft carries publishedAt %v", planned["publishedAt"])
		}
		before := time.Now().Add(-time.Minute)
		w.publish(t, w.nicole)

		v := planFind(w.visits(t, w.petra), planned["id"].(string))
		if v == nil {
			t.Fatal("Petra does not see the published visit")
		}
		at, err := time.Parse(time.RFC3339, fmt.Sprint(v["publishedAt"]))
		if err != nil || at.Before(before) || at.After(time.Now().Add(time.Minute)) {
			t.Fatalf("publishedAt %v, want the time Nicole published the week", v["publishedAt"])
		}
	})

	// Story: planveroeffentlichung: Erinnerung vor der Frist
	t.Run("Erinnerung vor der Frist", func(t *testing.T) {
		wednesday := w.beforeWeek(5, 10)
		// Counted on the Tuesday, which is too early for a reminder notice.
		before := w.publication(t, w.nicole, w.beforeWeek(6, 10))["drafts"].(float64)
		for _, start := range []string{"01:00", "02:00", "03:00"} {
			w.plan(t, w.client(t)["id"].(string), w.petra.employeeID, start, start[:3]+"30")
		}

		want := drafts(int(before)+3) + " noch im Entwurf, Frist: Donnerstag"
		if got := w.publication(t, w.nicole, wednesday); got["reminder"] != want {
			t.Fatalf("Nicole's week view on Wednesday = %v, want the reminder %q", got, want)
		}
		notice := w.planReminder(t, w.nicole, wednesday)
		if notice == nil || notice["text"] != w.reminderPrefix()+want || notice["readAt"] != nil {
			t.Fatalf("Nicole's reminder = %v, want an unread notice %q", notice, w.reminderPrefix()+want)
		}
	})

	// Story: planveroeffentlichung: Frist überschritten
	t.Run("Frist überschritten", func(t *testing.T) {
		friday := w.beforeWeek(3, 10)
		before := w.publication(t, w.nicole, friday)["drafts"].(float64)
		w.plan(t, w.client(t)["id"].(string), w.petra.employeeID, "01:00", "01:30")

		want := drafts(int(before)+1) + " noch im Entwurf, überfällig seit Donnerstag"
		if got := w.publication(t, w.nicole, friday); got["reminder"] != want {
			t.Fatalf("Nicole's week view on Friday = %v, want %q", got, want)
		}
	})

	// Story: planveroeffentlichung: Alles veröffentlicht
	t.Run("Alles veröffentlicht", func(t *testing.T) {
		thursday := w.beforeWeek(4, 14)
		w.plan(t, w.client(t)["id"].(string), w.petra.employeeID, "01:00", "01:30")
		w.publish(t, w.nicole)
		before, _ := noticesAt(t, w.nicole, thursday)

		if got := w.publication(t, w.nicole, thursday); got["reminder"] != "" || got["drafts"] != float64(0) || got["publishedAt"] == nil {
			t.Fatalf("Nicole's week view after publishing = %v, want the publication time, no drafts and no reminder", got)
		}
		after, _ := noticesAt(t, w.nicole, thursday)
		if len(after) != len(before) {
			t.Fatalf("Nicole has %d notices after opening the week, %d before; want no new one", len(after), len(before))
		}
		if n := w.planReminder(t, w.nicole, thursday); n != nil && n["readAt"] == nil {
			t.Fatalf("Nicole still has the unread reminder %v after publishing", n)
		}
	})

	// Story: planveroeffentlichung: Betreuungskräfte erhalten keine Erinnerung
	t.Run("Betreuungskräfte erhalten keine Erinnerung", func(t *testing.T) {
		wednesday := w.beforeWeek(5, 10)
		w.plan(t, w.client(t)["id"].(string), w.petra.employeeID, "01:00", "01:30")
		if w.publication(t, w.nicole, wednesday)["reminder"] == "" {
			t.Fatal("Nicole has no reminder for the week, so the check proves nothing")
		}

		items, _ := noticesAt(t, w.petra, wednesday)
		for _, n := range items {
			if n["kind"] == "plan_deadline" {
				t.Fatalf("Petra got the reminder %v", n)
			}
		}
	})
}

// beforeWeek is the given clock hour daysBefore days before the Monday of
// the planning week, as the X-Test-Now header the API judges deadlines by.
func (w *planWorld) beforeWeek(daysBefore, hour int) string {
	m := mondayOf(w.day)
	return time.Date(m.Year(), m.Month(), m.Day()-daysBefore, hour, 0, 0, 0, time.Local).Format(time.RFC3339)
}

// publication is what the week view of the planning week tells s about
// publishing it at the time at.
func (w *planWorld) publication(t *testing.T, s *session, at string) map[string]any {
	t.Helper()
	res := s.send(t, "GET", "/api/v1/schedule?weekStart="+day(mondayOf(w.day)), nil, map[string]string{"X-Test-Now": at})
	if res.status != http.StatusOK {
		t.Fatalf("GET schedule: status %d: %s", res.status, res.body)
	}
	p, ok := res.object(t)["publication"].(map[string]any)
	if !ok {
		t.Fatalf("the week view of %s holds no publication state: %s", s.email, res.body)
	}
	return p
}

// noticesAt lists the notices of s at the time at.
func noticesAt(t *testing.T, s *session, at string) ([]map[string]any, float64) {
	t.Helper()
	res := s.send(t, "GET", "/api/v1/notices", nil, map[string]string{"X-Test-Now": at})
	if res.status != http.StatusOK {
		t.Fatalf("GET notices: status %d: %s", res.status, res.body)
	}
	unread, _ := res.object(t)["unread"].(float64)
	return res.items(t), unread
}

// reminderPrefix names the planning week in a reminder notice.
func (w *planWorld) reminderPrefix() string {
	return "Woche ab " + mondayOf(w.day).Format("02.01.") + ": "
}

// planReminder is the reminder of s for the planning week, or nil.
func (w *planWorld) planReminder(t *testing.T, s *session, at string) map[string]any {
	t.Helper()
	items, _ := noticesAt(t, s, at)
	for _, n := range items {
		if text, _ := n["text"].(string); n["kind"] == "plan_deadline" && strings.HasPrefix(text, w.reminderPrefix()) {
			return n
		}
	}
	return nil
}

// drafts counts visits as the reminder does.
func drafts(n int) string {
	if n == 1 {
		return "1 Einsatz"
	}
	return fmt.Sprintf("%d Einsätze", n)
}
