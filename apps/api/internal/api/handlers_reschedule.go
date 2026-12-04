package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type rescheduleRequest struct {
	Date       string `json:"date"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
	EmployeeID string `json:"employeeId"`
}

// rescheduleVisit moves one planned visit to another day, time or employee
// within the week its series planned it for; the series stays as it is. It
// applies the conflict rules of a substitution (hard: overlap, approved
// absence; soft: open absence request, qualification, weekly hours) and flags
// a published visit as changed so the next publish re-announces it.
func (s *Server) rescheduleVisit(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	var req rescheduleRequest
	if !mustUUID(id) || decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	day, err := parseDate(req.Date)
	start, errStart := localClock(req.Date, req.StartTime)
	end, errEnd := localClock(req.Date, req.EndTime)
	if err != nil || errStart != nil || errEnd != nil || !end.After(start) {
		fail(w, http.StatusBadRequest, "date, startTime and endTime must be valid and the end after the start")
		return
	}

	var (
		currentID, status, team, currentQuals string
		occurrence                            time.Time
	)
	err = s.q(r).QueryRow(r.Context(), `
		SELECT v.employee_id::text, v.status, e.team, e.qualifications::text,
		       COALESCE(v.rescheduled_from, v.planned_start::date)
		FROM visits v JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND v.id=$2 FOR UPDATE OF v`, c.TenantID, id).
		Scan(&currentID, &status, &team, &currentQuals, &occurrence)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusNotFound, "visit not found")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load visit")
		return
	}
	if !canManageTeam(c, team) {
		fail(w, http.StatusForbidden, "visit belongs to another team")
		return
	}
	if status != "planned" {
		fail(w, http.StatusConflict, "only planned visits can be rescheduled")
		return
	}
	if !mondayOf(day).Equal(mondayOf(occurrence)) {
		fail(w, http.StatusBadRequest, "a visit can only move within the week of its series")
		return
	}

	target, targetQuals := currentID, currentQuals
	if req.EmployeeID != "" && req.EmployeeID != currentID {
		if !mustUUID(req.EmployeeID) {
			fail(w, http.StatusNotFound, "employee not found")
			return
		}
		var active bool
		var targetTeam string
		err := s.q(r).QueryRow(r.Context(),
			`SELECT active, team, qualifications::text FROM employees WHERE tenant_id=$1 AND id=$2`,
			c.TenantID, req.EmployeeID).Scan(&active, &targetTeam, &targetQuals)
		if errors.Is(err, pgx.ErrNoRows) {
			fail(w, http.StatusNotFound, "employee not found")
			return
		}
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not load employee")
			return
		}
		if !canManageTeam(c, targetTeam) {
			fail(w, http.StatusForbidden, "employee belongs to another team")
			return
		}
		if !active {
			fail(w, http.StatusConflict, "Mitarbeiter ist nicht aktiv")
			return
		}
		target = req.EmployeeID
	}

	// Serialise moves onto one employee so two of them cannot both pass the
	// overlap check for the same time.
	if _, err := s.q(r).Exec(r.Context(), `SELECT 1 FROM employees WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, c.TenantID, target); err != nil {
		fail(w, http.StatusInternalServerError, "could not lock employee")
		return
	}
	conflicts, warnings, err := s.visitMoveConflicts(r, employeeWho, target, id, start, end, day, currentQuals, targetQuals)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not check conflicts")
		return
	}
	if len(conflicts) > 0 {
		writeConflict(w, conflicts, warnings)
		return
	}

	if _, err := s.q(r).Exec(r.Context(), `
		UPDATE visits SET planned_start=$1, planned_end=$2, employee_id=$3,
		       rescheduled_from=COALESCE(rescheduled_from, planned_start::date),
		       original_employee_id=NULLIF(COALESCE(original_employee_id, employee_id), $3::uuid),
		       changed=(published_at IS NOT NULL)
		WHERE tenant_id=$4 AND id=$5`, start, end, target, c.TenantID, id); err != nil {
		fail(w, http.StatusInternalServerError, "could not reschedule visit")
		return
	}
	s.audit(r, "reschedule", "visit", id, nil, map[string]any{
		"date": req.Date, "startTime": req.StartTime, "endTime": req.EndTime, "employeeId": target, "warnings": warnings})
	item, err := scanVisit(s.q(r).QueryRow(r.Context(), visitSelect+" WHERE v.tenant_id=$1 AND v.id=$2", c.TenantID, id))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load visit")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"visit": item, "warnings": warnings})
}
