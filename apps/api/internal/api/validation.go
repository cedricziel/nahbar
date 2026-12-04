package api

import (
	"net/http"
	"regexp"
	"strings"
	"time"
)

// fieldErrors maps a JSON field name to a machine-readable error code
// (required, invalid, out_of_range, duplicate, unknown_reference, inactive).
// The first code recorded for a field wins.
type fieldErrors map[string]string

func (f fieldErrors) add(field, code string) {
	if _, taken := f[field]; !taken {
		f[field] = code
	}
}

func (f fieldErrors) require(field, value string) {
	if strings.TrimSpace(value) == "" {
		f.add(field, "required")
	}
}

func (f fieldErrors) ensure(ok bool, field, code string) {
	if !ok {
		f.add(field, code)
	}
}

func (f fieldErrors) email(field, value string) {
	f.ensure(value == "" || emailPattern.MatchString(value), field, "invalid")
}

func (f fieldErrors) zip(field, value string) {
	f.ensure(value == "" || zipPattern.MatchString(value), field, "invalid")
}

// optionalDate records an error unless value is empty or a YYYY-MM-DD date.
func (f fieldErrors) optionalDate(field, value string) {
	if value == "" {
		return
	}
	if _, err := parseDate(value); err != nil {
		f.add(field, "invalid")
	}
}

func (f fieldErrors) coordinates(latField string, lat float64, lngField string, lng float64) {
	f.ensure(lat >= -90 && lat <= 90, latField, "out_of_range")
	f.ensure(lng >= -180 && lng <= 180, lngField, "out_of_range")
}

var (
	emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	zipPattern   = regexp.MustCompile(`^\d{5}$`)
	ikPattern    = regexp.MustCompile(`^\d{9}$`)
	// Krankenversichertennummer: a letter followed by nine digits.
	insuranceNumberPattern = regexp.MustCompile(`^[A-Z]\d{9}$`)
)

func failValidation(w http.ResponseWriter, fields fieldErrors) {
	writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "validation failed", "fields": fields})
}

func failConflict(w http.ResponseWriter, field, code string) {
	writeJSON(w, http.StatusConflict, map[string]any{"error": field + " already exists", "fields": fieldErrors{field: code}})
}

const dayLayout = "2006-01-02"

func today() string { return truncateDay(time.Now()).Format(dayLayout) }

// isFutureDay compares calendar dates; parseDate yields UTC midnight, which
// differs from local midnight outside UTC.
func isFutureDay(day time.Time) bool {
	return day.Format(dayLayout) > today()
}
