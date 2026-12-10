package api

// visitRate is a rhythm as far as the open demand needs it: how many visits it
// means per week on average. A care demand and a series both convert to it, so
// both are counted by one rule.
type visitRate struct {
	Kind          string
	Visits        int // visits per interval of a weekly pattern
	IntervalWeeks int
	DailyKind     string
	IntervalDays  int
}

// perWeek is the average number of visits per week: n/N for a weekly pattern
// with n visits every N weeks, 7/N for every N-th day, 5 for workdays, 1 for
// Sundays and holidays, 2 for Saturdays, Sundays and holidays, 12/52 for a
// monthly pattern. Holidays and the option to skip them do not change it.
func (r visitRate) perWeek() float64 {
	switch r.Kind {
	case patternDaily:
		switch r.DailyKind {
		case dailyEveryN:
			return 7 / float64(max(r.IntervalDays, 1))
		case dailyWorkdays:
			return 5
		case dailySundaysHolidays:
			return 1
		case dailyWeekendHolidays:
			return 2
		}
	case patternMonthly:
		return 12.0 / 52
	case patternWeekly:
		return float64(r.Visits) / float64(max(r.IntervalWeeks, 1))
	}
	return 0
}

// rate is the conversion of a care demand; the zero rate for a demand without
// a rhythm or on demand.
func (d *CareDemand) rate() visitRate {
	r := visitRate{Kind: d.kind(), DailyKind: d.DailyKind}
	if d.Visits != nil {
		r.Visits = *d.Visits
	}
	if d.IntervalWeeks != nil {
		r.IntervalWeeks = *d.IntervalWeeks
	}
	if d.IntervalDays != nil {
		r.IntervalDays = *d.IntervalDays
	}
	return r
}
