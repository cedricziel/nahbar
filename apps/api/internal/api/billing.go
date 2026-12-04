package api

import (
	"regexp"
	"strings"
)

var (
	ibanShape = regexp.MustCompile(`^[A-Z]{2}[0-9]{2}[A-Z0-9]{11,30}$`)
	bicShape  = regexp.MustCompile(`^[A-Z]{4}[A-Z]{2}[A-Z0-9]{2}([A-Z0-9]{3})?$`)
)

const germanIBANLength = 22

// normalizeIBAN drops spaces and upper-cases, the form stored in the database.
func normalizeIBAN(s string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), " ", ""))
}

// validIBAN checks the shape, the German length and the ISO 7064 mod-97 checksum.
func validIBAN(s string) bool {
	iban := normalizeIBAN(s)
	if !ibanShape.MatchString(iban) {
		return false
	}
	if strings.HasPrefix(iban, "DE") && len(iban) != germanIBANLength {
		return false
	}
	rearranged := iban[4:] + iban[:4]
	remainder := 0
	for _, c := range rearranged {
		if c >= 'A' {
			remainder = (remainder*100 + int(c-'A') + 10) % 97
		} else {
			remainder = (remainder*10 + int(c-'0')) % 97
		}
	}
	return remainder == 1
}

func validBIC(s string) bool {
	return bicShape.MatchString(strings.ToUpper(strings.TrimSpace(s)))
}
