package api

import (
	"testing"
	"time"
)

func TestWorkingDays(t *testing.T) {
	d := func(s string) time.Time {
		v, err := time.Parse("2006-01-02", s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	tests := []struct {
		name       string
		start, end string
		want       float64
	}{
		{"plain week", "2027-02-01", "2027-02-07", 5},
		{"weekend only", "2027-02-06", "2027-02-07", 0},
		{"Neujahr 2027 is a Friday", "2027-01-01", "2027-01-03", 0},
		{"Karfreitag and Ostermontag 2027", "2027-03-22", "2027-03-31", 6},
		{"Christi Himmelfahrt 2027", "2027-05-03", "2027-05-07", 4},
		{"Pfingstmontag and Fronleichnam 2028", "2028-06-05", "2028-06-16", 8},
		{"Weihnachten 2028 Mon+Tue", "2028-12-25", "2028-12-29", 3},
		{"Neujahr 2030", "2029-12-31", "2030-01-04", 4},
		{"single day", "2027-02-03", "2027-02-03", 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := workingDays(d(tc.start), d(tc.end)); got != tc.want {
				t.Errorf("workingDays(%s, %s) = %v, want %v", tc.start, tc.end, got, tc.want)
			}
		})
	}
}
