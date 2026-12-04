package api

import (
	"math"
	"testing"
	"time"
)

func TestMonthlyTarget(t *testing.T) {
	day := func(s string) time.Time {
		v, err := time.Parse("2006-01-02", s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	feb := day("2027-02-01") // 20 working days
	mar := day("2027-03-01") // 21 working days: Karfreitag and Ostermontag fall in it
	tests := []struct {
		name   string
		weekly float64
		factor float64
		start  string
		exit   string
		month  time.Time
		want   float64
	}{
		{"full-time, full month", 40, 4.33, "2020-01-01", "", feb, 173.2},
		{"part-time, full month", 25, 4.33, "2020-01-01", "", feb, 108.25},
		{"start on the first day", 25, 4.33, "2027-02-01", "", feb, 108.25},
		{"start mid-month is pro-rated by working days", 25, 4.33, "2027-02-15", "", feb, 54.125},
		{"start on a weekend counts from the next Monday", 25, 4.33, "2027-02-27", "", feb, 0},
		{"start on the last working day", 20, 4.33, "2027-02-26", "", feb, 20 * 4.33 / 20},
		{"start after the month yields no target", 25, 4.33, "2027-03-01", "", feb, 0},
		{"holidays do not count as remaining days", 25, 4.33, "2027-03-26", "", mar, 25 * 4.33 * 2 / 21},
		{"configurable factor", 25, 4.0, "2020-01-01", "", feb, 100},
		{"no contractual hours", 0, 4.33, "2020-01-01", "", feb, 0},
		{"exit mid-month is pro-rated up to the exit day", 25, 4.33, "2020-01-01", "2027-02-12", feb, 54.125},
		{"exit on the last day keeps the full month", 25, 4.33, "2020-01-01", "2027-02-28", feb, 108.25},
		{"exit before the month yields no target", 25, 4.33, "2020-01-01", "2027-01-31", feb, 0},
		{"start and exit within the month", 25, 4.33, "2027-02-08", "2027-02-19", feb, 54.125},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var exit *time.Time
			if tc.exit != "" {
				e := day(tc.exit)
				exit = &e
			}
			got := monthlyTarget(tc.weekly, tc.factor, day(tc.start), exit, tc.month)
			if math.Abs(got-tc.want) > 0.001 {
				t.Errorf("monthlyTarget = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestUtilizationStatus(t *testing.T) {
	tests := []struct {
		name           string
		target, actual float64
		wantPercent    float64
		want           string
	}{
		{"60 percent is under-utilized", 100, 60, 60, "unterausgelastet"},
		{"just below the lower threshold", 100, 69.9, 69.9, "unterausgelastet"},
		{"lower threshold is still fine", 100, 70, 70, "ok"},
		{"upper threshold is still fine", 100, 100, 100, "ok"},
		{"105 percent is over-utilized", 100, 105, 105, "ueberausgelastet"},
		{"no target is informational", 0, 12, 0, "informativ"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			percent, status := utilizationStatus(tc.actual, tc.target)
			if percent != tc.wantPercent || status != tc.want {
				t.Errorf("utilizationStatus(%v, %v) = %v, %q; want %v, %q", tc.actual, tc.target, percent, status, tc.wantPercent, tc.want)
			}
		})
	}
}

func TestRoundingKeepsSignsSymmetric(t *testing.T) {
	if got := round1(-8.04); got != -8.0 {
		t.Errorf("round1(-8.04) = %v, want -8", got)
	}
	if got := round1(8.05); got != 8.1 {
		t.Errorf("round1(8.05) = %v, want 8.1", got)
	}
	if got := round2(-54.125); got != -54.13 {
		t.Errorf("round2(-54.125) = %v, want -54.13", got)
	}
}
