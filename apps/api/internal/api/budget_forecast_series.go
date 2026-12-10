package api

import "time"

// forecastSeries is a series as the budget forecast reads it. The dates of
// its pattern are local midnights.
type forecastSeries struct {
	Pattern    seriesPattern
	StartClock string
}

// forecastCovered holds what the plan already has for a series: the Mondays
// of the weeks and the days of its visits, kept or moved ones included.
type forecastCovered struct {
	weeks, days map[string]bool
}

// days lists the days from..to on which the series would get a visit that
// the plan does not hold yet: the days it runs on, within its validity, not
// covered by a visit and not inside an absence of the client. It follows the
// rule ensureVisits plants visits by: a series of one weekday is covered by
// any visit of its week, a pattern of several days has to be exact.
func (s forecastSeries) days(from, to time.Time, covered forecastCovered, away []absenceSpan) []time.Time {
	p := s.Pattern
	coversWeek := p.Kind == patternWeekly && len(p.Weekdays) == 1
	var out []time.Time
	for _, d := range seriesBindingDays(p, from, to) {
		if d.Before(p.ValidFrom) || p.ValidTo != nil && d.After(*p.ValidTo) {
			continue
		}
		if coversWeek && covered.weeks[mondayOf(d).Format(dayLayout)] || covered.days[d.Format(dayLayout)] {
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
