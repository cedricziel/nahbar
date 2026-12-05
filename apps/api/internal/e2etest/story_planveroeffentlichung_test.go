//go:build e2e

package e2etest

import (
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
		from := time.Now().In(time.Local)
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

	// Story: planveroeffentlichung: Erinnerung vor der Frist
	t.Run("Erinnerung vor der Frist", func(t *testing.T) {
		pending(t, "Frist, Zähler offener Entwürfe und Erinnerungshinweis fehlen")
	})

	// Story: planveroeffentlichung: Frist überschritten
	t.Run("Frist überschritten", func(t *testing.T) {
		pending(t, "Frist, Zähler offener Entwürfe und Erinnerungshinweis fehlen")
	})

	// Story: planveroeffentlichung: Alles veröffentlicht
	t.Run("Alles veröffentlicht", func(t *testing.T) {
		pending(t, "Frist, Zähler offener Entwürfe und Erinnerungshinweis fehlen")
	})

	// Story: planveroeffentlichung: Betreuungskräfte erhalten keine Erinnerung
	t.Run("Betreuungskräfte erhalten keine Erinnerung", func(t *testing.T) {
		pending(t, "Hinweise (Change hinweise-in-der-app) fehlen")
	})
}
