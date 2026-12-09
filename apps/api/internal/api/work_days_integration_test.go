package api

import (
	"testing"
	"time"
)

func TestWorkDayBelongsToItsCarer(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	petra := fx.Tokens["field"]
	other := e.addEmployee(t, fx.ID, "Team B")
	colleague := e.addLogin(t, fx, "field", "Team B", other, "")

	mine := e.expect(t, 201, "POST", "/api/v1/work-days/start", petra, map[string]any{"startOrt": "home"})
	theirs := e.expect(t, 201, "POST", "/api/v1/work-days/start", colleague, map[string]any{"startOrt": "office"})

	e.expect(t, 403, "POST", "/api/v1/work-days/"+theirs["id"].(string)+"/end", petra, nil)
	if ended := e.scalar(t, `SELECT (ended_at IS NULL)::text FROM work_days WHERE id=$1`, theirs["id"]); ended != "true" {
		t.Fatal("Petra ended her colleague's work day")
	}
	for role, want := range map[string]map[string]bool{
		"field":    {mine["id"].(string): true},
		"teamlead": {mine["id"].(string): true, theirs["id"].(string): true},
		"office":   {mine["id"].(string): true, theirs["id"].(string): true},
	} {
		got := e.listedIDs(t, fx.Tokens[role], "/api/v1/work-days")
		if len(got) != len(want) {
			t.Errorf("%s lists %v, want %v", role, got, want)
		}
		for id := range want {
			if !got[id] {
				t.Errorf("%s lists %v, want %v", role, got, want)
			}
		}
	}
	for _, role := range []string{"office", "client"} {
		e.expect(t, 403, "POST", "/api/v1/work-days/start", fx.Tokens[role], map[string]any{"startOrt": "home"})
	}
}

// A tap the device took offline counts at its time when that lies earlier on
// the same day; the end counts on the day of the start.
func TestWorkDayTakesTheDeviceTimeOfTheSameDay(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	petra := fx.Tokens["field"]
	now := time.Now()
	earlier := now.Add(-time.Minute)
	if !sameServiceDay(earlier, now) {
		t.Skip("a minute ago was yesterday")
	}

	started := e.expect(t, 201, "POST", "/api/v1/work-days/start", petra,
		map[string]any{"startOrt": "home", "timestamp": earlier.Format(time.RFC3339)})
	if got, _ := time.Parse(time.RFC3339, started["startedAt"].(string)); !got.Equal(earlier.Truncate(time.Second)) {
		t.Fatalf("start = %v, want the device time %s", started["startedAt"], earlier)
	}
	id := started["id"].(string)
	ended := e.expect(t, 200, "POST", "/api/v1/work-days/"+id+"/end", petra,
		map[string]any{"timestamp": now.AddDate(0, 0, -2).Format(time.RFC3339)})
	if got, _ := time.Parse(time.RFC3339, ended["endedAt"].(string)); got.Before(now.Add(-time.Second)) {
		t.Fatalf("end claimed for another day = %v, want the server time", ended["endedAt"])
	}

	// The day of a backfill is the service day (TZ) of the time entered, from
	// its 00:00 to its 24:00, whatever time of day the test runs.
	atServiceTime := func(daysAgo, hour, minute int) time.Time {
		d := now.AddDate(0, 0, -daysAgo)
		return time.Date(d.Year(), d.Month(), d.Day(), hour, minute, 0, 0, time.Local)
	}
	e.exec(t, `UPDATE work_days SET started_at=$2, ended_at=$2 WHERE id=$1`, id, atServiceTime(2, 0, 30))
	for _, backfill := range []time.Time{atServiceTime(2, 0, 45), atServiceTime(2, 23, 30)} {
		if code, out := e.call(t, "POST", "/api/v1/work-days/start", petra,
			map[string]any{"startOrt": "home", "startedAt": backfill.Format(time.RFC3339)}); code != 409 || out["reason"] != "day_taken" {
			t.Fatalf("backfill at %s on a day with a work day: %d %v, want 409 day_taken", backfill, code, out)
		}
	}
	if code, out := e.call(t, "POST", "/api/v1/work-days/start", petra,
		map[string]any{"startOrt": "home", "startedAt": atServiceTime(3, 23, 30).Format(time.RFC3339)}); code != 201 {
		t.Fatalf("backfill on the day before: %d %v, want 201", code, out)
	}
	if code, out := e.call(t, "POST", "/api/v1/work-days/start", petra,
		map[string]any{"startOrt": "home", "startedAt": now.AddDate(0, 0, -maxBackfillDays-1).Format(time.RFC3339)}); code != 422 {
		t.Fatalf("backfill beyond %d days: %d %v, want 422", maxBackfillDays, code, out)
	}
}
