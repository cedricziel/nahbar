package api

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func notices(t *testing.T, e *itEnv, token string) (items []any, unread float64) {
	t.Helper()
	out := e.expect(t, 200, "GET", "/api/v1/notices", token, nil)
	items, _ = out["items"].([]any)
	return items, out["unread"].(float64)
}

func TestNoticesOnCancellation(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office, petra := fx.Tokens["office"], fx.Tokens["field"]
	start := yesterdayAt(10, 0)
	berlin := mustBerlin(t)
	planned := func(published bool) string {
		visit := e.addVisit(t, fx, fx.ClientID, "planned", start, 60)
		e.exec(t, `UPDATE visits SET actual_start=NULL, actual_end=NULL, published_at=CASE WHEN $2 THEN now() END WHERE id=$1`, visit, published)
		return visit
	}
	cancel := func(visit, by, reason string, at time.Time) {
		e.expect(t, 200, "POST", "/api/v1/visits/"+visit+"/cancel", office, cancelBody(by, reason, at))
	}

	t.Run("a published visit's carer hears of the cancellation without the reason", func(t *testing.T) {
		visit := planned(true)
		cancel(visit, "client", "Krankenhaus", start.Add(-18*time.Hour))
		items, unread := notices(t, e, petra)
		if len(items) != 1 || unread != 1 {
			t.Fatalf("notices: %v, unread %v", items, unread)
		}
		n := items[0].(map[string]any)
		clock := start.In(berlin).Format("15:04")
		if text := n["text"].(string); n["kind"] != "visit_cancelled" || n["visitId"] != visit || n["readAt"] != nil ||
			!strings.HasPrefix(text, "Einsatz bei Karl Kunde am ") ||
			!strings.HasSuffix(text, fmt.Sprintf(", %s Uhr, wurde vom Kunden abgesagt", clock)) || strings.Contains(text, "Krankenhaus") {
			t.Fatalf("notice: %v", n)
		}
		for _, other := range []string{"teamlead", "client"} {
			if items, _ := notices(t, e, fx.Tokens[other]); len(items) != 0 {
				t.Fatalf("%s got notices: %v", other, items)
			}
		}
	})

	t.Run("an outage says so", func(t *testing.T) {
		before, _ := notices(t, e, petra)
		cancel(planned(true), "client", "Arzttermin", yesterdayAt(8, 15))
		items, _ := notices(t, e, petra)
		if len(items) != len(before)+1 {
			t.Fatalf("notices: %v", items)
		}
		if text := items[0].(map[string]any)["text"].(string); !strings.HasSuffix(text, "wurde vom Kunden kurzfristig abgesagt und gilt als Ausfall") {
			t.Fatalf("notice: %s", text)
		}
	})

	t.Run("the service's cancellation names the service", func(t *testing.T) {
		cancel(planned(true), "service", "Keine Vertretung", yesterdayAt(8, 15))
		items, _ := notices(t, e, petra)
		if text := items[0].(map[string]any)["text"].(string); !strings.HasSuffix(text, "wurde vom Dienst abgesagt") {
			t.Fatalf("notice: %s", text)
		}
	})

	t.Run("a draft and a missed visit give no notice", func(t *testing.T) {
		before, _ := notices(t, e, petra)
		cancel(planned(false), "client", "Arzttermin", start.Add(-18*time.Hour))
		e.expect(t, 200, "POST", "/api/v1/visits/"+planned(true)+"/cancel", office,
			map[string]any{"status": "missed", "reason": "Niemand öffnete"})
		if after, _ := notices(t, e, petra); len(after) != len(before) {
			t.Fatalf("notices after: %v, before: %v", after, before)
		}
	})

	t.Run("a login reads and marks only its own", func(t *testing.T) {
		items, unread := notices(t, e, petra)
		id := items[0].(map[string]any)["id"].(string)
		e.expect(t, 404, "POST", "/api/v1/notices/"+id+"/read", office, nil)
		e.expect(t, 404, "POST", "/api/v1/notices/not-an-id/read", petra, nil)
		if _, still := notices(t, e, petra); still != unread {
			t.Fatalf("a foreign login changed the unread count from %v to %v", unread, still)
		}
		read := e.expect(t, 200, "POST", "/api/v1/notices/"+id+"/read", petra, nil)
		if read["readAt"] == nil {
			t.Fatalf("marked notice: %v", read)
		}
		after, still := notices(t, e, petra)
		if still != unread-1 || len(after) != len(items) {
			t.Fatalf("after marking: %d notices, unread %v, want %d notices, unread %v", len(after), still, len(items), unread-1)
		}
	})
}

func mustBerlin(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}
