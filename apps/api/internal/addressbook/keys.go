// Package addressbook finds the position of a postal address in a local
// register of the house addresses in North Rhine-Westphalia. No address leaves
// the service: the register is loaded once from open data and searched in the
// own database.
package addressbook

import (
	"regexp"
	"strings"
	"unicode"
)

var fold = strings.NewReplacer("ß", "ss", "ä", "ae", "ö", "oe", "ü", "ue", "é", "e", "è", "e", "à", "a")

// letters folds case and umlauts and drops everything but letters and digits.
func letters(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, fold.Replace(strings.ToLower(s)))
}

// streetKey is equal for the usual spellings of one street:
// "Kölner Str.", "Koelner Strasse" and "Kölner-Straße".
func streetKey(street string) string {
	key := strings.ReplaceAll(letters(street), "strasse", "str")
	if rest, ok := strings.CutPrefix(key, "sankt"); ok {
		key = "st" + rest
	}
	return key
}

var (
	inParentheses = regexp.MustCompile(`\(.*?\)`)
	// The register writes "Emmerich am Rhein" and "Mülheim an der Ruhr".
	riverSuffix = regexp.MustCompile(`(?i)\s+(am|an der|a\.\s?d\.|a\.)\s*\S+$`)
)

// placeKey is equal for the usual spellings of one municipality, with or
// without an addition such as "(Westf.)", "/Ruhr" or "am Rhein".
func placeKey(place string) string {
	place, _, _ = strings.Cut(inParentheses.ReplaceAllString(place, ""), "/")
	return letters(riverSuffix.ReplaceAllString(strings.TrimSpace(place), ""))
}

// A house number, an optional suffix letter and what may follow it without
// changing the house: a range ("12-14") or an addition ("12, 2. OG").
var houseNumber = regexp.MustCompile(`^(.*?\D)\s*(\d{1,4})\s*([a-zA-Z])?\s*(?:[-–/]\s*\d{1,4}\s*[a-zA-Z]?|[,;(/].*)?$`)

// splitHouse separates "Musterstr. 12 a" into the street and "12a".
func splitHouse(line string) (street, house string, ok bool) {
	m := houseNumber.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil || letters(m[1]) == "" {
		return "", "", false
	}
	return strings.TrimSpace(m[1]), houseKey(m[2], m[3]), true
}

func houseKey(number, suffix string) string {
	if number = strings.TrimLeft(number, "0"); number == "" {
		number = "0"
	}
	return number + strings.ToLower(strings.TrimSpace(suffix))
}

var oneLine = regexp.MustCompile(`^(.*?),?\s*\b(\d{5})\s+(.+)$`)

// ParseLine reads an address kept in one line, "Musterstr. 1, 40210 Düsseldorf".
func ParseLine(line string) Address {
	if m := oneLine.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
		return Address{Street: m[1], Zip: m[2], City: m[3]}
	}
	street, city, _ := strings.Cut(line, ",")
	return Address{Street: strings.TrimSpace(street), City: strings.TrimSpace(city)}
}
