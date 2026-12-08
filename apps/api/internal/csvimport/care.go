package csvimport

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// careCounts are the German number words people write before "mal".
var careCounts = map[string]int{
	"ein": 1, "einmal": 1, "zweimal": 2, "dreimal": 3, "viermal": 4,
	"fünfmal": 5, "fuenfmal": 5, "sechsmal": 6, "siebenmal": 7,
}

const (
	weekly    = `(?:wöchentlich|woechentlich)`
	fortnight = `(?:14[ -]?tägig|14[ -]?taegig|14[ -]?täglich|vierzehntägig|vierzehntaegig|alle (?:14|2|zwei|vierzehn) (?:tage|wochen)|` +
		`zweiwöchentlich|zweiwoechentlich|2[ -]?wöchentlich|2[ -]?woechentlich)`
)

var (
	// "wöchentlich", "wöchentlich 2x", "2x wöchentlich", "2x pro Woche", "zweimal wöchentlich".
	weeklyBare    = regexp.MustCompile(`^` + weekly + `$`)
	weeklyAfter   = regexp.MustCompile(`^` + weekly + ` (\d+) ?(?:x|mal)$`)
	weeklyBefore  = regexp.MustCompile(`^(\d+) ?(?:x|mal|-mal) ` + weekly + `$`)
	weeklyPerWeek = regexp.MustCompile(`^(\d+) ?x ?(?:pro|je|/) ?woche$`)
	weeklyWord    = regexp.MustCompile(`^([a-zäöü]+mal|ein) ` + weekly + `$`)
	everyOther    = regexp.MustCompile(`^(?:(?:1 ?x|einmal) )?` + fortnight + `$`)
	minutesText   = regexp.MustCompile(`^(\d+)(?:[.,]0+)? ?(?:min\.?|minuten?)?$`)
	spaces        = regexp.MustCompile(`\s+`)
)

// CareRhythm reads the visit rhythm of a client list: weekly with one to
// seven visits, or one visit every second week. It returns the visits per
// interval and the interval in weeks, matching the care demand of a client.
// Case and extra spaces do not matter; any other text is an error.
func CareRhythm(value string) (visits, intervalWeeks int, err error) {
	text := strings.ToLower(spaces.ReplaceAllString(strings.TrimSpace(value), " "))
	unknown := fmt.Errorf("Unbekannter Besuchsrhythmus „%s“", strings.TrimSpace(value))
	if everyOther.MatchString(text) {
		return 1, 2, nil
	}
	if weeklyBare.MatchString(text) {
		return 1, 1, nil
	}
	for _, pattern := range []*regexp.Regexp{weeklyAfter, weeklyBefore, weeklyPerWeek, weeklyWord} {
		match := pattern.FindStringSubmatch(text)
		if match == nil {
			continue
		}
		count, ok := careCounts[match[1]]
		if !ok {
			var convErr error
			if count, convErr = strconv.Atoi(match[1]); convErr != nil {
				return 0, 0, unknown
			}
		}
		if count < 1 || count > 7 {
			return 0, 0, unknown
		}
		return count, 1, nil
	}
	return 0, 0, unknown
}

// CareMinutes reads the duration of a visit as whole minutes, with or without
// the suffix "Min." or "Minuten". The range is the caller's to check.
func CareMinutes(value string) (int, error) {
	text := strings.ToLower(strings.TrimSpace(value))
	match := minutesText.FindStringSubmatch(text)
	if match == nil {
		return 0, fmt.Errorf("Die Dauer je Besuch muss eine ganze Zahl in Minuten sein")
	}
	return strconv.Atoi(match[1])
}
