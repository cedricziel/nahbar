package api

import (
	"time"

	"matthias/api/internal/holidays"
)

// The patterns of a series (assignments.pattern) and the variants of a daily
// one (assignments.daily_kind).
const (
	patternWeekly  = "weekly"
	patternDaily   = "daily"
	patternMonthly = "monthly"

	dailyEveryN          = "every_n"
	dailyWorkdays        = "workdays"
	dailySundaysHolidays = "sundays_holidays"
	dailyWeekendHolidays = "weekend_holidays"
)

// seriesPattern is the rule that says on which days a series runs. Days are
// calendar days in the service's time zone; nothing here depends on a zone.
type seriesPattern struct {
	Kind string
	// Weekdays (1 = Monday … 7 = Sunday) and IntervalWeeks with its start
	// week Anchor (a Monday, zero while IntervalWeeks is 1) belong to the weekly
	// pattern.
	Weekdays      []int
	IntervalWeeks int
	Anchor        time.Time
	// DailyKind and, for every_n, IntervalDays belong to the daily pattern;
	// every_n counts the days from ValidFrom.
	DailyKind    string
	IntervalDays int
	// Weekday and MonthOrdinal (1 to 4, or -1 for the last) belong to the
	// monthly pattern.
	Weekday      int
	MonthOrdinal int
	// SkipHolidays drops the statutory holidays of North Rhine-Westphalia.
	SkipHolidays bool
	ValidFrom    time.Time
}

// seriesRunsOn reports whether a series with the pattern runs on the day. It
// is the one rule behind visit generation, the week view, conflict checks,
// absences and weekly hours; the validity of the series is the caller's.
func seriesRunsOn(p seriesPattern, day time.Time) bool {
	if p.SkipHolidays && holidays.IsNRW(day) {
		return false
	}
	switch p.Kind {
	case patternDaily:
		return dailyRunsOn(p, day)
	case patternMonthly:
		return isoWeekday(day) == p.Weekday && monthOrdinalOf(day) == p.MonthOrdinal
	default:
		for _, weekday := range p.Weekdays {
			if weekday == isoWeekday(day) {
				return seriesRunsIn(mondayOf(day), p.IntervalWeeks, p.Anchor)
			}
		}
		return false
	}
}

func dailyRunsOn(p seriesPattern, day time.Time) bool {
	switch p.DailyKind {
	case dailyEveryN:
		n := max(p.IntervalDays, 1)
		return (daysBetween(p.ValidFrom, day)%n+n)%n == 0
	case dailyWorkdays:
		return isoWeekday(day) <= 5
	case dailySundaysHolidays:
		return isoWeekday(day) == 7 || holidays.IsNRW(day)
	case dailyWeekendHolidays:
		return isoWeekday(day) >= 6 || holidays.IsNRW(day)
	}
	return false
}

// monthOrdinalOf says which of its weekday in the month the day is: 1 to 4,
// and -1 for the last one, which can also be the fourth or the fifth.
func monthOrdinalOf(day time.Time) int {
	if day.AddDate(0, 0, 7).Month() != day.Month() {
		return -1
	}
	return (day.Day()-1)/7 + 1
}

// seriesDays lists the days from..to (inclusive, local midnights) the series
// runs on.
func seriesDays(p seriesPattern, from, to time.Time) []time.Time {
	var days []time.Time
	for d := truncateDay(from); !d.After(to); d = d.AddDate(0, 0, 1) {
		if seriesRunsOn(p, d) {
			days = append(days, d)
		}
	}
	return days
}
