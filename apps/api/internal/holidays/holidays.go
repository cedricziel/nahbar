// Package holidays computes statutory public holidays for any year.
package holidays

import "time"

type holiday struct {
	name string
	// Easter-relative holidays use offset days from Easter Sunday; fixed ones use month/day.
	easterOffset int
	month        time.Month
	day          int
}

var nrwHolidays = []holiday{
	{name: "Neujahr", month: time.January, day: 1},
	{name: "Karfreitag", easterOffset: -2},
	{name: "Ostermontag", easterOffset: 1},
	{name: "Tag der Arbeit", month: time.May, day: 1},
	{name: "Christi Himmelfahrt", easterOffset: 39},
	{name: "Pfingstmontag", easterOffset: 50},
	{name: "Fronleichnam", easterOffset: 60},
	{name: "Tag der Deutschen Einheit", month: time.October, day: 3},
	{name: "Allerheiligen", month: time.November, day: 1},
	{name: "1. Weihnachtstag", month: time.December, day: 25},
	{name: "2. Weihnachtstag", month: time.December, day: 26},
}

// Easter returns Easter Sunday of the Gregorian calendar (anonymous Gregorian algorithm).
func Easter(year int) time.Time {
	a := year % 19
	b := year / 100
	c := year % 100
	d := b / 4
	e := b % 4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i := c / 4
	k := c % 4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	day := (h+l-7*m+114)%31 + 1
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
}

// NRW returns the public holidays of North Rhine-Westphalia in the given year,
// keyed by date (YYYY-MM-DD) with the German holiday name as value.
func NRW(year int) map[string]string {
	easter := Easter(year)
	out := make(map[string]string, len(nrwHolidays))
	for _, h := range nrwHolidays {
		d := time.Date(year, h.month, h.day, 0, 0, 0, 0, time.UTC)
		if h.month == 0 {
			d = easter.AddDate(0, 0, h.easterOffset)
		}
		out[d.Format("2006-01-02")] = h.name
	}
	return out
}

// IsNRW reports whether the calendar day of t is a public holiday in North Rhine-Westphalia.
func IsNRW(t time.Time) bool {
	_, ok := NRW(t.Year())[t.Format("2006-01-02")]
	return ok
}
