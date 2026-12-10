package api

import (
	"time"
)

// seriesRunsIn reports whether a series with the rhythm runs in the week that
// starts on the Monday week. A 14-day series runs in its anchor week and every
// second week from there, also backwards. The parity counts the days between
// the two Mondays, not ISO week numbers, so a year with 53 weeks causes no jump.
func seriesRunsIn(week time.Time, intervalWeeks int, anchor time.Time) bool {
	if intervalWeeks <= 1 || anchor.IsZero() {
		return true
	}
	weeks := daysBetween(anchor, week) / 7
	return weeks%2 == 0
}

// seriesShareWeeks reports whether two series can run in the same week: one of
// them runs weekly, or their start weeks are an even number of weeks apart.
// It is the Go twin of seriesShareWeeksSQL.
// weeklySeriesRunsOn reports whether the series with the weekday (1 Monday to 7 Sunday)
// and rhythm has a visit on the day d. Planting visits and the budget forecast
// decide the days of a series by it.
func weeklySeriesRunsOn(d time.Time, weekday, intervalWeeks int, anchor time.Time) bool {
	return int(d.Weekday()) == weekday%7 && seriesRunsIn(mondayOf(d), intervalWeeks, anchor)
}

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

// rhythm resolves the rhythm of a request: the number of weeks between visits
// and the start week of a 14-day series (the zero time for weekly series). A
// 14-day series without a start week starts in the week of validFrom. The
// problem is a German message when the request cannot be saved.
func (req assignmentRequest) rhythm() (intervalWeeks int, anchor time.Time, problem string) {
	switch req.IntervalWeeks {
	case 0, 1:
		return 1, time.Time{}, ""
	case 2:
	default:
		return 0, time.Time{}, "Der Rhythmus muss wöchentlich oder 14-tägig sein"
	}
	if req.AnchorWeek == "" {
		return 2, mondayOf(parseDateOrToday(req.ValidFrom)), ""
	}
	anchor, err := time.ParseInLocation("2006-01-02", req.AnchorWeek, time.Local)
	if err != nil || isoWeekday(anchor) != 1 {
		return 0, time.Time{}, "Die Startwoche muss ein Montag sein"
	}
	return 2, anchor, ""
}

// nilIfZeroDate is the SQL value of a start week: NULL for weekly series.
func nilIfZeroDate(d time.Time) any {
	if d.IsZero() {
		return nil
	}
	return d.Format("2006-01-02")
}

// keepRhythm fills a rhythm the request leaves out from the stored series, so
// a client that does not know the rhythm cannot turn a 14-day series weekly.
func (req *assignmentRequest) keepRhythm(stored Assignment) {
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
