package api

import (
	"strings"
	"testing"
	"time"
)

func day(s string) time.Time { return monday(s) }

// daysOf lists the days from..to (inclusive) the pattern runs on, as dates.
func daysOf(p seriesPattern, from, to string) string {
	var out []string
	for _, d := range seriesDays(p, day(from), day(to)) {
		out = append(out, d.Format("2006-01-02"))
	}
	return strings.Join(out, " ")
}

func weeklyPattern(from string, interval int, anchor string, weekdays ...int) seriesPattern {
	p := seriesPattern{Kind: patternWeekly, Weekdays: weekdays, IntervalWeeks: interval, ValidFrom: day(from)}
	if anchor != "" {
		p.Anchor = day(anchor)
	}
	return p
}

// Story: planungsrhythmus: Zwei Wochentage in einer Serie
func TestSeriesRunsOnTwoWeekdays(t *testing.T) {
	p := weeklyPattern("2027-01-04", 1, "", 1, 4)
	if got, want := daysOf(p, "2027-01-04", "2027-01-17"), "2027-01-04 2027-01-07 2027-01-11 2027-01-14"; got != want {
		t.Errorf("weekly Mo, Do = %q, want %q", got, want)
	}
}

// Story: planungsrhythmus: Jede dritte Woche
func TestSeriesRunsOnEveryThirdWeek(t *testing.T) {
	p := weeklyPattern("2027-01-04", 3, "2027-01-04", 3)
	if got, want := daysOf(p, "2027-01-04", "2027-02-21"), "2027-01-06 2027-01-27 2027-02-17"; got != want {
		t.Errorf("every 3rd week Wed = %q, want %q (not 13 and 20 January)", got, want)
	}
}

// Story: vierzehntaegige-serien: Bestehende 14-tägige Serie bleibt jede 2. Woche
func TestSeriesRunsOnFortnightlyKeepsTheStartWeek(t *testing.T) {
	p := weeklyPattern("2027-01-04", 2, "2027-01-04", 2)
	if got, want := daysOf(p, "2027-01-04", "2027-02-07"), "2027-01-05 2027-01-19 2027-02-02"; got != want {
		t.Errorf("14-day Tue = %q, want %q", got, want)
	}
}

// Story: planungsrhythmus: Jeden dritten Tag
func TestSeriesRunsOnEveryThirdDay(t *testing.T) {
	p := seriesPattern{Kind: patternDaily, DailyKind: dailyEveryN, IntervalDays: 3, ValidFrom: day("2027-01-04")}
	if got, want := daysOf(p, "2027-01-04", "2027-01-14"), "2027-01-04 2027-01-07 2027-01-10 2027-01-13"; got != want {
		t.Errorf("every 3rd day = %q, want %q (the Sunday, 10 January, included)", got, want)
	}
}

// Story: planungsrhythmus: Jeden Werktag
func TestSeriesRunsOnWorkdays(t *testing.T) {
	p := seriesPattern{Kind: patternDaily, DailyKind: dailyWorkdays, ValidFrom: day("2027-01-04")}
	if got, want := daysOf(p, "2027-01-04", "2027-01-10"), "2027-01-04 2027-01-05 2027-01-06 2027-01-07 2027-01-08"; got != want {
		t.Errorf("workdays = %q, want %q (nothing on 9 and 10 January)", got, want)
	}
}

// Story: planungsrhythmus: Nur Sonn- und Feiertage
func TestSeriesRunsOnSundaysAndHolidays(t *testing.T) {
	p := seriesPattern{Kind: patternDaily, DailyKind: dailySundaysHolidays, ValidFrom: day("2027-03-22")}
	if got, want := daysOf(p, "2027-03-22", "2027-04-04"), "2027-03-26 2027-03-28 2027-03-29 2027-04-04"; got != want {
		t.Errorf("Sundays and holidays = %q, want Karfreitag, Easter Sunday, Ostermontag and 4 April", got)
	}
}

// Story: planungsrhythmus: Wochenende und Feiertage
func TestSeriesRunsOnWeekendAndHolidays(t *testing.T) {
	p := seriesPattern{Kind: patternDaily, DailyKind: dailyWeekendHolidays, ValidFrom: day("2027-05-03")}
	if got, want := daysOf(p, "2027-05-03", "2027-05-09"), "2027-05-06 2027-05-08 2027-05-09"; got != want {
		t.Errorf("Saturday, Sunday and holidays = %q, want Christi Himmelfahrt and the weekend", got)
	}
}

// Story: planungsrhythmus: Jeden ersten Montag
func TestSeriesRunsOnTheFirstMondayOfTheMonth(t *testing.T) {
	p := seriesPattern{Kind: patternMonthly, Weekday: 1, MonthOrdinal: 1, ValidFrom: day("2027-01-01")}
	if got, want := daysOf(p, "2027-01-01", "2027-04-30"), "2027-01-04 2027-02-01 2027-03-01 2027-04-05"; got != want {
		t.Errorf("1st Monday = %q, want %q", got, want)
	}
}

// Story: planungsrhythmus: Letzter Freitag im Monat
func TestSeriesRunsOnTheLastFridayOfTheMonth(t *testing.T) {
	p := seriesPattern{Kind: patternMonthly, Weekday: 5, MonthOrdinal: -1, ValidFrom: day("2027-01-01")}
	if got, want := daysOf(p, "2027-01-01", "2027-03-31"), "2027-01-29 2027-02-26 2027-03-26"; got != want {
		t.Errorf("last Friday = %q, want %q", got, want)
	}
}

// conflictsOf lists the days from..to (inclusive) the pattern runs on that
// fall on a holiday the series wants to skip: the days that become unplanned.
func conflictsOf(p seriesPattern, from, to string) string {
	var out []string
	for _, d := range seriesDays(p, day(from), day(to)) {
		if seriesHolidayConflict(p, d) {
			out = append(out, d.Format("2006-01-02"))
		}
	}
	return strings.Join(out, " ")
}

// Story: planungsrhythmus: Ostermontag fällt aus
func TestSeriesMarksAHolidayAsUnplannedInsteadOfDroppingIt(t *testing.T) {
	p := weeklyPattern("2027-03-22", 1, "", 1)
	p.SkipHolidays = true
	if got, want := daysOf(p, "2027-03-22", "2027-04-06"), "2027-03-22 2027-03-29 2027-04-05"; got != want {
		t.Errorf("Mondays with Ostermontag = %q, want %q (Ostermontag stays, no replacement on 30 March)", got, want)
	}
	if got, want := conflictsOf(p, "2027-03-22", "2027-04-06"), "2027-03-29"; got != want {
		t.Errorf("unplanned days = %q, want only Ostermontag %q", got, want)
	}
	p.SkipHolidays = false
	if got := conflictsOf(p, "2027-03-22", "2027-04-06"); got != "" {
		t.Errorf("without the option the holiday is a normal day, got unplanned %q", got)
	}
}

// Story: planungsrhythmus: Feiertag im Monatsmuster
func TestSeriesMarksAHolidayInAMonthlyPatternAsUnplanned(t *testing.T) {
	p := seriesPattern{Kind: patternMonthly, Weekday: 5, MonthOrdinal: -1, SkipHolidays: true, ValidFrom: day("2027-01-01")}
	if got, want := daysOf(p, "2027-02-01", "2027-04-30"), "2027-02-26 2027-03-26 2027-04-30"; got != want {
		t.Errorf("last Friday = %q, want %q (Karfreitag, 26 March, stays)", got, want)
	}
	if got, want := conflictsOf(p, "2027-02-01", "2027-04-30"), "2027-03-26"; got != want {
		t.Errorf("unplanned days = %q, want only Karfreitag %q", got, want)
	}
}

// An unplanned day takes no weekly hours, and the series does not clash with
// another one on it: hours and conflicts look at what binds.
func TestUnplannedHolidayCountsNeitherInHoursNorConflicts(t *testing.T) {
	p := weeklyPattern("2027-03-22", 1, "", 1)
	p.SkipHolidays = true
	if got := seriesDaysInWeek(p, day("2027-03-29")); got != 0 {
		t.Errorf("hours days in the week of Ostermontag = %d, want 0", got)
	}
	if got := seriesDaysInWeek(p, day("2027-04-05")); got != 1 {
		t.Errorf("hours days in the week after = %d, want 1", got)
	}
	other := weeklyPattern("2027-03-22", 1, "", 1)
	if shared, ok := firstSharedDay(p, other); !ok || shared.Format("2006-01-02") != "2027-03-22" {
		t.Errorf("first shared day = %v %v, want 22 March, not the unplanned Ostermontag", shared, ok)
	}
}

// A daylight-saving change must not shift a day: the counts run on dates.
func TestSeriesRunsOnAcrossDaylightSaving(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Skip("no time zone database")
	}
	old := time.Local
	time.Local = berlin
	defer func() { time.Local = old }()
	p := seriesPattern{Kind: patternDaily, DailyKind: dailyEveryN, IntervalDays: 2, ValidFrom: day("2027-03-26")}
	if got, want := daysOf(p, "2027-03-26", "2027-04-02"), "2027-03-26 2027-03-28 2027-03-30 2027-04-01"; got != want {
		t.Errorf("every 2nd day across the switch to summer time = %q, want %q", got, want)
	}
}

// A series from a request (dates parsed as UTC midnights) and a stored one
// (local midnights) meet on the one day both run, also in a zone east of UTC.
func TestOneDaySeriesMeetOnTheirDay(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Skip("no time zone database")
	}
	old := time.Local
	time.Local = berlin
	defer func() { time.Local = old }()

	to := "2027-03-30"
	req := assignmentRequest{Weekday: 2, ValidFrom: "2027-03-30", ValidTo: &to}
	fromRequest, problem := req.pattern()
	if problem != "" {
		t.Fatal(problem)
	}
	stored := patternOf(Assignment{Weekday: 2, ValidFrom: "2027-03-30", ValidTo: "2027-03-30", IntervalWeeks: 1,
		PatternFields: PatternFields{Pattern: patternWeekly, Weekdays: []int{2}}})
	if shared, ok := firstSharedDay(fromRequest, stored); !ok || shared.Format("2006-01-02") != "2027-03-30" {
		t.Errorf("firstSharedDay = %v, %v, want 2027-03-30", shared, ok)
	}
}

// The fourth weekday of a month stays the fourth when it is also the last one.
func TestMonthlyFourthWeekdayIsAlsoTheLastOne(t *testing.T) {
	p := seriesPattern{Kind: patternMonthly, Weekday: 1, MonthOrdinal: 4, ValidFrom: day("2027-01-01")}
	if got, want := daysOf(p, "2027-02-01", "2027-03-31"), "2027-02-22 2027-03-22"; got != want {
		t.Errorf("4th Monday = %q, want %q (22 February is also the last Monday)", got, want)
	}
}
