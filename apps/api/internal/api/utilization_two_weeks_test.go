package api

import (
	"testing"
	"time"
)

func TestWeekPairStart(t *testing.T) {
	tests := []struct {
		name  string
		date  string
		wantA string
		wantB string
	}{
		{"Monday of an odd week", "2027-01-04", "2027-01-04", "2027-01-11"},
		{"Wednesday of an even week points back to the odd week", "2027-01-13", "2027-01-04", "2027-01-11"},
		{"Sunday of an odd week", "2027-01-10", "2027-01-04", "2027-01-11"},
		{"week 53 pairs with the following week 1", "2026-12-28", "2026-12-28", "2027-01-04"},
		{"1 January 2027 still belongs to week 53", "2027-01-01", "2026-12-28", "2027-01-04"},
		{"week 52 is the B week of week 51", "2026-12-21", "2026-12-14", "2026-12-21"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, b := weekPair(testDay(t, tc.date))
			if got := a.Format(dayLayout); got != tc.wantA {
				t.Errorf("week A starts %s, want %s", got, tc.wantA)
			}
			if got := b.Format(dayLayout); got != tc.wantB {
				t.Errorf("week B starts %s, want %s", got, tc.wantB)
			}
		})
	}
}

func testDay(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.ParseInLocation(dayLayout, s, time.Local)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// Story: zwei-wochen-planer: Urlaub mindert das Soll einer Woche
func TestWeeklyTarget(t *testing.T) {
	monday := testDay(t, "2027-01-11")
	absent := func(from, to string) []period { return []period{{testDay(t, from), testDay(t, to)}} }
	tests := []struct {
		name   string
		weekly float64
		start  string
		exit   string
		absent []period
		week   time.Time
		want   float64
	}{
		{"a full week is the contractual hours", 20, "2020-01-01", "", nil, monday, 20},
		{"vacation over the whole week leaves no target", 20, "2020-01-01", "", absent("2027-01-11", "2027-01-15"), monday, 0},
		{"two vacation days take two fifths", 20, "2020-01-01", "", absent("2027-01-12", "2027-01-13"), monday, 12},
		{"vacation at the weekend changes nothing", 20, "2020-01-01", "", absent("2027-01-16", "2027-01-17"), monday, 20},
		{"vacation in the other week changes nothing", 20, "2020-01-01", "", absent("2027-01-04", "2027-01-08"), monday, 20},
		{"start on Wednesday leaves three fifths", 20, "2027-01-13", "", nil, monday, 12},
		{"start after the week leaves nothing", 20, "2027-01-18", "", nil, monday, 0},
		{"exit on Tuesday leaves two fifths", 20, "2020-01-01", "2027-01-12", nil, monday, 8},
		{"exit before the week leaves nothing", 20, "2020-01-01", "2027-01-08", nil, monday, 0},
		{"no contractual hours", 0, "2020-01-01", "", nil, monday, 0},
		{"a holiday does not reduce the week", 20, "2020-01-01", "", nil, testDay(t, "2026-12-21"), 20},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var exit *time.Time
			if tc.exit != "" {
				e := testDay(t, tc.exit)
				exit = &e
			}
			if got := weeklyTarget(tc.weekly, testDay(t, tc.start), exit, tc.absent, tc.week); got != tc.want {
				t.Errorf("weeklyTarget = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestUnevenThreshold(t *testing.T) {
	for _, tc := range []struct {
		diff float64
		want bool
	}{{0, false}, {2, false}, {-2, false}, {2.1, true}, {-2.1, true}, {3, true}} {
		if got := isUneven(tc.diff); got != tc.want {
			t.Errorf("isUneven(%v) = %v, want %v", tc.diff, got, tc.want)
		}
	}
}
