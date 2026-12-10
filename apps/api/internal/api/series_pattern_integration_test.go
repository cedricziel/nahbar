package api

import (
	"testing"
	"time"
)

// patternSeries creates a series with the given pattern fields from the Monday
// of last week (see rhythmWeeks), 09:00-10:00 unless the fields say otherwise,
// and returns the response.
func patternSeries(t *testing.T, e *itEnv, fx tenantFx, w rhythmWeeks, status int, fields map[string]any) map[string]any {
	t.Helper()
	body := assignmentBody(fx, fx.EmployeeID, 0, "09:00", "10:00", withExtra(map[string]any{"validFrom": w.day(0)}, fields))
	return e.expect(t, status, "POST", "/api/v1/assignments", fx.Tokens["office"], body)
}

// intsOf reads a JSON number list.
func intsOf(raw any) []int {
	list, _ := raw.([]any)
	out := make([]int, 0, len(list))
	for _, v := range list {
		out = append(out, int(v.(float64)))
	}
	return out
}

// Story: planungsrhythmus: Zwei Wochentage in einer Serie
func TestWeeklySeriesOnTwoWeekdaysGeneratesBothDays(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	w := newRhythmWeeks()

	series := patternSeries(t, e, fx, w, 201, map[string]any{"pattern": "weekly", "weekdays": []int{1, 4}})
	if series["pattern"] != "weekly" || series["weekday"] != 1.0 || !sameList(stringsOfInts(intsOf(series["weekdays"])), []string{"1", "4"}) {
		t.Fatalf("series = %v, want a weekly pattern on Mo, Do whose weekday is the first one", series)
	}
	var want []string
	for _, n := range []int{0, 3, 7, 10, 14, 17, 21, 24, 28, 31, 35, 38} {
		if w.day(n) >= w.day(0) && w.day(n) <= time0().AddDate(0, 0, 28).Format("2006-01-02") && w.day(n) >= time0().AddDate(0, 0, -14).Format("2006-01-02") {
			want = append(want, w.day(n)+" 09:00")
		}
	}
	if got := visitDays(t, e, fx.ClientID); !sameList(got, want) || len(got) < 6 {
		t.Fatalf("visits = %v, want every Monday and Thursday in the generator's reach: %v", got, want)
	}
}

// Story: planungsrhythmus: Jede dritte Woche
func TestWeeklySeriesEveryThirdWeek(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	w := newRhythmWeeks()

	series := patternSeries(t, e, fx, w, 201, map[string]any{"pattern": "weekly", "weekdays": []int{3}, "intervalWeeks": 3})
	if series["intervalWeeks"] != 3.0 || series["anchorWeek"] != w.day(0) {
		t.Fatalf("series = %v, want every 3rd week from the week of validFrom (%s)", series, w.day(0))
	}
	got := visitDays(t, e, fx.ClientID)
	for _, d := range got {
		if d[:10] != w.day(2) && d[:10] != w.day(23) {
			t.Errorf("visit on %s, want only Wednesdays of the start week and every third week after it", d)
		}
	}
	if len(got) == 0 || got[0][:10] != w.day(2) {
		t.Fatalf("visits = %v, want the first on %s", got, w.day(2))
	}
}

// Story: planungsrhythmus: Muster ohne Wochentag
func TestSeriesPatternRefusesNoWeekdayAndAWrongInterval(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	w := newRhythmWeeks()

	for message, fields := range map[string]map[string]any{
		"Bitte mindestens einen Wochentag wählen":                     {"pattern": "weekly", "weekdays": []int{}},
		"Das Intervall muss zwischen 1 und 12 Wochen liegen":          {"pattern": "weekly", "weekdays": []int{2}, "intervalWeeks": 13},
		"Das Intervall muss zwischen 1 und 31 Tagen liegen":           {"pattern": "daily", "dailyKind": "every_n", "intervalDays": 32},
		"Bitte die Position im Monat wählen (1. bis 4. oder letzter)": {"pattern": "monthly", "weekday": 1, "monthOrdinal": 5},
	} {
		out := patternSeries(t, e, fx, w, 409, fields)
		if !anyContains(stringsOf(t, out, "conflicts"), message) {
			t.Errorf("fields %v: conflicts = %v, want %q", fields, out["conflicts"], message)
		}
	}
	if got := e.scalar(t, `SELECT count(*)::text FROM assignments WHERE tenant_id=$1`, fx.ID); got != "0" {
		t.Errorf("%s series saved, want none", got)
	}
}

// Story: planungsrhythmus: Option bei Feiertagsmustern
func TestSeriesPatternRefusesSkipHolidaysOnHolidayPatterns(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	w := newRhythmWeeks()

	for _, kind := range []string{"sundays_holidays", "weekend_holidays"} {
		out := patternSeries(t, e, fx, w, 409, map[string]any{"pattern": "daily", "dailyKind": kind, "skipHolidays": true})
		if !anyContains(stringsOf(t, out, "conflicts"), "Dieses Muster schließt Feiertage ein") {
			t.Errorf("%s: conflicts = %v, want the hint that the pattern includes holidays", kind, out["conflicts"])
		}
	}
	patternSeries(t, e, fx, w, 201, map[string]any{"pattern": "daily", "dailyKind": "workdays", "skipHolidays": true})
}

func TestDailyAndMonthlySeriesAreSavedAndListed(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	w := newRhythmWeeks()

	daily := patternSeries(t, e, fx, w, 201, map[string]any{"pattern": "daily", "dailyKind": "every_n", "intervalDays": 3})
	if daily["pattern"] != "daily" || daily["dailyKind"] != "every_n" || daily["intervalDays"] != 3.0 || len(intsOf(daily["weekdays"])) != 0 {
		t.Fatalf("daily series = %v", daily)
	}
	monthly := patternSeries(t, e, fx, w, 201, map[string]any{"pattern": "monthly", "weekday": 5, "monthOrdinal": -1, "startTime": "11:00", "endTime": "12:00"})
	if monthly["pattern"] != "monthly" || monthly["weekday"] != 5.0 || monthly["monthOrdinal"] != -1.0 {
		t.Fatalf("monthly series = %v", monthly)
	}
	list := e.expect(t, 200, "GET", "/api/v1/assignments?clientId="+fx.ClientID, fx.Tokens["office"], nil)
	if items := list["items"].([]any); len(items) != 2 || items[0].(map[string]any)["pattern"] == "" {
		t.Fatalf("list = %v, want both series with their patterns", list["items"])
	}
}

// A client that sends weekday and intervalWeeks but no pattern must not reset
// a pattern it cannot show.
func TestSavingWithoutAPatternKeepsTheStoredOne(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	w := newRhythmWeeks()

	series := patternSeries(t, e, fx, w, 201, map[string]any{"pattern": "weekly", "weekdays": []int{1, 4}, "skipHolidays": true})
	id := series["id"].(string)
	got := e.expect(t, 200, "PUT", "/api/v1/assignments/"+id, fx.Tokens["office"],
		assignmentBody(fx, fx.EmployeeID, 1, "09:00", "10:30", map[string]any{"validFrom": w.day(0)}))
	if got["pattern"] != "weekly" || !sameList(stringsOfInts(intsOf(got["weekdays"])), []string{"1", "4"}) || got["skipHolidays"] != true || got["endTime"] != "10:30" {
		t.Fatalf("saved = %v, want the new end time and the stored Mo, Do pattern without holidays", got)
	}
}

func stringsOfInts(in []int) []string {
	out := make([]string, 0, len(in))
	for _, n := range in {
		out = append(out, itoa(n))
	}
	return out
}

func time0() time.Time { return time.Now() }

// weekDays lists what the week view of the week starting on monday shows for
// the series, as weekday numbers.
func weekDays(t *testing.T, e *itEnv, token, monday, series string) []int {
	t.Helper()
	out := e.expect(t, 200, "GET", "/api/v1/schedule?weekStart="+monday, token, nil)
	days := []int{}
	for _, a := range out["assignments"].([]any) {
		if slot := a.(map[string]any); slot["id"] == series {
			days = append(days, int(slot["weekday"].(float64)))
		}
	}
	return days
}

// A series shows in the week view on each day it runs, also in weeks far
// beyond the days visits are generated for.
func TestWeekViewShowsAPatternOnItsDays(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	w := newRhythmWeeks()
	late := func(n int) string { return w.day(7 * n) } // Mondays far ahead

	cases := []struct {
		name   string
		fields map[string]any
		weeks  map[int][]int // week number → weekdays shown
	}{
		{"Mo, Do", map[string]any{"pattern": "weekly", "weekdays": []int{1, 4}}, map[int][]int{20: {1, 4}, 21: {1, 4}}},
		{"every 3rd week on Wednesday", map[string]any{"pattern": "weekly", "weekdays": []int{3}, "intervalWeeks": 3, "anchorWeek": late(20)},
			map[int][]int{20: {3}, 21: {}, 22: {}, 23: {3}}},
		{"every 3rd day", map[string]any{"pattern": "daily", "dailyKind": "every_n", "intervalDays": 3, "validFrom": late(20)},
			map[int][]int{20: {1, 4, 7}, 21: {3, 6}, 22: {2, 5}}},
		{"workdays", map[string]any{"pattern": "daily", "dailyKind": "workdays", "validFrom": late(20)}, map[int][]int{20: {1, 2, 3, 4, 5}}},
		{"first Monday of the month", map[string]any{"pattern": "monthly", "weekday": 1, "monthOrdinal": 1, "validFrom": late(20)}, nil},
	}
	for _, c := range cases {
		id := patternSeries(t, e, fx, w, 201, withExtra(map[string]any{"startTime": "09:00", "endTime": "10:00"}, c.fields))["id"].(string)
		for week, want := range c.weeks {
			if got := weekDays(t, e, office, late(week), id); !sameList(stringsOfInts(got), stringsOfInts(want)) {
				t.Errorf("%s, week %d: shown on %v, want %v", c.name, week, got, want)
			}
		}
		e.expect(t, 204, "DELETE", "/api/v1/assignments/"+id, office, nil)
	}
}

// Story: planungsrhythmus: Kurztext im Dienstplan
func TestWeekViewCarriesThePatternForItsShortText(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	w := newRhythmWeeks()

	id := patternSeries(t, e, fx, w, 201, map[string]any{"pattern": "weekly", "weekdays": []int{1}, "skipHolidays": true, "validFrom": "2027-03-22"})["id"].(string)
	easter := e.expect(t, 200, "GET", "/api/v1/schedule?weekStart=2027-03-29", fx.Tokens["office"], nil)
	var holiday map[string]any
	for _, a := range easter["assignments"].([]any) {
		if s := a.(map[string]any); s["id"] == id {
			holiday = s
		}
	}
	if holiday == nil || holiday["weekday"] != 1.0 || holiday["replanReason"] != "holiday" || easter["unplannedCount"] != 1.0 {
		t.Fatalf("the week of Ostermontag shows %v with unplannedCount %v, want the Monday series on 29 March marked replanReason holiday and one unplanned visit", holiday, easter["unplannedCount"])
	}
	out := e.expect(t, 200, "GET", "/api/v1/schedule?weekStart=2027-04-05", fx.Tokens["office"], nil)
	var slot map[string]any
	for _, a := range out["assignments"].([]any) {
		if s := a.(map[string]any); s["id"] == id {
			slot = s
		}
	}
	if slot == nil || slot["pattern"] != "weekly" || slot["skipHolidays"] != true || !sameList(stringsOfInts(intsOf(slot["weekdays"])), []string{"1"}) {
		t.Fatalf("week after Ostermontag = %v, want the Monday series with pattern weekly and skipHolidays", slot)
	}
	if slot["replanReason"] != nil || out["unplannedCount"] != 0.0 {
		t.Fatalf("week after Ostermontag = replanReason %v, unplannedCount %v, want a normal visit and none unplanned", slot["replanReason"], out["unplannedCount"])
	}
	if got := weekDays(t, e, fx.Tokens["office"], "2027-03-22", id); !sameList(stringsOfInts(got), []string{"1"}) {
		t.Fatalf("week before Ostermontag shows %v, want Monday", got)
	}
}
