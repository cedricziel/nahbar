package api

import "net/http"

type vacationCutoffRequest struct {
	Month int `json:"month"`
	Day   int `json:"day"`
}

// validCutoff reports whether month and day name a day every year has; 29
// February does not.
func validCutoff(month, day int) bool {
	if month < 1 || month > 12 || day < 1 {
		return false
	}
	days := [...]int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	return day <= days[month-1]
}

// setVacationCarryoverCutoff changes the day by which carried-over vacation
// must be taken. Balances are computed on read, so the new day applies to all
// of them at once.
func (s *Server) setVacationCarryoverCutoff(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req vacationCutoffRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if !validCutoff(req.Month, req.Day) {
		writeGerman(w, http.StatusUnprocessableEntity, map[string]any{
			"error":  "Der Stichtag muss ein Tag sein, den es in jedem Jahr gibt",
			"fields": fieldErrors{"vacationCarryoverCutoff": "invalid"},
		})
		return
	}
	before, err := s.loadTenant(r, c.TenantID)
	if err != nil {
		fail(w, http.StatusNotFound, "tenant not found")
		return
	}
	if _, err := s.q(r).Exec(r.Context(),
		`UPDATE tenants SET vacation_carryover_cutoff_month=$1, vacation_carryover_cutoff_day=$2 WHERE id=$3`,
		req.Month, req.Day, c.TenantID); err != nil {
		fail(w, http.StatusInternalServerError, "could not save the cutoff")
		return
	}
	s.audit(r, "update", "vacation_carryover_cutoff", c.TenantID,
		vacationCutoffRequest{before.VacationCarryoverCutoffMonth, before.VacationCarryoverCutoffDay}, req)
	after, err := s.loadTenant(r, c.TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not reload tenant")
		return
	}
	writeJSON(w, http.StatusOK, after)
}
