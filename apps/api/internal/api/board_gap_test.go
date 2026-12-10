package api

import "testing"

func hm(h, m int) int { return h*60 + m }

func TestTravelMinutesRoundUpToFiveMinutes(t *testing.T) {
	for km, want := range map[float64]int{0: 0, -1: 0, 0.5: 5, 2.5: 5, 2.6: 10, 7.5: 15, 14: 30, 15: 30, 15.1: 35} {
		if got := travelMinutes(km); got != want {
			t.Errorf("travelMinutes(%v) = %d, want %d", km, got, want)
		}
	}
}

func TestFindGap(t *testing.T) {
	window := gapWindow{earliest: hm(10, 0), latest: hm(13, 0)}
	for name, c := range map[string]struct {
		stops    []gapStop
		duration int
		window   gapWindow
		want     int
		ok       bool
	}{
		"an empty day starts when the planning day does": {nil, 120, planningDay, hm(8, 0), true},
		"an empty day starts at the opening of a window": {nil, 120, window, hm(10, 0), true},
		"the gap after a visit adds the travel time": {
			[]gapStop{{hm(8, 0), hm(10, 0), 7.5}}, 120, window, hm(10, 15), true},
		"between two visits when both fit": {
			[]gapStop{{hm(8, 0), hm(10, 0), 7.5}, {hm(13, 0), hm(15, 0), 5}}, 120, window, hm(10, 15), true},
		"a gap that is too small": {
			[]gapStop{{hm(8, 0), hm(10, 0), 0}, {hm(11, 30), hm(13, 0), 0}}, 120, planningDay, hm(13, 0), true},
		"no room in the window": {
			[]gapStop{{hm(9, 0), hm(14, 0), 0}}, 120, window, 0, false},
		"the window limit is a possible start": {
			[]gapStop{{hm(8, 0), hm(13, 0), 0}}, 60, window, hm(13, 0), true},
		"five minutes past the window limit is none": {
			[]gapStop{{hm(8, 0), hm(13, 5), 0}}, 60, window, 0, false},
		"the planning day ends at 18:00": {
			[]gapStop{{hm(8, 0), hm(17, 0), 0}}, 120, planningDay, 0, false},
		"the visit may end at 18:00": {
			[]gapStop{{hm(8, 0), hm(16, 0), 0}}, 120, planningDay, hm(16, 0), true},
		"the travel to the next visit counts": {
			[]gapStop{{hm(12, 0), hm(14, 0), 15}}, 120, window, 0, false},
		"a missing position adds no travel time": {
			[]gapStop{{hm(8, 0), hm(10, 0), -1}}, 120, window, hm(10, 0), true},
	} {
		got, ok := findGap(c.stops, c.duration, c.window)
		if ok != c.ok || got != c.want {
			t.Errorf("%s: findGap = %d, %v, want %d, %v", name, got, ok, c.want, c.ok)
		}
	}
}

func TestFitsAtAFixedStart(t *testing.T) {
	stops := []gapStop{{hm(8, 30), hm(10, 0), 0}}
	if fitsAt(stops, hm(9, 0), 60) {
		t.Errorf("a visit from 09:00 overlaps the one until 10:00")
	}
	if !fitsAt(stops, hm(10, 0), 60) {
		t.Errorf("a visit from 10:00 starts when the other ends")
	}
	if fitsAt([]gapStop{{hm(8, 30), hm(10, 0), 15}}, hm(10, 0), 60) {
		t.Errorf("a visit from 10:00 leaves no time to drive 15 km")
	}
}
