package api

import (
	"slices"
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

// pattern resolves the pattern of a request, filling what it leaves out: no
// pattern is weekly on weekday (or weekdays) every week. The problem is a
// German message when the request cannot be saved.
func (req assignmentRequest) pattern() (p seriesPattern, problem string) {
	p = seriesPattern{Kind: req.Pattern, SkipHolidays: req.SkipHolidays, ValidFrom: parseDateOrToday(req.ValidFrom)}
	if p.Kind == "" {
		p.Kind = patternWeekly
	}
	const badWeekday = "Wochentag muss zwischen 1 und 7 liegen"
	switch p.Kind {
	case patternWeekly:
		days := req.Weekdays
		if days == nil {
			days = []int{req.Weekday}
		}
		if len(days) == 0 {
			return p, "Bitte mindestens einen Wochentag wählen"
		}
		for _, d := range days {
			if d < 1 || d > 7 {
				return p, badWeekday
			}
		}
		p.Weekdays = slices.Compact(slices.Sorted(slices.Values(days)))
		p.IntervalWeeks, p.Anchor, problem = req.rhythm()
		if problem != "" {
			return p, problem
		}
	case patternDaily:
		p.IntervalWeeks, p.DailyKind = 1, req.DailyKind
		switch req.DailyKind {
		case dailyEveryN:
			if req.IntervalDays < 1 || req.IntervalDays > 31 {
				return p, "Das Intervall muss zwischen 1 und 31 Tagen liegen"
			}
			p.IntervalDays = req.IntervalDays
		case dailyWorkdays:
		case dailySundaysHolidays, dailyWeekendHolidays:
			if req.SkipHolidays {
				return p, "Dieses Muster schließt Feiertage ein"
			}
		default:
			return p, "Bitte wählen, wie oft die Serie täglich läuft"
		}
	case patternMonthly:
		p.IntervalWeeks = 1
		if req.Weekday < 1 || req.Weekday > 7 {
			return p, badWeekday
		}
		if !slices.Contains([]int{1, 2, 3, 4, -1}, req.MonthOrdinal) {
			return p, "Bitte die Position im Monat wählen (1. bis 4. oder letzter)"
		}
		p.Weekday, p.MonthOrdinal = req.Weekday, req.MonthOrdinal
	default:
		return p, "Das Muster muss wöchentlich, täglich oder monatlich sein"
	}
	return p, ""
}

// weekdayColumn is the weekday kept in assignments.weekday: the first weekday
// of a weekly pattern, the weekday of a monthly one and the weekday of the
// first day of a daily one.
func (p seriesPattern) weekdayColumn() int {
	switch p.Kind {
	case patternWeekly:
		return p.Weekdays[0]
	case patternMonthly:
		return p.Weekday
	}
	return isoWeekday(p.ValidFrom)
}

// weekdaysColumn is the SQL value of assignments.weekdays: NULL unless weekly.
func (p seriesPattern) weekdaysColumn() any {
	if p.Kind != patternWeekly {
		return nil
	}
	days := make([]int16, len(p.Weekdays))
	for i, d := range p.Weekdays {
		days[i] = int16(d)
	}
	return days
}

// patternWriteColumns are the columns sqlArgs fills, in its order.
const patternWriteColumns = `weekday, pattern, weekdays, daily_kind, interval_days, month_ordinal, skip_holidays, interval_weeks, anchor_week`

// sqlArgs are the values of the columns patternWriteSQL names, in that order:
// weekday, pattern, weekdays, daily_kind, interval_days, month_ordinal,
// skip_holidays, interval_weeks, anchor_week.
func (p seriesPattern) sqlArgs() []any {
	return []any{p.weekdayColumn(), p.Kind, p.weekdaysColumn(), nilIfEmpty(p.DailyKind), nilIfZero(p.IntervalDays),
		nilIfZero(p.MonthOrdinal), p.SkipHolidays, p.IntervalWeeks, nilIfZeroDate(p.Anchor)}
}

func nilIfZero(n int) any {
	if n == 0 {
		return nil
	}
	return n
}

// patternColumnsSQL selects the PatternFields of the assignment alias a.
const patternColumnsSQL = `a.pattern, COALESCE(a.weekdays, '{}'::smallint[]), COALESCE(a.daily_kind, ''),
	COALESCE(a.interval_days, 0), COALESCE(a.month_ordinal, 0), a.skip_holidays`

// targets are the scan destinations of patternColumnsSQL.
func (f *PatternFields) targets() []any {
	return []any{&f.Pattern, &f.Weekdays, &f.DailyKind, &f.IntervalDays, &f.MonthOrdinal, &f.SkipHolidays}
}

// patternOf is the pattern of a stored series.
func patternOf(a Assignment) seriesPattern {
	validFrom, _ := time.ParseInLocation(dayLayout, a.ValidFrom, time.Local)
	anchor, _ := time.ParseInLocation(dayLayout, a.AnchorWeek, time.Local)
	return seriesPattern{Kind: a.Pattern, Weekdays: a.Weekdays, IntervalWeeks: a.IntervalWeeks, Anchor: anchor,
		DailyKind: a.DailyKind, IntervalDays: a.IntervalDays, Weekday: a.Weekday, MonthOrdinal: a.MonthOrdinal,
		SkipHolidays: a.SkipHolidays, ValidFrom: validFrom}
}

// weekdaysList is the weekdays a weekly pattern runs on, empty otherwise, as
// the API shows them.
func (p seriesPattern) weekdaysList() []int {
	if p.Kind != patternWeekly {
		return []int{}
	}
	return p.Weekdays
}
