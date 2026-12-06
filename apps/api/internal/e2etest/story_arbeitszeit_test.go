//go:build e2e

package e2etest

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// workWorld is Petra, an E2E carer, with Nicole as the lead of her team. The
// fixture's day is a past weekday; visits there are planned on demand.
type workWorld struct {
	f      *feldFixture
	petra  *session
	nicole *session
	desk   feldSpot
}

func newWorkWorld(t *testing.T) *workWorld {
	t.Helper()
	office := login(t, baseURL(t), envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	desk := feldSpot{51.2277, 6.7735}
	f := newFeldFixture(t, office, desk, feldSpot{51.2, 6.7})
	return &workWorld{f: f, petra: f.login(t), nicole: f.teamLead(t), desk: desk}
}

// at is the given time of day on the fixture's day.
func (w *workWorld) at(hour, minute int) time.Time {
	d := w.f.day
	return time.Date(d.Year(), d.Month(), d.Day(), hour, minute, 0, 0, time.Local)
}

// start starts Petra's work day; the body adds startOrt to extra.
func (w *workWorld) start(t *testing.T, startOrt string, extra map[string]any) response {
	t.Helper()
	body := map[string]any{"startOrt": startOrt}
	for k, v := range extra {
		body[k] = v
	}
	return w.petra.send(t, "POST", "/api/v1/work-days/start", body, nil)
}

// mustStart starts Petra's work day and ends it when the test finishes.
func (w *workWorld) mustStart(t *testing.T, startOrt string, extra map[string]any) map[string]any {
	t.Helper()
	res := w.start(t, startOrt, extra)
	if res.status != http.StatusCreated {
		t.Fatalf("start of the work day: status %d: %s", res.status, res.body)
	}
	workDay := res.object(t)
	t.Cleanup(func() { w.end(t, workDay, nil) })
	return workDay
}

// end ends the work day, at the device time when at is set.
func (w *workWorld) end(t *testing.T, workDay map[string]any, at *time.Time) map[string]any {
	t.Helper()
	body := map[string]any{}
	if at != nil {
		body["timestamp"] = at.Format(time.RFC3339)
	}
	return w.petra.must(t, http.StatusOK, "POST", "/api/v1/work-days/"+workDay["id"].(string)+"/end", body).object(t)
}

// listed is Petra's work day as s finds it in the list of the days from to to.
func (w *workWorld) listed(t *testing.T, s *session, id string, from, to time.Time) map[string]any {
	t.Helper()
	path := "/api/v1/work-days?employeeId=" + w.f.employeeID + "&from=" + day(from) + "&to=" + day(to)
	for _, item := range s.must(t, http.StatusOK, "GET", path, nil).items(t) {
		if item["id"] == id {
			return item
		}
	}
	t.Fatalf("the work days from %s to %s lack %s", day(from), day(to), id)
	return nil
}

// visit checks Petra in and out of the visit planned at the hour.
func (w *workWorld) visit(t *testing.T, hour int, in, out time.Time) {
	t.Helper()
	v := w.f.visits[hour]
	for _, step := range []struct {
		action string
		at     time.Time
	}{{"checkin", in}, {"checkout", out}} {
		if got := feldSend(t, w.petra, v, step.action, "", feldBody(step.at, w.desk)); got.status != http.StatusOK {
			t.Fatalf("%s at %d: status %d: %s", step.action, hour, got.status, got.body)
		}
	}
}

// correctionReason is why Nicole moves Petra's start.
const correctionReason = e2ePrefix + " Start vergessen, tatsächlich 07:30"

// closedDay is a work day of Petra on the fixture's day from to to.
func (w *workWorld) closedDay(t *testing.T, from, to time.Time) map[string]any {
	t.Helper()
	return w.end(t, w.mustStart(t, "home", map[string]any{"startedAt": from.Format(time.RFC3339)}), &to)
}

// correction moves the start to 07:30.
func (w *workWorld) correction() map[string]any {
	return map[string]any{"startedAt": w.at(7, 30).Format(time.RFC3339), "reason": correctionReason}
}

func TestStoriesArbeitszeit(t *testing.T) {
	// Story: arbeitszeit: Arbeitstag mit einem Tipp starten
	t.Run("Arbeitstag mit einem Tipp starten", func(t *testing.T) {
		w := newWorkWorld(t)
		before := time.Now()

		got := w.mustStart(t, "home", nil)

		started := parseTime(t, got["startedAt"])
		if got["employeeId"] != w.f.employeeID || got["startOrt"] != "home" || got["endedAt"] != nil || got["backfilled"] != false ||
			started.Before(before.Add(-time.Minute)) || started.After(time.Now().Add(time.Minute)) {
			t.Fatalf("started work day = %v, want Petra's open day from now, not backfilled", got)
		}
		again := w.start(t, "home", nil)
		if again.status != http.StatusConflict || again.object(t)["reason"] != "already_started" {
			t.Fatalf("second start: status %d: %s, want 409 already_started", again.status, again.body)
		}
		ended := w.end(t, got, nil)
		if ended["endedAt"] == nil || w.end(t, got, nil)["endedAt"] != ended["endedAt"] {
			t.Fatalf("ended work day = %v, want an end that a second tap leaves unchanged", ended)
		}
	})

	// Story: arbeitszeit: Startort Zuhause
	t.Run("Startort Zuhause", func(t *testing.T) {
		w := newWorkWorld(t)
		got := w.mustStart(t, "home", nil)

		today := time.Now()
		if seen := w.listed(t, w.nicole, got["id"].(string), today, today); seen["startOrt"] != "home" {
			t.Fatalf("Nicole sees %v, want the start place home", seen)
		}
	})

	// Story: arbeitszeit: Startort Büro
	t.Run("Startort Büro", func(t *testing.T) {
		w := newWorkWorld(t)
		got := w.mustStart(t, "office", nil)

		today := time.Now()
		if got["startOrt"] != "office" || w.listed(t, w.petra, got["id"].(string), today, today)["startOrt"] != "office" {
			t.Fatalf("work day = %v, want the start place office", got)
		}
		for _, place := range []string{"", "auto"} {
			res := w.start(t, place, nil)
			fields, _ := res.object(t)["fields"].(map[string]any)
			if res.status != http.StatusUnprocessableEntity || fields["startOrt"] == nil {
				t.Fatalf("start from %q: status %d: %s, want 422 on startOrt", place, res.status, res.body)
			}
		}
	})

	// Story: arbeitszeit: Fahrt zum nächsten Kunden zählt als Arbeitszeit
	t.Run("Fahrt zum nächsten Kunden zählt als Arbeitszeit", func(t *testing.T) {
		w := newWorkWorld(t)
		w.f.plan(t, 9, 10)
		w.f.publish(t)
		workDay := w.mustStart(t, "home", map[string]any{"startedAt": w.at(8, 0).Format(time.RFC3339)})
		id := workDay["id"].(string)

		w.visit(t, 9, w.at(9, 0), w.at(10, 0))
		if open := w.listed(t, w.petra, id, w.f.day, w.f.day); open["endedAt"] != nil {
			t.Fatalf("work day after the stop at Frau Meier = %v, want it still open", open)
		}
		w.visit(t, 10, w.at(10, 20), w.at(11, 0))
		end := w.at(16, 0)
		ended := w.end(t, workDay, &end)

		if !parseTime(t, ended["startedAt"]).Equal(w.at(8, 0)) || !parseTime(t, ended["endedAt"]).Equal(end) || ended["minutes"] != float64(8*60) {
			t.Fatalf("work day = %v, want 08:00 to 16:00 with the drive between the visits, 480 minutes", ended)
		}
	})

	// Story: arbeitszeit: Vergessenen Start nachtragen
	t.Run("Vergessenen Start nachtragen", func(t *testing.T) {
		w := newWorkWorld(t)
		w.f.plan(t, 9)
		w.f.publish(t)
		w.visit(t, 9, w.at(9, 30), w.at(10, 15))

		for _, late := range []time.Time{w.at(9, 45), time.Now().Add(time.Hour)} {
			res := w.start(t, "home", map[string]any{"startedAt": late.Format(time.RFC3339)})
			fields, _ := res.object(t)["fields"].(map[string]any)
			if res.status != http.StatusUnprocessableEntity || fields["startedAt"] == nil {
				t.Fatalf("backfill at %s: status %d: %s, want 422 on startedAt", late, res.status, res.body)
			}
		}
		got := w.mustStart(t, "home", map[string]any{"startedAt": w.at(8, 45).Format(time.RFC3339)})

		if !parseTime(t, got["startedAt"]).Equal(w.at(8, 45)) || got["backfilled"] != true || got["startOrt"] != "home" {
			t.Fatalf("backfilled work day = %v, want 08:45 from home, marked as backfilled", got)
		}
	})

	// Story: arbeitszeit: Nachtrag ist für die Teamleitung markiert
	t.Run("Nachtrag ist für die Teamleitung markiert", func(t *testing.T) {
		w := newWorkWorld(t)
		backfilled := w.mustStart(t, "home", map[string]any{"startedAt": w.at(8, 45).Format(time.RFC3339)})
		end := w.at(15, 0)
		w.end(t, backfilled, &end)
		regular := w.mustStart(t, "office", nil)

		today := time.Now()
		seenBackfilled := w.listed(t, w.nicole, backfilled["id"].(string), w.f.day, today)
		seenRegular := w.listed(t, w.nicole, regular["id"].(string), w.f.day, today)
		if seenBackfilled["backfilled"] != true || seenRegular["backfilled"] != false {
			t.Fatalf("Nicole sees %v and %v, want only the first marked as backfilled", seenBackfilled, seenRegular)
		}
		if name, _ := seenBackfilled["employeeName"].(string); !strings.Contains(name, w.f.run) {
			t.Fatalf("listed work day = %v, want Petra's name", seenBackfilled)
		}
	})

	// Story: arbeitszeit: Teamleitung korrigiert Arbeitszeit
	t.Run("Teamleitung korrigiert Arbeitszeit", func(t *testing.T) {
		w := newWorkWorld(t)
		workDay := w.closedDay(t, w.at(8, 0), w.at(16, 0))
		path := "/api/v1/work-days/" + workDay["id"].(string)

		for name, s := range map[string]*session{"Petra": w.petra, "Nicole of another team": w.f.teamLeadIn(t, e2ePrefix+" Anderes Team")} {
			if res := s.send(t, "PUT", path, w.correction(), nil); res.status != http.StatusForbidden {
				t.Fatalf("correction by %s: status %d: %s, want 403", name, res.status, res.body)
			}
		}
		missing := w.correction()
		missing["reason"] = " "
		if res := w.nicole.send(t, "PUT", path, missing, nil); res.status != http.StatusUnprocessableEntity {
			t.Fatalf("correction without reason: status %d: %s, want 422", res.status, res.body)
		}
		got := w.nicole.must(t, http.StatusOK, "PUT", path, w.correction()).object(t)

		if !parseTime(t, got["startedAt"]).Equal(w.at(7, 30)) || got["corrected"] != true || got["minutes"] != float64(8*60+30) {
			t.Fatalf("corrected work day = %v, want 07:30 to 16:00, 8.5 hours, marked as corrected", got)
		}
	})

	// Story: arbeitszeit: Korrektur im Audit-Protokoll
	t.Run("Korrektur im Audit-Protokoll", func(t *testing.T) {
		w := newWorkWorld(t)
		workDay := w.closedDay(t, w.at(8, 0), w.at(16, 0))
		id := workDay["id"].(string)
		w.nicole.must(t, http.StatusOK, "PUT", "/api/v1/work-days/"+id, w.correction())

		var event map[string]any
		for _, item := range w.f.office.must(t, http.StatusOK, "GET", "/api/v1/changes?entityId="+id+"&limit=100", nil).items(t) {
			if item["kind"] == "event" && item["action"] == "correct" {
				event = item
			}
		}
		if event == nil || !strings.Contains(event["actorName"].(string), "Teamleitung") {
			t.Fatalf("audit log lacks the correction by Nicole: %v", event)
		}
		before, after := event["before"].(map[string]any), event["after"].(map[string]any)
		if !parseTime(t, before["startedAt"]).Equal(w.at(8, 0)) || !parseTime(t, after["startedAt"]).Equal(w.at(7, 30)) ||
			after["reason"] != correctionReason {
			t.Fatalf("audit entry = before %v, after %v, want 08:00, 07:30 and the reason", before, after)
		}
		history := w.f.office.must(t, http.StatusOK, "GET", "/api/v1/history/work_day/"+id, nil).object(t)
		latest := history["versions"].([]any)[0].(map[string]any)
		if fields := fmt.Sprint(latest["changedFields"]); !strings.Contains(fields, "started_at") || latest["actorName"] != event["actorName"] {
			t.Fatalf("latest version of the work day = %v, want the change of the start by Nicole", latest)
		}
	})
}
