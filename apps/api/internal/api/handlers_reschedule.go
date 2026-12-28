package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type rescheduleRequest struct {
	Date              string `json:"date"`
	StartTime         string `json:"startTime"`
	EndTime           string `json:"endTime"`
	EmployeeID        string `json:"employeeId"`
	LockedMonthReason string `json:"lockedMonthReason"`
}

func (s *Server) rescheduleVisit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req rescheduleRequest
	if !mustUUID(id) || decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	result, refusal := s.env(r).rescheduleVisit(id, req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// rescheduleVisit moves one planned visit to another day, time or employee
// within the week its series planned it for; the series stays as it is. It
// applies the conflict rules of a substitution (hard: overlap, approved
// absence; soft: open absence request, qualification, weekly hours) and flags
// a published visit as changed so the next publish re-announces it; the
// carers of a published visit get a notice at once.
func (e actionEnv) rescheduleVisit(id string, req rescheduleRequest) (visitMoveResult, *actionError) {
	c := e.Claims
	if !mustUUID(id) {
		return visitMoveResult{}, refuse(http.StatusBadRequest, "invalid payload")
	}
	day, err := parseDate(req.Date)
	start, errStart := localClock(req.Date, req.StartTime)
	end, errEnd := localClock(req.Date, req.EndTime)
	if err != nil || errStart != nil || errEnd != nil || !end.After(start) {
		return visitMoveResult{}, refuse(http.StatusBadRequest, "date, startTime and endTime must be valid and the end after the start")
	}

	var (
		currentID, clientID, clientName, status, team, currentQuals string
		occurrence, plannedStart, plannedEnd                        time.Time
		published, wasUnplanned                                     bool
	)
	err = e.Q.QueryRow(e.Ctx, `
		SELECT v.employee_id::text, v.client_id::text, cl.first_name || ' ' || cl.last_name, v.status, e.team,
		       e.qualifications::text, COALESCE(v.rescheduled_from, v.planned_start::date), v.planned_start,
		       v.planned_end, v.published_at IS NOT NULL, v.replan_reason IS NOT NULL
		FROM visits v JOIN employees e ON e.id=v.employee_id JOIN clients cl ON cl.id=v.client_id
		WHERE v.tenant_id=$1 AND v.id=$2 FOR UPDATE OF v`, c.TenantID, id).
		Scan(&currentID, &clientID, &clientName, &status, &team, &currentQuals, &occurrence, &plannedStart,
			&plannedEnd, &published, &wasUnplanned)
	if errors.Is(err, pgx.ErrNoRows) {
		return visitMoveResult{}, refuse(http.StatusNotFound, "visit not found")
	}
	if err != nil {
		return visitMoveResult{}, refuse(http.StatusInternalServerError, "could not load visit")
	}
	if !canManageTeam(c, "einsaetze.umplanen", team, currentID) {
		return visitMoveResult{}, refuse(http.StatusForbidden, "visit belongs to another team")
	}
	var lockNote string
	for _, at := range []time.Time{plannedStart, start} {
		note, refusal := e.guardLockedMonth(clientID, at, team, currentID, req.LockedMonthReason)
		if refusal != nil {
			return visitMoveResult{}, refusal
		}
		if note != "" {
			lockNote = note
		}
	}
	if status != "planned" {
		return visitMoveResult{}, refuse(http.StatusConflict, "only planned visits can be rescheduled")
	}
	if !mondayOf(day).Equal(mondayOf(occurrence)) {
		return visitMoveResult{}, refuse(http.StatusBadRequest, "a visit can only move within the week of its series")
	}

	target, targetQuals := currentID, currentQuals
	if req.EmployeeID != "" && req.EmployeeID != currentID {
		if !mustUUID(req.EmployeeID) {
			return visitMoveResult{}, refuse(http.StatusNotFound, "employee not found")
		}
		var active bool
		var targetTeam string
		err := e.Q.QueryRow(e.Ctx,
			`SELECT active, team, qualifications::text FROM employees WHERE tenant_id=$1 AND id=$2`,
			c.TenantID, req.EmployeeID).Scan(&active, &targetTeam, &targetQuals)
		if errors.Is(err, pgx.ErrNoRows) {
			return visitMoveResult{}, refuse(http.StatusNotFound, "employee not found")
		}
		if err != nil {
			return visitMoveResult{}, refuse(http.StatusInternalServerError, "could not load employee")
		}
		if !canManageTeam(c, "einsaetze.umplanen", targetTeam, req.EmployeeID) {
			return visitMoveResult{}, refuse(http.StatusForbidden, "employee belongs to another team")
		}
		if !active {
			return visitMoveResult{}, refuse(http.StatusConflict, "employee is not active")
		}
		target = req.EmployeeID
	}

	// Serialise moves onto one employee so two of them cannot both pass the
	// overlap check for the same time.
	if _, err := e.Q.Exec(e.Ctx, `SELECT 1 FROM employees WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, c.TenantID, target); err != nil {
		return visitMoveResult{}, refuse(http.StatusInternalServerError, "could not lock employee")
	}
	conflicts, warnings, err := e.visitMoveConflicts(employeeWho, target, id, start, end, day, currentQuals, targetQuals)
	if err != nil {
		return visitMoveResult{}, refuse(http.StatusInternalServerError, "could not check conflicts")
	}
	if len(conflicts) > 0 {
		return visitMoveResult{}, conflictRefusal(conflicts, warnings)
	}

	// A double-staffed visit moves for both carers; the other carer must be free too.
	partner, err := e.partnerVisit(id)
	if err != nil {
		return visitMoveResult{}, refuse(http.StatusInternalServerError, "could not load the staffing pair")
	}
	if partner != nil && partner.status == "planned" {
		more, refusal := e.movePartner(partner, start, end, day, clientName)
		if refusal != nil {
			return visitMoveResult{}, refusal
		}
		warnings = append(warnings, more...)
	}
	if _, err := e.Q.Exec(e.Ctx, `
		UPDATE visits SET planned_start=$1, planned_end=$2, employee_id=$3,
		       rescheduled_from=COALESCE(rescheduled_from, planned_start::date),
		       original_employee_id=NULLIF(COALESCE(original_employee_id, employee_id), $3::uuid),
		       changed=(published_at IS NOT NULL), replan_reason=NULL
		WHERE tenant_id=$4 AND id=$5`, start, end, target, c.TenantID, id); err != nil {
		return visitMoveResult{}, refuse(http.StatusInternalServerError, "could not reschedule visit")
	}
	if published {
		if err := e.notifyVisitChange(visitChange{
			visitID: id, clientName: clientName, fromEmployee: currentID, toEmployee: target,
			fromStart: plannedStart, toStart: start, fromEnd: plannedEnd, toEnd: end,
		}); err != nil {
			return visitMoveResult{}, refuse(http.StatusInternalServerError, "could not notify the employees")
		}
	}
	e.audit("reschedule", "visit", id, nil, withLockNote(map[string]any{
		"date": req.Date, "startTime": req.StartTime, "endTime": req.EndTime, "employeeId": target, "warnings": withoutWageAmounts(warnings),
		"resolvedUnplanned": wasUnplanned}, lockNote))
	item, refusal := e.loadVisit(id)
	if refusal != nil {
		return visitMoveResult{}, refusal
	}
	return visitMoveResult{Visit: item, Warnings: warnings}, nil
}
