package api

import (
	"fmt"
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
	// ValidFrom and ValidTo (nil while open-ended) bound the series.
	ValidFrom time.Time
	ValidTo   *time.Time
}

// seriesRunsOn reports whether a series with the pattern runs on the day: the
// rule behind visit generation and the week view; the validity of the series
// is the caller's. A holiday does not stop it, whatever SkipHolidays says: see
// seriesHolidayConflict.
func seriesRunsOn(p seriesPattern, day time.Time) bool {
	switch p.Kind {
	case patternDaily:
		return dailyRunsOn(p, day)
	case patternMonthly:
		return isoWeekday(day) == p.Weekday && isMonthOrdinal(day, p.MonthOrdinal)
	default:
		for _, weekday := range p.Weekdays {
			if weekday == isoWeekday(day) {
				return seriesRunsIn(mondayOf(day), p.IntervalWeeks, p.Anchor)
			}
		}
		return false
	}
}

// seriesHolidayConflict reports whether the day is a holiday the series wants
// to skip. A visit on such a day is created as unplanned (replan_reason
// 'holiday') instead of being dropped. Only meaningful on a day the series
// runs on.
func seriesHolidayConflict(p seriesPattern, day time.Time) bool {
	return p.SkipHolidays && holidays.IsNRW(day)
}

// seriesBindsOn reports whether the series has a binding visit on the day: it
// runs there and the day is no unplanned holiday. Hours, conflicts, absences
// and the budget forecast count only such days.
func seriesBindsOn(p seriesPattern, day time.Time) bool {
	return seriesRunsOn(p, day) && !seriesHolidayConflict(p, day)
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

// isMonthOrdinal says whether the day is the ordinal-th of its weekday in the
// month (1 to 4) or, for -1, the last one. The last one can also be the fourth
// or the fifth.
func isMonthOrdinal(day time.Time, ordinal int) bool {
	if ordinal == -1 {
		return day.AddDate(0, 0, 7).Month() != day.Month()
	}
	return (day.Day()-1)/7+1 == ordinal
}

// seriesBindingDays lists the days from..to (inclusive, local midnights) the
// series has binding visits on: seriesDays without the unplanned holidays.
func seriesBindingDays(p seriesPattern, from, to time.Time) []time.Time {
	return slices.DeleteFunc(seriesDays(p, from, to), func(d time.Time) bool { return seriesHolidayConflict(p, d) })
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
	p = seriesPattern{Kind: req.Pattern, SkipHolidays: req.SkipHolidays, ValidFrom: localDay(parseDateOrToday(req.ValidFrom))}
	if end, _ := parseOptionalDate(req.ValidTo); end != nil {
		last := localDay(*end)
		p.ValidTo = &last
	}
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

// seriesRunsBetweenSQL holds when series alias runs on a day of lo..hi, both
// SQL date expressions. A series that ends before it starts, as an exit leaves
// it, runs never, so its end is compared with the later of lo and its start.
func seriesRunsBetweenSQL(alias, lo, hi string) string {
	return alias + ".valid_from <= " + hi +
		" AND COALESCE(" + alias + ".valid_to, 'infinity'::date) >= GREATEST(" + lo + ", " + alias + ".valid_from)"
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
	var validTo *time.Time
	if a.ValidTo != "" {
		end, _ := time.ParseInLocation(dayLayout, a.ValidTo, time.Local)
		validTo = &end
	}
	return seriesPattern{ValidTo: validTo, Kind: a.Pattern, Weekdays: a.Weekdays, IntervalWeeks: a.IntervalWeeks, Anchor: anchor,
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

// sharedDayHorizon is how far past the later start two series are compared: a
// year holds every repetition of the weekly and daily intervals (up to 12
// weeks and 31 days), every monthly pattern and every holiday.
const sharedDayHorizon = 366

// firstSharedDay returns the first day on which both series run, within both
// validities and at most a year after the later start.
func firstSharedDay(a, b seriesPattern) (time.Time, bool) {
	from := a.ValidFrom
	if b.ValidFrom.After(from) {
		from = b.ValidFrom
	}
	to := from.AddDate(0, 0, sharedDayHorizon)
	for _, end := range []*time.Time{a.ValidTo, b.ValidTo} {
		if end != nil && end.Before(to) {
			to = *end
		}
	}
	for d := truncateDay(from); !d.After(to); d = d.AddDate(0, 0, 1) {
		if seriesBindsOn(a, d) && seriesBindsOn(b, d) {
			return d, true
		}
	}
	return time.Time{}, false
}

// germanWeekdayDate writes a day as "Montag, 4. Januar 2027".
func germanWeekdayDate(d time.Time) string {
	names := [...]string{"Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag", "Sonntag"}
	return fmt.Sprintf("%s, %d. %s %d", names[isoWeekday(d)-1], d.Day(), germanMonths[d.Month()-1], d.Year())
}

// firstWeekRunning finds the week that judges a new series: the first week
// from today (or the start of the series, when later) in which it runs, and
// how many days it runs in that week.
func firstWeekRunning(p seriesPattern, today time.Time) (monday time.Time, days int) {
	start := today
	if p.ValidFrom.After(start) {
		start = p.ValidFrom
	}
	if p.ValidTo != nil && start.After(*p.ValidTo) {
		start = p.ValidFrom
	}
	first := mondayOf(start)
	for week := 0; week < 60; week++ {
		monday = first.AddDate(0, 0, 7*week)
		if days = seriesDaysInWeek(p, monday); days > 0 {
			return monday, days
		}
	}
	return first, 0
}

// seriesDaysInWeek counts the days of the week starting on monday the pattern
// runs on. The weekly hours judge a typical week of the series, so a series
// that starts on a Thursday still counts its Monday of that week; the caller
// picks weeks the series is valid in.
func seriesDaysInWeek(p seriesPattern, monday time.Time) int {
	return len(seriesBindingDays(p, monday, monday.AddDate(0, 0, 6)))
}

// localDay is the calendar day of t as a midnight in the service's zone, the
// form all days of a pattern have; parseDate yields UTC midnights.
func localDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}
