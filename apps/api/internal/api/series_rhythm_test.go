package api

import (
	"testing"
	"time"
)

func monday(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02", s, time.Local)
	if err != nil {
		panic(err)
	}
	return t
}

func TestSeriesRunsIn(t *testing.T) {
	cases := []struct {
		name     string
		week     string
		interval int
		anchor   string
		want     bool
	}{
		{"weekly runs every week", "2027-01-11", 1, "", true},
		{"anchor week itself", "2027-01-04", 2, "2027-01-04", true},
		{"week after the anchor is free", "2027-01-11", 2, "2027-01-04", false},
		{"two weeks after the anchor", "2027-01-18", 2, "2027-01-04", true},
		{"across the turn of the year 2026/27", "2026-12-28", 2, "2026-12-14", true},
		{"week 53 of 2026 is just the next week", "2026-12-28", 2, "2026-12-21", false},
		{"first week of 2027 follows week 53 of 2026", "2027-01-04", 2, "2026-12-21", true},
		{"a week before the anchor counts backwards", "2026-12-28", 2, "2027-01-04", false},
		{"two weeks before the anchor", "2026-12-21", 2, "2027-01-04", true},
		{"far before the anchor", "2026-01-05", 2, "2027-01-04", true},
		{"one week before the anchor, odd distance", "2026-01-12", 2, "2027-01-04", false},
	}
	for _, c := range cases {
		var anchor time.Time
		if c.anchor != "" {
			anchor = monday(c.anchor)
		}
		if got := seriesRunsIn(monday(c.week), c.interval, anchor); got != c.want {
			t.Errorf("%s: seriesRunsIn(%s, %d, %s) = %v, want %v", c.name, c.week, c.interval, c.anchor, got, c.want)
		}
	}
}

// The parity counts days between Mondays, so a daylight-saving change between
// the two never shifts a week.
func TestSeriesRunsInAcrossDaylightSaving(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Skip("no time zone database")
	}
	anchor := time.Date(2027, 3, 22, 0, 0, 0, 0, berlin)
	for week, want := range map[string]bool{"2027-03-29": false, "2027-04-05": true, "2027-04-12": false} {
		d, _ := time.ParseInLocation("2006-01-02", week, berlin)
		if got := seriesRunsIn(d, 2, anchor); got != want {
			t.Errorf("week %s: %v, want %v", week, got, want)
		}
	}
}

func TestAssignmentRhythm(t *testing.T) {
	cases := []struct {
		name     string
		req      assignmentRequest
		interval int
		anchor   string
		problem  bool
	}{
		{"weekly by default", assignmentRequest{ValidFrom: "2027-01-06"}, 1, "", false},
		{"weekly ignores a given anchor", assignmentRequest{IntervalWeeks: 1, AnchorWeek: "2027-01-04"}, 1, "", false},
		{"14-day without anchor starts in the week of validFrom", assignmentRequest{IntervalWeeks: 2, ValidFrom: "2027-01-06"}, 2, "2027-01-04", false},
		{"14-day with anchor", assignmentRequest{IntervalWeeks: 2, AnchorWeek: "2027-01-11", ValidFrom: "2027-01-04"}, 2, "2027-01-11", false},
		{"anchor must be a Monday", assignmentRequest{IntervalWeeks: 2, AnchorWeek: "2027-01-05"}, 0, "", true},
		{"anchor must be a date", assignmentRequest{IntervalWeeks: 2, AnchorWeek: "bald"}, 0, "", true},
		{"every third week starts in the week of validFrom", assignmentRequest{IntervalWeeks: 3, ValidFrom: "2027-01-06"}, 3, "2027-01-04", false},
		{"every twelfth week", assignmentRequest{IntervalWeeks: 12, ValidFrom: "2027-01-06"}, 12, "2027-01-04", false},
		{"not more than twelve weeks", assignmentRequest{IntervalWeeks: 13}, 0, "", true},
		{"not a negative interval", assignmentRequest{IntervalWeeks: -1}, 0, "", true},
	}
	for _, c := range cases {
		interval, anchor, problem := c.req.rhythm()
		got := ""
		if !anchor.IsZero() {
			got = anchor.Format("2006-01-02")
		}
		if (problem != "") != c.problem || (problem == "" && (interval != c.interval || got != c.anchor)) {
			t.Errorf("%s: rhythm() = %d, %q, %q; want %d, %q, problem=%v", c.name, interval, got, problem, c.interval, c.anchor, c.problem)
		}
	}
}

func TestSeriesShareWeeks(t *testing.T) {
	cases := []struct {
		name      string
		intervalA int
		anchorA   string
		intervalB int
		anchorB   string
		want      bool
	}{
		{"two weekly series", 1, "", 1, "", true},
		{"weekly and 14-day", 1, "", 2, "2027-01-04", true},
		{"14-day and weekly", 2, "2027-01-04", 1, "", true},
		{"same anchor week", 2, "2027-01-04", 2, "2027-01-04", true},
		{"alternating weeks", 2, "2027-01-04", 2, "2027-01-11", false},
		{"two weeks apart", 2, "2027-01-04", 2, "2027-01-18", true},
		{"alternating across the turn of the year", 2, "2026-12-21", 2, "2027-01-04", true},
		{"alternating from week 53 into the new year", 2, "2026-12-28", 2, "2027-01-04", false},
		{"later anchor first", 2, "2027-01-11", 2, "2027-01-04", false},
	}
	for _, c := range cases {
		var a, b time.Time
		if c.anchorA != "" {
			a = monday(c.anchorA)
		}
		if c.anchorB != "" {
			b = monday(c.anchorB)
		}
		if got := seriesShareWeeks(c.intervalA, a, c.intervalB, b); got != c.want {
			t.Errorf("%s: seriesShareWeeks = %v, want %v", c.name, got, c.want)
		}
	}
}
