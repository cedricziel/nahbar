package api

import (
	"time"
)

// seriesRunsIn reports whether a series with the rhythm runs in the week that
// starts on the Monday week. A series every Nth week runs in its anchor week
// and every Nth week from there, also backwards. The count uses the days
// between the two Mondays, not ISO week numbers, so a year with 53 weeks
// causes no jump.
func seriesRunsIn(week time.Time, intervalWeeks int, anchor time.Time) bool {
	if intervalWeeks <= 1 || anchor.IsZero() {
		return true
	}
	weeks := daysBetween(anchor, week) / 7
	return (weeks%intervalWeeks+intervalWeeks)%intervalWeeks == 0
}

// seriesShareWeeks reports whether two series can run in the same week: one of
// them runs weekly, or their start weeks are an even number of weeks apart.
// It is the Go twin of seriesShareWeeksSQL.
func seriesShareWeeks(intervalA int, anchorA time.Time, intervalB int, anchorB time.Time) bool {
	if intervalA <= 1 || intervalB <= 1 || anchorA.IsZero() || anchorB.IsZero() {
		return true
	}
	return daysBetween(anchorA, anchorB)/7%2 == 0
}

// daysBetween counts the calendar days from a to b; a daylight-saving change
// between them does not shorten or lengthen the distance.
func daysBetween(a, b time.Time) int {
	utc := func(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC) }
	return int(utc(b).Sub(utc(a)).Hours() / 24)
}

// seriesRunsSQL holds when the series a runs in the week that starts on the
// Monday week, an SQL date expression. It is the SQL twin of seriesRunsIn and,
// with it, the only place that calculates the parity.
func seriesRunsSQL(a, week string) string {
	return "(" + a + ".interval_weeks = 1 OR mod((" + week + "::date - " + a + ".anchor_week) / 7, 2) = 0)"
}

// rhythm resolves the weeks of a weekly request: the number of weeks between
// visits and the start week from N = 2 on (the zero time for N = 1). A series
// every Nth week without a start week starts in the week of validFrom. The
// problem is a German message when the request cannot be saved.
func (req assignmentRequest) rhythm() (intervalWeeks int, anchor time.Time, problem string) {
	n := req.IntervalWeeks
	if n == 0 {
		n = 1
	}
	if n < 1 || n > 12 {
		return 0, time.Time{}, "Das Intervall muss zwischen 1 und 12 Wochen liegen"
	}
	if n == 1 {
		return 1, time.Time{}, ""
	}
	if req.AnchorWeek == "" {
		return n, mondayOf(parseDateOrToday(req.ValidFrom)), ""
	}
	anchor, err := time.ParseInLocation("2006-01-02", req.AnchorWeek, time.Local)
	if err != nil || isoWeekday(anchor) != 1 {
		return 0, time.Time{}, "Die Startwoche muss ein Montag sein"
	}
	return n, anchor, ""
}

// nilIfZeroDate is the SQL value of a start week: NULL for weekly series.
func nilIfZeroDate(d time.Time) any {
	if d.IsZero() {
		return nil
	}
	return d.Format("2006-01-02")
}

// keepRhythm fills the pattern a request leaves out from the stored series, so
// a client that does not know patterns cannot reset one: it sends weekday and
// perhaps intervalWeeks, but no pattern. A stored series it can show (weekly,
// one weekday, every week or every second week) takes the request's weekday
// and rhythm as before; any other keeps its pattern whole.
func (req *assignmentRequest) keepRhythm(stored Assignment) {
	if req.Pattern != "" {
		return
	}
	if stored.Pattern != patternWeekly || len(stored.Weekdays) > 1 || stored.IntervalWeeks > 2 {
		req.Pattern, req.Weekday = stored.Pattern, stored.Weekday
		req.Weekdays = stored.Weekdays
		req.DailyKind, req.IntervalDays, req.MonthOrdinal = stored.DailyKind, stored.IntervalDays, stored.MonthOrdinal
		req.IntervalWeeks, req.AnchorWeek = stored.IntervalWeeks, stored.AnchorWeek
		req.SkipHolidays = stored.SkipHolidays
		return
	}
	req.SkipHolidays = stored.SkipHolidays
	if req.IntervalWeeks != 0 {
		return
	}
	req.IntervalWeeks = stored.IntervalWeeks
	if req.AnchorWeek == "" {
		req.AnchorWeek = stored.AnchorWeek
	}
}

func anchorOrZero(anchor *time.Time) time.Time {
	if anchor == nil {
		return time.Time{}
	}
	return *anchor
}

// seriesShareWeeksSQL holds when the series a can run in the same week as a
// series with the rhythm interval (SQL int) and anchor (SQL date or NULL): one
// of them runs weekly, or their start weeks are an even number of weeks apart.
func seriesShareWeeksSQL(a, interval, anchor string) string {
	return "(" + a + ".interval_weeks = 1 OR " + interval + " = 1 OR mod((" + a + ".anchor_week - " + anchor + ") / 7, 2) = 0)"
}
