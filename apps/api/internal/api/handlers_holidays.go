package api

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"matthias/api/internal/holidays"
)

type holidayItem struct {
	Date string `json:"date"`
	Name string `json:"name"`
}

// listHolidays serves the NRW public holidays of a year so clients mark them
// without carrying their own copy of the Easter algorithm.
func (s *Server) listHolidays(w http.ResponseWriter, r *http.Request) {
	if !can(claimsFrom(r.Context()), "feiertage.lesen") {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	year := time.Now().Year()
	if v := strings.TrimSpace(r.URL.Query().Get("year")); v != "" {
		parsed, err := strconv.Atoi(v)
		if err != nil || parsed < 2000 || parsed > 2200 {
			fail(w, http.StatusBadRequest, "year must be a four-digit year")
			return
		}
		year = parsed
	}
	items := make([]holidayItem, 0, 11)
	for date, name := range holidays.NRW(year) {
		items = append(items, holidayItem{Date: date, Name: name})
	}
	slices.SortFunc(items, func(a, b holidayItem) int { return strings.Compare(a.Date, b.Date) })
	writeJSON(w, http.StatusOK, map[string]any{"year": year, "items": items})
}
