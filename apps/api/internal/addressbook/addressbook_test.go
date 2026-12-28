package addressbook

import (
	"math"
	"testing"
)

// Reference points computed with PROJ (EPSG:25832 to EPSG:4326).
func TestFromUTM32MatchesReferencePoints(t *testing.T) {
	for _, tc := range []struct{ east, north, lat, lng float64 }{
		{344500, 5678200, 51.23396087, 6.77259989},
		{280000, 5630000, 50.77996040, 5.87916726},
		{530000, 5750000, 51.89994737, 9.43602540},
		{405000.5, 5760000.25, 51.98254390, 7.61669290},
	} {
		p := fromUTM32(tc.east, tc.north)
		if math.Abs(p.Lat-tc.lat) > 1e-6 || math.Abs(p.Lng-tc.lng) > 1e-6 {
			t.Errorf("fromUTM32(%v, %v) = %v, want %v, %v", tc.east, tc.north, p, tc.lat, tc.lng)
		}
	}
}

func TestStreetKeyTreatsUsualSpellingsAlike(t *testing.T) {
	for _, same := range [][]string{
		{"Kölner Straße", "Kölner Str.", "Koelner Strasse", "kölner-straße", "Kölnerstr."},
		{"Sankt-Anna-Platz", "St. Anna Platz", "St.-Anna-Platz"},
		{"Dr.-Muster-Weg", "Dr. Muster Weg"},
	} {
		for _, spelling := range same[1:] {
			if got, want := streetKey(spelling), streetKey(same[0]); got != want {
				t.Errorf("streetKey(%q) = %q, want %q as for %q", spelling, got, want, same[0])
			}
		}
	}
	if streetKey("Musterweg") == streetKey("Musterstraße") {
		t.Error("Weg and Straße must stay different streets")
	}
}

func TestPlaceKeyIgnoresAdditions(t *testing.T) {
	for written, register := range map[string]string{
		"Emmerich": "Emmerich am Rhein", "Mülheim": "Mülheim an der Ruhr", "Mülheim a.d. Ruhr": "Mülheim an der Ruhr",
		"Halle": "Halle (Westf.)", "Fröndenberg": "Fröndenberg/Ruhr", "Monheim a. Rhein": "Monheim am Rhein",
	} {
		if placeKey(written) != placeKey(register) {
			t.Errorf("placeKey(%q) = %q, but %q for %q", written, placeKey(written), placeKey(register), register)
		}
	}
	if placeKey("Neunkirchen") == placeKey("Neunkirchen-Seelscheid") {
		t.Error("two municipalities share a key")
	}
}

func TestSplitHouse(t *testing.T) {
	for line, want := range map[string][2]string{
		"Musterstr. 12":             {"Musterstr.", "12"},
		"Musterstr. 12a":            {"Musterstr.", "12a"},
		"Musterstr. 12 A":           {"Musterstr.", "12a"},
		"Musterstr. 012":            {"Musterstr.", "12"},
		"Musterstr. 12-14":          {"Musterstr.", "12"},
		"Musterstr. 12 – 14":        {"Musterstr.", "12"},
		"Musterstr. 12, 2. OG":      {"Musterstr.", "12"},
		"Musterstr. 12a // Whg. 3":  {"Musterstr.", "12a"},
		"Straße des 17. Juni 5":     {"Straße des 17. Juni", "5"},
		"Platz 1816 3b":             {"Platz 1816", "3b"},
		"Musterstr.12":              {"Musterstr.", "12"},
		"Weg 3 (Hinterhaus rechts)": {"Weg", "3"},
	} {
		street, house, ok := splitHouse(line)
		if !ok || street != want[0] || house != want[1] {
			t.Errorf("splitHouse(%q) = %q, %q, %v, want %q, %q", line, street, house, ok, want[0], want[1])
		}
	}
	for _, line := range []string{"", "Musterstraße", "12", "Musterstr. 12 Hof hinten"} {
		if street, house, ok := splitHouse(line); ok {
			t.Errorf("splitHouse(%q) = %q, %q, want no house number", line, street, house)
		}
	}
}

func TestParseLine(t *testing.T) {
	for line, want := range map[string]Address{
		"Musterstr. 1, 40210 Düsseldorf": {"Musterstr. 1", "40210", "Düsseldorf"},
		"Musterstr. 1 40210 Düsseldorf":  {"Musterstr. 1", "40210", "Düsseldorf"},
		"Musterstr. 1, Düsseldorf":       {"Musterstr. 1", "", "Düsseldorf"},
		"Musterstr. 1":                   {"Musterstr. 1", "", ""},
		"":                               {},
	} {
		if got := ParseLine(line); got != want {
			t.Errorf("ParseLine(%q) = %+v, want %+v", line, got, want)
		}
	}
}
