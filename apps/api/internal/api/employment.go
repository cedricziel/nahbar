package api

import (
	"net/http"
)

// defaultFullTimeHours is what a tenant that never set its own full-time hours uses.
const defaultFullTimeHours = 39.5

const (
	minFullTimeHours = 10.0
	maxFullTimeHours = 48.0
	bothFlagsMessage = "Eine Kraft ist entweder ehrenamtlich oder im Minijob tätig"
)

// deriveEmployment sets EmploymentType from the flags "honorary" and "minijob"
// and the weekly hours. Without either flag a client that still sends
// employmentType keeps working: honorary and minijob set their flag, full_time and
// part_time count as "neither" and follow the hours. Both flags at once is
// refused under the field "employment".
func (req *employeeRequest) deriveEmployment(fullTimeHours float64) fieldErrors {
	errs := fieldErrors{}
	var honorary, minijob bool
	if req.Honorary != nil || req.Minijob != nil {
		honorary, minijob = req.Honorary != nil && *req.Honorary, req.Minijob != nil && *req.Minijob
	} else {
		switch req.EmploymentType {
		case "honorary":
			honorary = true
		case "minijob":
			minijob = true
		case "full_time", "part_time", "":
		default:
			// Left as sent: validateEmployee reports the unknown value.
			return errs
		}
	}
	switch {
	case honorary && minijob:
		errs.add("employment", "both_flags")
	case honorary:
		req.EmploymentType = "honorary"
	case minijob:
		req.EmploymentType = "minijob"
	case req.WeeklyHours >= fullTimeHours:
		req.EmploymentType = "full_time"
	default:
		req.EmploymentType = "part_time"
	}
	req.Honorary, req.Minijob = nil, nil
	return errs
}

// check derives the employment type and validates the request; every refusal is returned.
func (req *employeeRequest) check(fullTimeHours float64) fieldErrors {
	errs := req.deriveEmployment(fullTimeHours)
	for field, code := range validateEmployee(*req) {
		errs.add(field, code)
	}
	return errs
}

// failEmployeeValidation answers 422 like failValidation and adds the German
// text for a refusal the form must explain.
func failEmployeeValidation(w http.ResponseWriter, errs fieldErrors) {
	body := map[string]any{"error": "validation failed", "fields": errs}
	if errs["employment"] == "both_flags" {
		body["message"] = bothFlagsMessage
	}
	if errs["maxWeeklyHours"] == "below_weekly_hours" {
		body["message"] = maxBelowWeeklyHoursMessage
	}
	writeJSON(w, http.StatusUnprocessableEntity, body)
}

// fullTimeHours is the tenant's full-time weekly hours.
func (s *Server) fullTimeHours(r *http.Request) (float64, error) {
	var hours float64
	err := s.q(r).QueryRow(r.Context(), `SELECT full_time_weekly_hours::float8 FROM tenants WHERE id=$1`,
		claimsFrom(r.Context()).TenantID).Scan(&hours)
	return hours, err
}

type fullTimeHoursRequest struct {
	FullTimeWeeklyHours float64 `json:"fullTimeWeeklyHours"`
}

// setFullTimeHours changes the full-time weekly hours of the tenant. Existing
// employees are re-classified when they are next saved, not now.
func (s *Server) setFullTimeHours(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req fullTimeHoursRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if req.FullTimeWeeklyHours < minFullTimeHours || req.FullTimeWeeklyHours > maxFullTimeHours {
		writeGerman(w, http.StatusUnprocessableEntity, map[string]any{
			"error":  "Vollzeit liegt zwischen 10 und 48 Wochenstunden",
			"fields": fieldErrors{"fullTimeWeeklyHours": "out_of_range"},
		})
		return
	}
	before, err := s.loadTenant(r, c.TenantID)
	if err != nil {
		fail(w, http.StatusNotFound, "tenant not found")
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `UPDATE tenants SET full_time_weekly_hours=$1 WHERE id=$2`,
		req.FullTimeWeeklyHours, c.TenantID); err != nil {
		fail(w, http.StatusInternalServerError, "could not save the full-time hours")
		return
	}
	s.audit(r, "update", "full_time_hours", c.TenantID,
		fullTimeHoursRequest{before.FullTimeWeeklyHours}, req)
	after, err := s.loadTenant(r, c.TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not reload tenant")
		return
	}
	writeJSON(w, http.StatusOK, after)
}
