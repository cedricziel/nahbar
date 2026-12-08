//go:build e2e

package e2etest

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"reflect"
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
	return w.listedFor(t, s, w.f.employeeID, id, from, to)
}

// listedFor is the work day of the employee as s finds it in the list of the days from to to.
func (w *workWorld) listedFor(t *testing.T, s *session, employeeID, id string, from, to time.Time) map[string]any {
	t.Helper()
	path := "/api/v1/work-days?employeeId=" + employeeID + "&from=" + day(from) + "&to=" + day(to)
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

// unchanged fails when the work day as the office lists it differs from before.
func (w *workWorld) unchanged(t *testing.T, before map[string]any) {
	t.Helper()
	after := w.listedFor(t, w.f.office, before["employeeId"].(string), before["id"].(string), w.f.day, time.Now())
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("work day = %v, want it unchanged from %v", after, before)
	}
}

// noWorkDayToday fails when Petra has a work day that started today.
func (w *workWorld) noWorkDayToday(t *testing.T) {
	t.Helper()
	today := time.Now()
	path := "/api/v1/work-days?employeeId=" + w.f.employeeID + "&from=" + day(today) + "&to=" + day(today)
	if got := w.f.office.must(t, http.StatusOK, "GET", path, nil).items(t); len(got) != 0 {
		t.Fatalf("work days of Petra today = %v, want none", got)
	}
}

// colleague is a second carer of the tenant with a login.
func (w *workWorld) colleague(t *testing.T) *session {
	t.Helper()
	today := time.Now().In(time.Local)
	employee := map[string]any{
		"firstName": e2ePrefix, "lastName": "Kollegin " + rand.Text()[:8], "email": "",
		"employmentType": "full_time", "weeklyHours": 40, "vacationDays": 30, "qualifications": []any{},
		"team": w.f.team, "location": "Düsseldorf", "homeAddress": w.f.homeLabel,
		"startDate": day(today.AddDate(0, -3, 0)), "active": true,
	}
	id := w.f.office.must(t, http.StatusCreated, "POST", "/api/v1/employees", employee).object(t)["id"].(string)
	t.Cleanup(func() {
		employee["active"] = false
		w.f.office.must(t, http.StatusOK, "PUT", "/api/v1/employees/"+id, employee)
	})
	return w.f.loginAs(t, "field", map[string]any{"employeeId": id})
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
	})

	// Story: arbeitszeit: Zweiter offener Arbeitstag
	t.Run("Zweiter offener Arbeitstag", func(t *testing.T) {
		w := newWorkWorld(t)
		open := w.mustStart(t, "home", nil)
		before := w.listed(t, w.f.office, open["id"].(string), w.f.day, time.Now())

		again := w.start(t, "office", nil)

		if again.status != http.StatusConflict || again.object(t)["reason"] != "already_started" {
			t.Fatalf("second start: status %d: %s, want 409 already_started", again.status, again.body)
		}
		w.unchanged(t, before)
		if before["endedAt"] != nil || before["startOrt"] != "home" {
			t.Fatalf("open work day = %v, want it still open from home", before)
		}
	})

	// Story: arbeitszeit: Arbeitstag beenden
	t.Run("Arbeitstag beenden", func(t *testing.T) {
		w := newWorkWorld(t)
		workDay := w.mustStart(t, "home", nil)
		before := time.Now()

		ended := w.end(t, workDay, nil)

		endedAt := parseTime(t, ended["endedAt"])
		if endedAt.Before(before.Add(-time.Minute)) || endedAt.After(time.Now().Add(time.Minute)) {
			t.Fatalf("ended work day = %v, want the end at the server's time", ended)
		}
		if again := w.end(t, workDay, nil); again["endedAt"] != ended["endedAt"] || again["minutes"] != ended["minutes"] {
			t.Fatalf("second end = %v, want %v unchanged", again, ended)
		}
		if listed := w.listed(t, w.petra, workDay["id"].(string), w.f.day, time.Now()); listed["endedAt"] != ended["endedAt"] {
			t.Fatalf("listed work day = %v, want it closed at %v", listed, ended["endedAt"])
		}
		next := w.start(t, "office", nil)
		if next.status != http.StatusCreated {
			t.Fatalf("start after the end: status %d: %s, want the closed day to leave room for a new one", next.status, next.body)
		}
		t.Cleanup(func() { w.end(t, next.object(t), nil) })
	})

	// Story: arbeitszeit: Fremder Arbeitstag
	t.Run("Fremder Arbeitstag", func(t *testing.T) {
		w := newWorkWorld(t)
		colleague := w.colleague(t)
		res := colleague.must(t, http.StatusCreated, "POST", "/api/v1/work-days/start", map[string]any{"startOrt": "home"}).object(t)
		id := res["id"].(string)
		t.Cleanup(func() { colleague.must(t, http.StatusOK, "POST", "/api/v1/work-days/"+id+"/end", map[string]any{}) })
		theirs := w.listedFor(t, w.f.office, res["employeeId"].(string), id, w.f.day, time.Now())

		got := w.petra.send(t, "POST", "/api/v1/work-days/"+id+"/end", map[string]any{}, nil)

		if got.status != http.StatusForbidden {
			t.Fatalf("end of a colleague's work day: status %d: %s, want 403", got.status, got.body)
		}
		w.unchanged(t, theirs)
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
	})

	// Story: arbeitszeit: Ungültiger Startort
	t.Run("Ungültiger Startort", func(t *testing.T) {
		w := newWorkWorld(t)

		for _, place := range []string{"", "auto"} {
			res := w.start(t, place, nil)
			body := res.object(t)
			fields, _ := body["fields"].(map[string]any)
			message, _ := body["message"].(string)
			if res.status != http.StatusUnprocessableEntity || fields["startOrt"] == nil || !strings.Contains(message, "zu Hause") {
				t.Fatalf("start from %q: status %d: %s, want 422 with a German message on startOrt", place, res.status, res.body)
			}
		}

		w.noWorkDayToday(t)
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

		got := w.mustStart(t, "home", map[string]any{"startedAt": w.at(8, 45).Format(time.RFC3339)})

		if !parseTime(t, got["startedAt"]).Equal(w.at(8, 45)) || got["backfilled"] != true || got["startOrt"] != "home" {
			t.Fatalf("backfilled work day = %v, want 08:45 from home, marked as backfilled", got)
		}
	})

	// Story: arbeitszeit: Unplausibler Nachtrag
	t.Run("Unplausibler Nachtrag", func(t *testing.T) {
		w := newWorkWorld(t)
		w.f.plan(t, 9)
		w.f.publish(t)
		w.visit(t, 9, w.at(9, 30), w.at(10, 15))

		for name, late := range map[string]time.Time{"after the check-in": w.at(9, 45), "in the future": time.Now().Add(time.Hour)} {
			res := w.start(t, "home", map[string]any{"startedAt": late.Format(time.RFC3339)})
			body := res.object(t)
			fields, _ := body["fields"].(map[string]any)
			message, _ := body["message"].(string)
			if res.status != http.StatusUnprocessableEntity || fields["startedAt"] == nil || !strings.Contains(message, "Der nachgetragene Start") {
				t.Fatalf("backfill %s: status %d: %s, want 422 with a German message on startedAt", name, res.status, res.body)
			}
		}

		w.noWorkDayToday(t)
		if got := w.f.office.must(t, http.StatusOK, "GET", "/api/v1/work-days?employeeId="+w.f.employeeID+"&from="+day(w.f.day)+"&to="+day(w.f.day), nil).items(t); len(got) != 0 {
			t.Fatalf("work days of Petra on the fixture's day = %v, want none", got)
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
		got := w.nicole.must(t, http.StatusOK, "PUT", path, w.correction()).object(t)

		if !parseTime(t, got["startedAt"]).Equal(w.at(7, 30)) || got["corrected"] != true || got["minutes"] != float64(8*60+30) {
			t.Fatalf("corrected work day = %v, want 07:30 to 16:00, 8.5 hours, marked as corrected", got)
		}
	})

	// Story: arbeitszeit: Korrektur ohne Grund
	t.Run("Korrektur ohne Grund", func(t *testing.T) {
		w := newWorkWorld(t)
		workDay := w.closedDay(t, w.at(8, 0), w.at(16, 0))
		before := w.listed(t, w.f.office, workDay["id"].(string), w.f.day, time.Now())

		for name, reason := range map[string]any{"blank": " ", "empty": "", "missing": nil} {
			body := w.correction()
			if reason == nil {
				delete(body, "reason")
			} else {
				body["reason"] = reason
			}
			if res := w.nicole.send(t, "PUT", "/api/v1/work-days/"+workDay["id"].(string), body, nil); res.status != http.StatusUnprocessableEntity {
				t.Fatalf("correction with a %s reason: status %d: %s, want 422", name, res.status, res.body)
			}
		}

		w.unchanged(t, before)
	})

	// Story: arbeitszeit: Betreuungskraft darf nicht korrigieren
	t.Run("Betreuungskraft darf nicht korrigieren", func(t *testing.T) {
		w := newWorkWorld(t)
		workDay := w.closedDay(t, w.at(8, 0), w.at(16, 0))
		before := w.listed(t, w.f.office, workDay["id"].(string), w.f.day, time.Now())

		res := w.petra.send(t, "PUT", "/api/v1/work-days/"+workDay["id"].(string), w.correction(), nil)

		if res.status != http.StatusForbidden {
			t.Fatalf("correction by Petra: status %d: %s, want 403", res.status, res.body)
		}
		w.unchanged(t, before)
	})

	// Story: arbeitszeit: Fremdes Team
	t.Run("Fremdes Team", func(t *testing.T) {
		w := newWorkWorld(t)
		workDay := w.closedDay(t, w.at(8, 0), w.at(16, 0))
		before := w.listed(t, w.f.office, workDay["id"].(string), w.f.day, time.Now())

		res := w.f.teamLeadIn(t, e2ePrefix+" Anderes Team").send(t, "PUT", "/api/v1/work-days/"+workDay["id"].(string), w.correction(), nil)

		if res.status != http.StatusForbidden {
			t.Fatalf("correction by the lead of another team: status %d: %s, want 403", res.status, res.body)
		}
		w.unchanged(t, before)
		if own := w.nicole.send(t, "PUT", "/api/v1/work-days/"+workDay["id"].(string), w.correction(), nil); own.status != http.StatusOK {
			t.Fatalf("correction by the lead of Petra's team: status %d: %s, want 200", own.status, own.body)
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
