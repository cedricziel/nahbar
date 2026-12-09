package api

import (
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"
)

// listFilters reads the filters of a list endpoint. A value it cannot use
// marks the query bad, so a typo answers 400 instead of an unfiltered list.
// A filter that is present but empty counts as bad, like any other bad value.
type listFilters struct {
	values  url.Values
	unknown bool
	invalid bool
}

func newListFilters(r *http.Request) *listFilters {
	return &listFilters{values: r.URL.Query()}
}

// only rejects every filter that is not named, for lists that take few.
func (f *listFilters) only(names ...string) {
	for name := range f.values {
		if !slices.Contains(names, name) {
			f.unknown = true
		}
	}
}

// uuid returns the id filter, or "" when it is absent.
func (f *listFilters) uuid(name string) string {
	if !f.values.Has(name) {
		return ""
	}
	v := f.values.Get(name)
	if !uuidPattern.MatchString(v) {
		f.invalid = true
		return ""
	}
	return v
}

// oneOf returns the filter when it is one of allowed, or "" when it is absent.
func (f *listFilters) oneOf(name string, allowed ...string) string {
	if !f.values.Has(name) {
		return ""
	}
	v := f.values.Get(name)
	if !slices.Contains(allowed, v) {
		f.invalid = true
		return ""
	}
	return v
}

// month returns the first day of a JJJJ-MM filter.
func (f *listFilters) month(name string) (time.Time, bool) {
	if !f.values.Has(name) {
		return time.Time{}, false
	}
	start, err := time.Parse("2006-01", f.values.Get(name))
	if err != nil {
		f.invalid = true
		return time.Time{}, false
	}
	return start, true
}

// date returns a JJJJ-MM-TT filter.
func (f *listFilters) date(name string) (time.Time, bool) {
	if !f.values.Has(name) {
		return time.Time{}, false
	}
	day, err := parseDate(f.values.Get(name))
	if err != nil {
		f.invalid = true
		return time.Time{}, false
	}
	return day, true
}

// limit returns the number filter, or fallback when it is absent.
func (f *listFilters) limit(name string, fallback, max int) int {
	if !f.values.Has(name) {
		return fallback
	}
	n, err := strconv.Atoi(f.values.Get(name))
	if err != nil || n < 1 || n > max {
		f.invalid = true
		return fallback
	}
	return n
}

// refused answers 400 when a filter was bad and reports whether it did.
func (f *listFilters) refused(w http.ResponseWriter) bool {
	switch {
	case f.unknown:
		fail(w, http.StatusBadRequest, "unknown filter")
	case f.invalid:
		fail(w, http.StatusBadRequest, "invalid filter value")
	default:
		return false
	}
	return true
}
