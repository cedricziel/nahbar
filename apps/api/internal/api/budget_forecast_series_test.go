package api

import (
	"slices"
	"testing"
	"time"
)

func forecastDay(s string) time.Time {
	d, err := time.ParseInLocation("2006-01-02", s, time.Local)
	if err != nil {
		panic(err)
	}
	return d
}

func forecastDays(days ...string) []time.Time {
	out := make([]time.Time, len(days))
	for i, d := range days {
		out[i] = forecastDay(d)
	}
	return out
}

func tuesdayForecastSeries() forecastSeries {
	return forecastSeries{
		Pattern:    seriesPattern{Kind: patternWeekly, Weekdays: []int{2}, IntervalWeeks: 1, ValidFrom: forecastDay("2026-01-06")},
		StartClock: "09:00",
	}
}

func createdWeeks(mondays ...string) forecastCovered {
	out := forecastCovered{weeks: map[string]bool{}}
	for _, m := range mondays {
		out.weeks[m] = true
	}
	return out
}

func createdDays(days ...string) forecastCovered {
	out := forecastCovered{days: map[string]bool{}}
	for _, d := range days {
		out.days[d] = true
	}
	return out
}

func checkDays(t *testing.T, got []time.Time, want ...string) {
	t.Helper()
	if !slices.EqualFunc(got, forecastDays(want...), time.Time.Equal) {
		t.Fatalf("days = %v, want %v", got, want)
	}
}

// Story: budgetprognose: Serie ohne angelegte Einsätze
func TestForecastSeriesRunsOnPastTheCreatedWeeks(t *testing.T) {
	created := createdWeeks("2026-10-05", "2026-10-12", "2026-10-19", "2026-10-26")
	got := tuesdayForecastSeries().days(forecastDay("2026-10-02"), forecastDay("2026-12-31"), created, nil)
	checkDays(t, got, "2026-11-03", "2026-11-10", "2026-11-17", "2026-11-24", "2026-12-01", "2026-12-08", "2026-12-15", "2026-12-22", "2026-12-29")
}

// Story: budgetprognose: Serie endet vor Jahresende
func TestForecastSeriesStopsAtItsEnd(t *testing.T) {
	s := tuesdayForecastSeries()
	end := forecastDay("2026-11-30")
	s.Pattern.ValidTo = &end
	got := s.days(forecastDay("2026-10-02"), forecastDay("2026-12-31"), forecastCovered{}, nil)
	if len(got) != 8 || !got[len(got)-1].Equal(forecastDay("2026-11-24")) {
		t.Fatalf("days = %v", got)
	}
}

// Story: budgetprognose: Abwesenheit im Plan
func TestForecastSeriesSkipsTheClientsAbsence(t *testing.T) {
	away := []absenceSpan{{from: forecastDay("2026-12-01"), until: forecastDay("2026-12-15")}}
	got := tuesdayForecastSeries().days(forecastDay("2026-11-28"), forecastDay("2026-12-31"), forecastCovered{}, away)
	checkDays(t, got, "2026-12-15", "2026-12-22", "2026-12-29")
}

func TestForecastSeriesEveryFortnightCountsOnlyItsWeeks(t *testing.T) {
	s := tuesdayForecastSeries()
	s.Pattern.IntervalWeeks, s.Pattern.Anchor = 2, forecastDay("2026-10-05")
	got := s.days(forecastDay("2026-10-02"), forecastDay("2026-12-31"), forecastCovered{}, nil)
	checkDays(t, got, "2026-10-06", "2026-10-20", "2026-11-03", "2026-11-17", "2026-12-01", "2026-12-15", "2026-12-29")
}

func TestForecastSeriesStartsWithItsValidity(t *testing.T) {
	s := tuesdayForecastSeries()
	s.Pattern.ValidFrom = forecastDay("2026-12-09")
	checkDays(t, s.days(forecastDay("2026-10-02"), forecastDay("2026-12-31"), forecastCovered{}, nil), "2026-12-15", "2026-12-22", "2026-12-29")
}

// Story: budgetprognose: Serie ohne angelegte Einsätze
func TestForecastSeriesWithSeveralWeekdaysIsCoveredByTheExactDay(t *testing.T) {
	s := tuesdayForecastSeries()
	s.Pattern.Weekdays = []int{2, 4}
	got := s.days(forecastDay("2026-12-07"), forecastDay("2026-12-13"), createdDays("2026-12-08"), nil)
	checkDays(t, got, "2026-12-10")
}

// Story: budgetprognose: Serie ohne angelegte Einsätze
func TestForecastSeriesOfOneWeekdayIsCoveredByItsWeek(t *testing.T) {
	got := tuesdayForecastSeries().days(forecastDay("2026-12-07"), forecastDay("2026-12-20"), createdWeeks("2026-12-07"), nil)
	checkDays(t, got, "2026-12-15")
}

func TestForecastDailySeriesRunsOnItsDays(t *testing.T) {
	s := tuesdayForecastSeries()
	s.Pattern = seriesPattern{Kind: patternDaily, DailyKind: dailyWorkdays, ValidFrom: forecastDay("2026-12-01")}
	checkDays(t, s.days(forecastDay("2026-12-04"), forecastDay("2026-12-09"), forecastCovered{}, nil), "2026-12-04", "2026-12-07", "2026-12-08", "2026-12-09")
}

func TestForecastMonthlySeriesRunsOnItsOrdinal(t *testing.T) {
	s := tuesdayForecastSeries()
	s.Pattern = seriesPattern{Kind: patternMonthly, Weekday: 2, MonthOrdinal: 1, ValidFrom: forecastDay("2026-01-01")}
	checkDays(t, s.days(forecastDay("2026-11-01"), forecastDay("2026-12-31"), forecastCovered{}, nil), "2026-11-03", "2026-12-01")
}
