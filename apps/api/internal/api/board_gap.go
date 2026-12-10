package api

import "math"

// The planning day the board looks in when an Einsatz has no time of its own,
// and the assumed driving speed. The speed is an assumption until the travel
// time is answered (A24): travel only knows kilometres.
const (
	boardDayStart       = 8 * 60
	boardDayEnd         = 18 * 60
	boardKmPerHour      = 30.0
	boardTimeStepMinute = 5
)

// gapStop is a visit of a carer's day, in minutes since midnight. Km is the
// distance between the client of the visit and the client being planned, or a
// negative number while a position is missing; a missing position adds no
// travel time, and the board says "Weg unbekannt" for it.
type gapStop struct {
	start, end int
	km         float64
}

// travelMinutes is the driving time of km kilometres at boardKmPerHour,
// rounded up to full five minutes.
func travelMinutes(km float64) int {
	if km <= 0 {
		return 0
	}
	return int(math.Ceil(km*60/boardKmPerHour/boardTimeStepMinute-1e-9)) * boardTimeStepMinute
}

// gapWindow limits where a visit of duration minutes may start. earliest and
// latest are the first and the last allowed start; end, if positive, is the
// latest allowed end of the visit (the planning day has one, a time window of
// an Einsatz does not).
type gapWindow struct {
	earliest, latest, end int
}

// planningDay is the window for an Einsatz without a time.
var planningDay = gapWindow{earliest: boardDayStart, latest: boardDayEnd, end: boardDayEnd}

// fitsAt reports whether a visit of duration minutes from start fits into the
// tour: no overlap with a stop, and enough driving time from the stop before
// and to the stop after. stops are sorted by start.
func fitsAt(stops []gapStop, start, duration int) bool {
	end := start + duration
	var before, after *gapStop
	for i := range stops {
		stop := &stops[i]
		switch {
		case stop.start < end && stop.end > start:
			return false
		case stop.end <= start && (before == nil || stop.end > before.end):
			before = stop
		case stop.start >= end && (after == nil || stop.start < after.start):
			after = stop
		}
	}
	if before != nil && start < before.end+travelMinutes(before.km) {
		return false
	}
	return after == nil || end+travelMinutes(after.km) <= after.start
}

// findGap is the earliest start in the window, on a five-minute mark, at which
// a visit of duration minutes fits into the tour; ok is false if there is none.
func findGap(stops []gapStop, duration int, window gapWindow) (start int, ok bool) {
	first := (window.earliest + boardTimeStepMinute - 1) / boardTimeStepMinute * boardTimeStepMinute
	for t := first; t <= window.latest; t += boardTimeStepMinute {
		if window.end > 0 && t+duration > window.end {
			return 0, false
		}
		if fitsAt(stops, t, duration) {
			return t, true
		}
	}
	return 0, false
}
