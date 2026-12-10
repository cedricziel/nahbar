package postcode

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestLookupUniquePostcode(t *testing.T) {
	if got := Lookup("40210"); !slices.Equal(got, []string{"Düsseldorf"}) {
		t.Fatalf("Lookup(40210) = %v, want exactly Düsseldorf", got)
	}
}

func TestLookupSeveralPlaces(t *testing.T) {
	got := Lookup("01945")
	if len(got) < 2 {
		t.Fatalf("Lookup(01945) = %v, want several places", got)
	}
	for _, place := range []string{"Guteborn", "Tettau"} {
		if !slices.Contains(got, place) {
			t.Errorf("Lookup(01945) = %v, missing %s", got, place)
		}
	}
	if !slices.IsSorted(got) {
		t.Errorf("Lookup(01945) = %v, want alphabetical order", got)
	}
}

func TestLookupUnknownPostcode(t *testing.T) {
	if got := Lookup("00000"); len(got) != 0 {
		t.Fatalf("Lookup(00000) = %v, want no place", got)
	}
}

func TestLookupIsAnswerableForEveryNamedCode(t *testing.T) {
	// The embedded list must hold the thousands of codes of the whole country,
	// not a sample; a handful of known ones from the four corners spot a short file.
	for plz, place := range map[string]string{
		"10115": "Berlin", "20095": "Hamburg", "80331": "München", "50667": "Köln", "01067": "Dresden",
	} {
		if got := Lookup(plz); !slices.Contains(got, place) {
			t.Errorf("Lookup(%s) = %v, want %s among the places", plz, got, place)
		}
	}
	if n := Count(); n < 8000 {
		t.Errorf("list holds %d postal codes, want at least 8000", n)
	}
}

func TestValid(t *testing.T) {
	for plz, want := range map[string]bool{
		"40210": true, "00000": true, "4021A": false, "4021": false, "402100": false, "": false, " 40210": false, "٤٠٢١٠": false,
	} {
		if got := Valid(plz); got != want {
			t.Errorf("Valid(%q) = %v, want %v", plz, got, want)
		}
	}
}

func TestListNamesItsSource(t *testing.T) {
	if !strings.Contains(Source(), "GeoNames") {
		t.Errorf("Source() = %q, want it to name GeoNames", Source())
	}
}

func TestListHoldsPlacesOnly(t *testing.T) {
	// The source also lists companies and authorities that own a postal code.
	// None of them is a place a client lives in.
	institution := regexp.MustCompile(`GmbH|\bAG\b|\bKG\b|e\.V\.|Versicherung|Finanzamt|Deutsche Post|Universität|Agentur für Arbeit`)
	for plz, places := range load().places {
		if len(places) == 0 {
			t.Errorf("%s has no place", plz)
		}
		for _, place := range places {
			if institution.MatchString(place) {
				t.Errorf("%s lists %q, which is no place", plz, place)
			}
		}
	}
}
