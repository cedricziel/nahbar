package api

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// rhythmWeeks gives the Mondays the 14-day stories count from. Week 0 is last
// week, so a Tuesday series from there has its first visit inside the
// generator's 14-day look-back and the next ones every second week until the
// 28-day look-ahead ends.
type rhythmWeeks struct{ monday time.Time }

func newRhythmWeeks() rhythmWeeks {
	return rhythmWeeks{mondayOf(time.Now()).AddDate(0, 0, -7)}
}

func (w rhythmWeeks) week(n int) time.Time { return w.monday.AddDate(0, 0, 7*n) }
func (w rhythmWeeks) day(n int) string     { return w.monday.AddDate(0, 0, n).Format("2006-01-02") }

// every14 lists the days first, first+14, … the generator reaches.
func (w rhythmWeeks) every14(first int) []string {
	limit := time.Now().AddDate(0, 0, 28).Format("2006-01-02")
	var days []string
	for n := first; w.day(n) <= limit; n += 14 {
		days = append(days, w.day(n))
	}
	return days
}

// tuesdaySeries creates a Tuesday series 09:00-12:00 from week 0 with the
// given rhythm fields and returns the saved series.
func tuesdaySeries(t *testing.T, e *itEnv, fx tenantFx, w rhythmWeeks, extra map[string]any) map[string]any {
	t.Helper()
	return e.expect(t, 201, "POST", "/api/v1/assignments", fx.Tokens["office"],
		assignmentBody(fx, fx.EmployeeID, 2, "09:00", "12:00", withExtra(map[string]any{"validFrom": w.day(0)}, extra)))
}

func withExtra(base, extra map[string]any) map[string]any {
	for k, v := range extra {
		base[k] = v
	}
	return base
}

// visitDays lists the live visits of a client as "day hh:mm", oldest first.
func visitDays(t *testing.T, e *itEnv, clientID string) []string {
	t.Helper()
	got := e.scalar(t, `SELECT COALESCE(string_agg(to_char(planned_start,'YYYY-MM-DD HH24:MI'), ',' ORDER BY planned_start), '')
		FROM visits WHERE client_id=$1 AND status <> 'cancelled'`, clientID)
	if got == "" {
		return nil
	}
	return strings.Split(got, ",")
}

func withTime(days []string, clock string) []string {
	out := make([]string, 0, len(days))
	for _, d := range days {
		out = append(out, d+" "+clock)
	}
	return out
}

func sameList(a, b []string) bool { return strings.Join(a, ",") == strings.Join(b, ",") }

func inWeek(t *testing.T, e *itEnv, token string, monday time.Time, series string) map[string]any {
	t.Helper()
	out := e.expect(t, 200, "GET", "/api/v1/schedule?weekStart="+monday.Format("2006-01-02"), token, nil)
	for _, a := range out["assignments"].([]any) {
		if slot := a.(map[string]any); slot["id"] == series {
			return slot
		}
	}
	return nil
}

// Story: vierzehntaegige-serien: 14-tägige Serie anlegen
func TestFourteenDaySeriesCreatesEverySecondWeek(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	w := newRhythmWeeks()

	series := tuesdaySeries(t, e, fx, w, map[string]any{"intervalWeeks": 2})
	if series["intervalWeeks"] != 2.0 || series["anchorWeek"] != w.day(0) {
		t.Fatalf("series = %v, want a 14-day series whose start week defaults to the week of validFrom (%s)", series, w.day(0))
	}
	if got, want := visitDays(t, e, fx.ClientID), withTime(w.every14(1), "09:00"); !sameList(got, want) {
		t.Fatalf("visits = %v, want %v (and none in the weeks between)", got, want)
	}
	slot := inWeek(t, e, fx.Tokens["office"], w.week(2), series["id"].(string))
	if slot == nil || slot["intervalWeeks"] != 2.0 || slot["anchorWeek"] != w.day(0) || slot["visitId"] == "" {
		t.Fatalf("week view of a running week = %v, want the series with its visit and its rhythm for the \"alle 14 Tage\" hint", slot)
	}
}

// Story: vierzehntaegige-serien: Startwoche bestimmt die Wochen
func TestFourteenDaySeriesStartWeekDecidesTheWeeks(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	w := newRhythmWeeks()

	series := tuesdaySeries(t, e, fx, w, map[string]any{"intervalWeeks": 2, "anchorWeek": w.day(7)})
	if series["anchorWeek"] != w.day(7) {
		t.Fatalf("anchorWeek = %v, want %s", series["anchorWeek"], w.day(7))
	}
	if got, want := visitDays(t, e, fx.ClientID), withTime(w.every14(8), "09:00"); !sameList(got, want) || len(got) == 0 {
		t.Fatalf("visits = %v, want %v: the first one in the start week, none in week 0", got, want)
	}
	if slot := inWeek(t, e, fx.Tokens["office"], w.week(0), series["id"].(string)); slot != nil {
		t.Fatalf("week 0 shows %v for a series that starts a week later", slot)
	}
}

// Story: vierzehntaegige-serien: Wochenansicht in der freien Woche
func TestFourteenDaySeriesIsMissingFromTheFreeWeek(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	w := newRhythmWeeks()

	id := tuesdaySeries(t, e, fx, w, map[string]any{"intervalWeeks": 2})["id"].(string)
	if slot := inWeek(t, e, office, w.week(1), id); slot != nil {
		t.Fatalf("free week shows %v, want no appointment on Tuesday", slot)
	}
	if slot := inWeek(t, e, office, w.week(2), id); slot == nil || slot["weekday"] != 2.0 || slot["visitId"] == "" {
		t.Fatalf("running week = %v, want the Tuesday appointment with its visit", slot)
	}
}

// Story: vierzehntaegige-serien: Serie ab einem Datum ändern
func TestFourteenDaySeriesSplitKeepsTheWeeks(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	w := newRhythmWeeks()

	old := tuesdaySeries(t, e, fx, w, map[string]any{"intervalWeeks": 2})["id"].(string)
	next := e.expect(t, 201, "POST", "/api/v1/assignments/"+old+"/split", fx.Tokens["office"],
		map[string]any{"from": w.day(14), "startTime": "10:00", "endTime": "13:00"})
	if next["intervalWeeks"] != 2.0 || next["anchorWeek"] != w.day(0) {
		t.Fatalf("continued series = %v, want the rhythm and the start week of the old one", next)
	}
	want := append([]string{w.day(1) + " 09:00"}, withTime(w.every14(15), "10:00")...)
	if got := visitDays(t, e, fx.ClientID); !sameList(got, want) {
		t.Fatalf("visits = %v, want %v: the first stays at 09:00, the later ones at 10:00 in the same weeks", got, want)
	}
}

// Story: vierzehntaegige-serien: Von wöchentlich auf 14-tägig umstellen
func TestSwitchingAWeeklySeriesToFourteenDaysKeepsMovedVisits(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	w := newRhythmWeeks()

	weekly := e.expect(t, 201, "POST", "/api/v1/assignments", office,
		assignmentBody(fx, fx.EmployeeID, 2, "09:00", "12:00", map[string]any{"validFrom": w.day(-7)}))
	if weekly["intervalWeeks"] != 1.0 || weekly["anchorWeek"] != "" {
		t.Fatalf("series without rhythm = %v, want weekly", weekly)
	}
	moved := e.scalar(t, `SELECT id::text FROM visits WHERE assignment_id=$1 AND planned_start::date=$2::date`, weekly["id"], w.day(22))
	e.expect(t, 200, "PUT", "/api/v1/visits/"+moved+"/reschedule", office,
		map[string]any{"date": w.day(24), "startTime": "10:00", "endTime": "13:00"})

	next := e.expect(t, 201, "POST", "/api/v1/assignments/"+weekly["id"].(string)+"/split", office,
		map[string]any{"from": w.day(14), "intervalWeeks": 2, "anchorWeek": w.day(14)})
	if next["intervalWeeks"] != 2.0 || next["anchorWeek"] != w.day(14) {
		t.Fatalf("continued series = %v, want 14-day from week 2", next)
	}

	got := visitDays(t, e, fx.ClientID)
	for _, day := range []string{w.day(1), w.day(8), w.day(15), w.day(29)} {
		if !containsDay(got, day+" 09:00") {
			t.Errorf("visit on %s is gone: %v", day, got)
		}
	}
	if containsDay(got, w.day(22)+" 09:00") {
		t.Errorf("the untouched visit of the free week %s is still there: %v", w.day(22), got)
	}
	if !containsDay(got, w.day(24)+" 10:00") || e.scalar(t, `SELECT status FROM visits WHERE id=$1`, moved) != "planned" {
		t.Errorf("the visit moved to %s is gone: %v", w.day(24), got)
	}
}

func containsDay(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

// A save that leaves the rhythm out keeps it; saving with intervalWeeks 1
// makes the series weekly again.
func TestSavingASeriesKeepsOrChangesItsRhythm(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	w := newRhythmWeeks()

	series := tuesdaySeries(t, e, fx, w, map[string]any{"intervalWeeks": 2})
	path := "/api/v1/assignments/" + series["id"].(string)

	kept := e.expect(t, 200, "PUT", path, office,
		assignmentBody(fx, fx.EmployeeID, 2, "10:00", "12:00", map[string]any{"validFrom": w.day(0)}))
	if kept["intervalWeeks"] != 2.0 || kept["anchorWeek"] != w.day(0) {
		t.Fatalf("save without rhythm = %v, want the 14-day rhythm kept", kept)
	}
	got := visitDays(t, e, fx.ClientID)
	for _, day := range withTime(w.every14(15), "10:00") {
		if !containsDay(got, day) {
			t.Fatalf("visits = %v, want %s in the same weeks at the new time", got, day)
		}
	}

	weekly := e.expect(t, 200, "PUT", path, office,
		assignmentBody(fx, fx.EmployeeID, 2, "10:00", "12:00", map[string]any{"validFrom": w.day(0), "intervalWeeks": 1}))
	if weekly["intervalWeeks"] != 1.0 || weekly["anchorWeek"] != "" {
		t.Fatalf("save as weekly = %v", weekly)
	}
	future := e.scalar(t, `SELECT count(*)::text FROM visits WHERE client_id=$1 AND planned_start::date >= $2::date`, fx.ClientID, w.day(7))
	if future == "0" || e.scalar(t, `SELECT count(*)::text FROM visits WHERE client_id=$1 AND planned_start::date = $2::date`, fx.ClientID, w.day(8)) != "1" {
		t.Fatalf("a weekly series needs a visit in week 1 again, visits: %v", visitDays(t, e, fx.ClientID))
	}

	for name, body := range map[string]map[string]any{
		"every 13th week":       {"intervalWeeks": 13},
		"start week not Monday": {"intervalWeeks": 2, "anchorWeek": w.day(1)},
	} {
		status, out := e.call(t, "PUT", path, office,
			assignmentBody(fx, fx.EmployeeID, 2, "10:00", "12:00", withExtra(map[string]any{"validFrom": w.day(0)}, body)))
		if status != 409 || out["error"] == nil {
			t.Errorf("%s: status %d, %v, want a conflict", name, status, out)
		}
	}
}

// The data export of a client names the rhythm and start week of its series.
func TestTheClientExportNamesTheRhythmOfItsSeries(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	w := newRhythmWeeks()
	tuesdaySeries(t, e, fx, w, map[string]any{"intervalWeeks": 2, "anchorWeek": w.day(7)})

	rec := e.getRaw(t, "/api/v1/clients/"+fx.ClientID+"/export", fx.Tokens["pdl"])
	if rec.Code != 200 {
		t.Fatalf("export: status %d: %s", rec.Code, rec.Body.Bytes())
	}
	zuordnungen := unzip(t, rec.Body.Bytes())["zuordnungen.json"]
	for _, want := range []string{`"interval_weeks": 2`, `"anchor_week": "` + w.day(7) + `"`} {
		if !bytes.Contains(zuordnungen, []byte(want)) {
			t.Errorf("zuordnungen.json lacks %s: %s", want, zuordnungen)
		}
	}
}
