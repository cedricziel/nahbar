package api

import (
	"strconv"
	"strings"
	"testing"
)

func TestNormalizeIBAN(t *testing.T) {
	for in, want := range map[string]string{
		"DE89 3704 0044 0532 0130 00": "DE89370400440532013000",
		" de89370400440532013000 ":    "DE89370400440532013000",
		"":                            "",
	} {
		if got := normalizeIBAN(in); got != want {
			t.Errorf("normalizeIBAN(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestValidIBAN(t *testing.T) {
	valid := []string{
		"DE89370400440532013000",
		"DE02120300000000202051",
		"DE89 3704 0044 0532 0130 00",
		"de89370400440532013000",
		"GB82WEST12345698765432",
		"AT611904300234573201",
	}
	for _, iban := range valid {
		if !validIBAN(iban) {
			t.Errorf("validIBAN(%q) = false, want true", iban)
		}
	}
	invalid := map[string]string{
		"checksum off by one":    "DE89370400440532013001",
		"transposed digits":      "DE89370400440532010300",
		"German IBAN too short":  "DE8937040044053201300",
		"German IBAN too long":   "DE893704004405320130000",
		"unknown characters":     "DE89-3704-0044-0532-0130-00",
		"country code only":      "DE",
		"missing check digits":   "DEAA370400440532013000",
		"empty":                  "",
		"letters in German BBAN": "DE89370400440532O13000",
	}
	for name, iban := range invalid {
		if validIBAN(iban) {
			t.Errorf("%s: validIBAN(%q) = true, want false", name, iban)
		}
	}
}

func TestValidBIC(t *testing.T) {
	for _, bic := range []string{"COBADEFFXXX", "COBADEFF", "GENODEM1GLS", "cobadeffxxx"} {
		if !validBIC(bic) {
			t.Errorf("validBIC(%q) = false, want true", bic)
		}
	}
	for _, bic := range []string{"", "COBADEF", "COBADEFFXX", "COBADEFFXXXX", "1OBADEFF", "COBA1EFF", "COBADEFF-XX"} {
		if validBIC(bic) {
			t.Errorf("validBIC(%q) = true, want false", bic)
		}
	}
}

func TestBilledMinutesBillsOutagesWithOutageMinutes(t *testing.T) {
	if !strings.Contains(billedMinutes, "THEN "+strconv.Itoa(outageMinutes)+" WHEN") {
		t.Fatalf("billedMinutes does not bill an outage with %d minutes:\n%s", outageMinutes, billedMinutes)
	}
}
