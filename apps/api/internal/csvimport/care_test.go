package csvimport

import "testing"

func TestCareRhythm(t *testing.T) {
	for _, tc := range []struct {
		text          string
		visits, weeks int
	}{
		{"wöchentlich", 1, 1},
		{"wöchentlich 1x", 1, 1},
		{"1x wöchentlich", 1, 1},
		{"einmal wöchentlich", 1, 1},
		{"Einmal Wöchentlich", 1, 1},
		{"wöchentlich 2x", 2, 1},
		{"2x wöchentlich", 2, 1},
		{"2x pro Woche", 2, 1},
		{"zweimal wöchentlich", 2, 1},
		{"dreimal wöchentlich", 3, 1},
		{"wöchentlich 7x", 7, 1},
		{"7 x wöchentlich", 7, 1},
		{"  wöchentlich   3X ", 3, 1},
		{"3x/Woche", 3, 1},
		{"14-tägig", 1, 2},
		{"14tägig", 1, 2},
		{"14 tägig", 1, 2},
		{"Vierzehntägig", 1, 2},
		{"alle 14 Tage", 1, 2},
		{"alle zwei Wochen", 1, 2},
		{"alle 2 Wochen", 1, 2},
		{"zweiwöchentlich", 1, 2},
		{"2-wöchentlich", 1, 2},
		{"1x 14-tägig", 1, 2},
		{"einmal alle 14 Tage", 1, 2},
	} {
		visits, weeks, err := CareRhythm(tc.text)
		if err != nil || visits != tc.visits || weeks != tc.weeks {
			t.Errorf("CareRhythm(%q) = %d, %d, %v, want %d, %d", tc.text, visits, weeks, err, tc.visits, tc.weeks)
		}
	}
}

func TestCareRhythmRefusesUnknownText(t *testing.T) {
	for _, text := range []string{"monatlich", "alle 3 Wochen", "wöchentlich 0x", "wöchentlich 8x", "14-tägig 2x", "2x 14-tägig", "täglich", "oft", "2", "x"} {
		if visits, weeks, err := CareRhythm(text); err == nil {
			t.Errorf("CareRhythm(%q) = %d, %d, want an error", text, visits, weeks)
		}
	}
}

func TestCareMinutes(t *testing.T) {
	for text, want := range map[string]int{
		"90": 90, " 120 ": 120, "90 Min.": 90, "90 min": 90, "90 Minuten": 90, "90Min": 90, "1 Minute": 1, "90,0": 90, "90.0": 90, "5": 5,
	} {
		if got, err := CareMinutes(text); err != nil || got != want {
			t.Errorf("CareMinutes(%q) = %d, %v, want %d", text, got, err, want)
		}
	}
	for _, text := range []string{"anderthalb Stunden", "1,5 Std.", "90,5", "-30", "", "Minuten", "9 0"} {
		if got, err := CareMinutes(text); err == nil {
			t.Errorf("CareMinutes(%q) = %d, want an error", text, got)
		}
	}
}
