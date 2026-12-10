package api

import "testing"

// The values are synthetic; the IBANs are the examples of the ISO 13616 registry
// and the tax id is the example of the Bundeszentralamt für Steuern.
func TestPersonnelFieldChecks(t *testing.T) {
	for _, tc := range []struct {
		name  string
		check func(string) bool
		good  []string
		bad   []string
	}{
		{"social security number", validSocialSecurityNumber,
			[]string{"12010190A123", "65 170839 J 008", "12010190a123"},
			[]string{"", "1201019A123", "12010190A12", "12010190AA23", "120101900123", "12010190A1234"}},
		{"tax id", validTaxID,
			[]string{"86095742719", "86 095 742 719", "47036892816", "65929970489"},
			[]string{"", "8609574271", "860957427190", "86095742718", "06095742719", "8609574271X", "86095742710"}},
		{"IBAN", validIBAN,
			[]string{"DE89370400440532013000", "DE89 3704 0044 0532 0130 00", "DE02120300000000202051"},
			[]string{"", "DE89370400440532013001", "DE8937040044053201300", "XX89370400440532013000", "DE12"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, v := range tc.good {
				if !tc.check(v) {
					t.Errorf("%q was refused", v)
				}
			}
			for _, v := range tc.bad {
				if tc.check(v) {
					t.Errorf("%q was accepted", v)
				}
			}
		})
	}
}

func TestDisabilityDegree(t *testing.T) {
	for degree, want := range map[int]bool{0: false, 10: false, 20: true, 30: true, 45: false, 50: true, 100: true, 110: false} {
		if got := validDisabilityDegree(degree); got != want {
			t.Errorf("%d: %v, want %v", degree, got, want)
		}
	}
}

func TestGroupIBAN(t *testing.T) {
	if got := groupIBAN("DE89370400440532013000"); got != "DE89 3704 0044 0532 0130 00" {
		t.Errorf("got %q", got)
	}
}
