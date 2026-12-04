package holidays

import (
	"testing"
	"time"
)

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestEaster(t *testing.T) {
	tests := map[int]time.Time{
		2025: date(2025, time.April, 20),
		2026: date(2026, time.April, 5),
		2027: date(2027, time.March, 28),
		2028: date(2028, time.April, 16),
		2029: date(2029, time.April, 1),
		2030: date(2030, time.April, 21),
		2031: date(2031, time.April, 13),
		2038: date(2038, time.April, 25),
	}
	for year, want := range tests {
		if got := Easter(year); !got.Equal(want) {
			t.Errorf("Easter(%d) = %s, want %s", year, got.Format("2006-01-02"), want.Format("2006-01-02"))
		}
	}
}

func TestNRWHolidaysPerYear(t *testing.T) {
	tests := []struct {
		year int
		want map[string]string
	}{
		{2025, map[string]string{
			"2025-01-01": "Neujahr", "2025-04-18": "Karfreitag", "2025-04-21": "Ostermontag",
			"2025-05-01": "Tag der Arbeit", "2025-05-29": "Christi Himmelfahrt", "2025-06-09": "Pfingstmontag",
			"2025-06-19": "Fronleichnam", "2025-10-03": "Tag der Deutschen Einheit", "2025-11-01": "Allerheiligen",
			"2025-12-25": "1. Weihnachtstag", "2025-12-26": "2. Weihnachtstag",
		}},
		{2026, map[string]string{
			"2026-01-01": "Neujahr", "2026-04-03": "Karfreitag", "2026-04-06": "Ostermontag",
			"2026-05-01": "Tag der Arbeit", "2026-05-14": "Christi Himmelfahrt", "2026-05-25": "Pfingstmontag",
			"2026-06-04": "Fronleichnam", "2026-10-03": "Tag der Deutschen Einheit", "2026-11-01": "Allerheiligen",
			"2026-12-25": "1. Weihnachtstag", "2026-12-26": "2. Weihnachtstag",
		}},
		{2027, map[string]string{
			"2027-01-01": "Neujahr", "2027-03-26": "Karfreitag", "2027-03-29": "Ostermontag",
			"2027-05-01": "Tag der Arbeit", "2027-05-06": "Christi Himmelfahrt", "2027-05-17": "Pfingstmontag",
			"2027-05-27": "Fronleichnam", "2027-10-03": "Tag der Deutschen Einheit", "2027-11-01": "Allerheiligen",
			"2027-12-25": "1. Weihnachtstag", "2027-12-26": "2. Weihnachtstag",
		}},
		{2028, map[string]string{
			"2028-01-01": "Neujahr", "2028-04-14": "Karfreitag", "2028-04-17": "Ostermontag",
			"2028-05-01": "Tag der Arbeit", "2028-05-25": "Christi Himmelfahrt", "2028-06-05": "Pfingstmontag",
			"2028-06-15": "Fronleichnam", "2028-10-03": "Tag der Deutschen Einheit", "2028-11-01": "Allerheiligen",
			"2028-12-25": "1. Weihnachtstag", "2028-12-26": "2. Weihnachtstag",
		}},
		{2029, map[string]string{
			"2029-01-01": "Neujahr", "2029-03-30": "Karfreitag", "2029-04-02": "Ostermontag",
			"2029-05-01": "Tag der Arbeit", "2029-05-10": "Christi Himmelfahrt", "2029-05-21": "Pfingstmontag",
			"2029-05-31": "Fronleichnam", "2029-10-03": "Tag der Deutschen Einheit", "2029-11-01": "Allerheiligen",
			"2029-12-25": "1. Weihnachtstag", "2029-12-26": "2. Weihnachtstag",
		}},
		{2030, map[string]string{
			"2030-01-01": "Neujahr", "2030-04-19": "Karfreitag", "2030-04-22": "Ostermontag",
			"2030-05-01": "Tag der Arbeit", "2030-05-30": "Christi Himmelfahrt", "2030-06-10": "Pfingstmontag",
			"2030-06-20": "Fronleichnam", "2030-10-03": "Tag der Deutschen Einheit", "2030-11-01": "Allerheiligen",
			"2030-12-25": "1. Weihnachtstag", "2030-12-26": "2. Weihnachtstag",
		}},
	}
	for _, tc := range tests {
		got := NRW(tc.year)
		if len(got) != len(tc.want) {
			t.Errorf("NRW(%d) has %d holidays, want %d", tc.year, len(got), len(tc.want))
		}
		for day, name := range tc.want {
			if got[day] != name {
				t.Errorf("NRW(%d)[%s] = %q, want %q", tc.year, day, got[day], name)
			}
		}
	}
}

func TestIsNRW(t *testing.T) {
	tests := []struct {
		day  time.Time
		want bool
	}{
		{date(2027, time.January, 1), true},
		{date(2027, time.March, 26), true},     // Karfreitag
		{date(2027, time.May, 27), true},       // Fronleichnam
		{date(2027, time.December, 24), false}, // Heiligabend is no public holiday
		{date(2027, time.December, 31), false},
		{date(2027, time.January, 6), false},  // Heilige Drei Könige: not in NRW
		{date(2027, time.October, 31), false}, // Reformationstag: not in NRW
		{date(2027, time.April, 2), false},
		{time.Date(2027, time.May, 17, 15, 30, 0, 0, time.UTC), true}, // time of day is ignored
	}
	for _, tc := range tests {
		if got := IsNRW(tc.day); got != tc.want {
			t.Errorf("IsNRW(%s) = %v, want %v", tc.day.Format("2006-01-02"), got, tc.want)
		}
	}
}
