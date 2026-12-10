package api

import (
	"regexp"
	"strings"
)

// socialSecurityPattern is the shape of a Sozialversicherungsnummer: two digits,
// the birth date as six digits, one capital letter, three digits.
var socialSecurityPattern = regexp.MustCompile(`^\d{2}\d{6}[A-Z]\d{3}$`)

func normalizeSocialSecurityNumber(s string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), " ", ""))
}

func validSocialSecurityNumber(s string) bool {
	return socialSecurityPattern.MatchString(normalizeSocialSecurityNumber(s))
}

func normalizeTaxID(s string) string {
	return strings.ReplaceAll(strings.TrimSpace(s), " ", "")
}

// validTaxID checks the eleven digits of the steuerliche Identifikationsnummer
// and their check digit (ISO 7064, MOD 11,10). The first digit is not 0.
func validTaxID(s string) bool {
	id := normalizeTaxID(s)
	if len(id) != 11 || id[0] == '0' {
		return false
	}
	product := 10
	for _, c := range id[:10] {
		if c < '0' || c > '9' {
			return false
		}
		sum := (int(c-'0') + product) % 10
		if sum == 0 {
			sum = 10
		}
		product = (sum * 2) % 11
	}
	check := 11 - product
	if check == 10 {
		check = 0
	}
	return id[10] >= '0' && id[10] <= '9' && int(id[10]-'0') == check
}

// validDisabilityDegree reports whether degree is a Grad der Behinderung: 20 to
// 100 in steps of ten.
func validDisabilityDegree(degree int) bool {
	return degree >= 20 && degree <= 100 && degree%10 == 0
}

// groupIBAN writes an IBAN in blocks of four, as it is printed.
func groupIBAN(iban string) string {
	var b strings.Builder
	for i, c := range iban {
		if i > 0 && i%4 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(c)
	}
	return b.String()
}
