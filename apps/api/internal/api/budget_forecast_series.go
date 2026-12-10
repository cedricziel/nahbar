package api

import "time"

// forecastSeries is a series as the budget forecast reads it. Its dates are
// local midnights.
type forecastSeries struct {
	Weekday       int
	IntervalWeeks int
	Anchor        time.Time
	ValidFrom     time.Time
	ValidTo       *time.Time
	StartClock    string
}

// days lists the days from..to on which the series would get a visit that
// the plan does not hold yet: the days it runs on, within its validity, in a
// week none of its visits (createdWeeks, by Monday) covers, and not inside an
// absence of the client. It follows the rule ensureVisits plants visits by.
func (s forecastSeries) days(from, to time.Time, createdWeeks map[string]bool, away []absenceSpan) []time.Time {
	var out []time.Time
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		if d.Before(s.ValidFrom) || s.ValidTo != nil && d.After(*s.ValidTo) {
			continue
		}
		if !weeklySeriesRunsOn(d, s.Weekday, s.IntervalWeeks, s.Anchor) || createdWeeks[mondayOf(d).Format(dayLayout)] {
			continue
		}
		start, err := localClock(d.Format(dayLayout), s.StartClock)
		if err != nil || spanHolds(away, start) {
			continue
		}
		out = append(out, d)
	}
	return out
}
