package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// The visits of a double staffing: one row per carer, linked by a shared
// staffing_pair_key (see staffing_pair.go for the series).

// VisitPartner is the other carer of a double-staffed visit. Name only: the
// colleague's phone, address and status stay with the office.
type VisitPartner struct {
	EmployeeID string `json:"employeeId"`
	FirstName  string `json:"firstName"`
	LastName   string `json:"lastName"`
}

// partnerVisitSQL joins the live partner visit of v, the one visit of the same
// pair that was not cancelled.
const partnerVisitSQL = `
	LEFT JOIN LATERAL (
		SELECT pv.employee_id, pe.first_name, pe.last_name
		FROM visits pv JOIN employees pe ON pe.id=pv.employee_id
		WHERE v.staffing_pair_key IS NOT NULL AND pv.tenant_id=v.tenant_id AND pv.staffing_pair_key=v.staffing_pair_key
		  AND pv.id<>v.id AND pv.status <> 'cancelled'
		ORDER BY pv.planned_start LIMIT 1
	) partner ON true`

// partnerVisitColumns follow the visit columns of visitSelect: the pair key,
// the partner and whether the second seat of a live visit is open.
const partnerVisitColumns = `v.staffing_pair_key::text, partner.employee_id::text, partner.first_name, partner.last_name,
	       (v.staffing_pair_key IS NOT NULL AND partner.employee_id IS NULL AND v.status <> 'cancelled')`

// partnerOfVisit is the live partner visit of a double-staffed visit.
type partnerOfVisit struct {
	id, employeeID, name, team, quals, status string
	published                                 bool
}

// partnerVisit finds and locks the live partner visit of visit id, or nil.
func (e actionEnv) partnerVisit(id string) (*partnerOfVisit, error) {
	var p partnerOfVisit
	err := e.Q.QueryRow(e.Ctx, `
		SELECT pv.id::text, pv.employee_id::text, pe.first_name || ' ' || pe.last_name, pe.team, pe.qualifications::text,
		       pv.status, pv.published_at IS NOT NULL
		FROM visits v
		JOIN visits pv ON pv.tenant_id=v.tenant_id AND pv.staffing_pair_key=v.staffing_pair_key AND pv.id<>v.id AND pv.status <> 'cancelled'
		JOIN employees pe ON pe.id=pv.employee_id
		WHERE v.tenant_id=$1 AND v.id=$2 AND v.staffing_pair_key IS NOT NULL
		ORDER BY pv.planned_start LIMIT 1 FOR UPDATE OF pv`, e.Claims.TenantID, id).
		Scan(&p.id, &p.employeeID, &p.name, &p.team, &p.quals, &p.status, &p.published)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &p, err
}

// movePartner moves the partner visit to the time and day of the visit that
// moved. The partner's carer stays; the carer's conflicts are checked like those
// of the moved visit, with the carer's name in front.
func (e actionEnv) movePartner(p *partnerOfVisit, start, end, day time.Time, clientName string) (warnings []string, refusal *actionError) {
	who := mover{who: p.name, forWho: p.name}
	if _, err := e.Q.Exec(e.Ctx, `SELECT 1 FROM employees WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, e.Claims.TenantID, p.employeeID); err != nil {
		return nil, refuse(http.StatusInternalServerError, "could not lock employee")
	}
	conflicts, warnings, err := e.visitMoveConflicts(who, p.employeeID, p.id, start, end, day, p.quals, p.quals)
	if err != nil {
		return nil, refuse(http.StatusInternalServerError, "could not check conflicts")
	}
	if len(conflicts) > 0 {
		return nil, conflictRefusal(conflicts, warnings)
	}
	var fromStart, fromEnd time.Time
	if err := e.Q.QueryRow(e.Ctx, `SELECT planned_start, planned_end FROM visits WHERE tenant_id=$1 AND id=$2`,
		e.Claims.TenantID, p.id).Scan(&fromStart, &fromEnd); err != nil {
		return nil, refuse(http.StatusInternalServerError, "could not load visit")
	}
	if _, err := e.Q.Exec(e.Ctx, `
		UPDATE visits SET planned_start=$1, planned_end=$2,
		       rescheduled_from=COALESCE(rescheduled_from, planned_start::date),
		       changed=(published_at IS NOT NULL), replan_reason=NULL
		WHERE tenant_id=$3 AND id=$4`, start, end, e.Claims.TenantID, p.id); err != nil {
		return nil, refuse(http.StatusInternalServerError, "could not reschedule visit")
	}
	if p.published {
		if err := e.notifyVisitChange(visitChange{
			visitID: p.id, clientName: clientName, fromEmployee: p.employeeID, toEmployee: p.employeeID,
			fromStart: fromStart, toStart: start, fromEnd: fromEnd, toEnd: end,
		}); err != nil {
			return nil, refuse(http.StatusInternalServerError, "could not notify the employees")
		}
	}
	e.audit("reschedule", "visit", p.id, nil, map[string]any{"startTime": start, "endTime": end, "warnings": withoutWageAmounts(warnings)})
	return warnings, nil
}

type secondVisitEmployeeRequest struct {
	EmployeeID string `json:"employeeId"`
}

// addSecondEmployeeToVisit gives a planned visit a second carer: a visit of
// their own at the same time, for the same client and service, at the same price.
func (s *Server) addSecondEmployeeToVisit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var in secondVisitEmployeeRequest
	if !mustUUID(id) || decode(r, &in) != nil || !mustUUID(in.EmployeeID) {
		fail(w, http.StatusBadRequest, "invalid visit or employee id")
		return
	}
	result, refusal := s.env(r).addSecondEmployee(id, in.EmployeeID)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (e actionEnv) addSecondEmployee(id, employeeID string) (visitMoveResult, *actionError) {
	c := e.Claims
	var (
		currentID, clientID, serviceTypeID, status, team, quals string
		start, end, day                                         time.Time
		published                                               bool
		priceCents                                              int
		key                                                     *string
	)
	err := e.Q.QueryRow(e.Ctx, `
		SELECT v.employee_id::text, v.client_id::text, v.service_type_id::text, v.status, e.team, e.qualifications::text,
		       v.planned_start, v.planned_end, v.planned_start::date, v.published_at IS NOT NULL, v.price_cents, v.staffing_pair_key::text
		FROM visits v JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND v.id=$2 FOR UPDATE OF v`, c.TenantID, id).
		Scan(&currentID, &clientID, &serviceTypeID, &status, &team, &quals, &start, &end, &day, &published, &priceCents, &key)
	if errors.Is(err, pgx.ErrNoRows) {
		return visitMoveResult{}, refuse(http.StatusNotFound, "visit not found")
	}
	if err != nil {
		return visitMoveResult{}, refuse(http.StatusInternalServerError, "could not load visit")
	}
	if !canManageTeam(c, "einsaetze.umplanen", team, currentID) {
		return visitMoveResult{}, refuse(http.StatusForbidden, "visit belongs to another team")
	}
	if status != "planned" {
		return visitMoveResult{}, refuse(http.StatusConflict, "only planned visits can get a second carer")
	}
	if employeeID == currentID {
		return visitMoveResult{}, refuseGerman(http.StatusBadRequest, sameCarersMessage)
	}
	if partner, err := e.partnerVisit(id); err != nil {
		return visitMoveResult{}, refuse(http.StatusInternalServerError, "could not load the staffing pair")
	} else if partner != nil {
		return visitMoveResult{}, refuseGerman(http.StatusConflict, "Der Einsatz hat schon zwei Kräfte")
	}

	var active bool
	var targetTeam, targetQuals, targetName string
	err = e.Q.QueryRow(e.Ctx, `SELECT active, team, qualifications::text, first_name || ' ' || last_name
		FROM employees WHERE tenant_id=$1 AND id=$2`, c.TenantID, employeeID).Scan(&active, &targetTeam, &targetQuals, &targetName)
	if err != nil {
		return visitMoveResult{}, refuse(http.StatusNotFound, "employee not found")
	}
	if !canManageTeam(c, "einsaetze.umplanen", targetTeam, employeeID) {
		return visitMoveResult{}, refuse(http.StatusForbidden, "employee belongs to another team")
	}
	if !active {
		return visitMoveResult{}, refuse(http.StatusConflict, "employee is not active")
	}
	if _, err := e.Q.Exec(e.Ctx, `SELECT 1 FROM employees WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, c.TenantID, employeeID); err != nil {
		return visitMoveResult{}, refuse(http.StatusInternalServerError, "could not lock employee")
	}
	const noVisit = "00000000-0000-0000-0000-000000000000"
	conflicts, warnings, err := e.visitMoveConflicts(mover{who: targetName, forWho: targetName}, employeeID, noVisit, start, end, day, quals, targetQuals)
	if err != nil {
		return visitMoveResult{}, refuse(http.StatusInternalServerError, "could not check conflicts")
	}
	if len(conflicts) > 0 {
		return visitMoveResult{}, conflictRefusal(conflicts, warnings)
	}

	var partnerID string
	if err := e.Q.QueryRow(e.Ctx, `
		WITH k AS (SELECT COALESCE($9::uuid, gen_random_uuid()) AS key),
		own AS (UPDATE visits SET staffing_pair_key=(SELECT key FROM k) WHERE tenant_id=$1 AND id=$2)
		INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status,
			price_cents, staffing_pair_key, published_at, changed)
		SELECT $1, $3, $4, $5, $6, $7, 'planned', $8, k.key, CASE WHEN $10 THEN now() END, false FROM k
		RETURNING id::text`, c.TenantID, id, clientID, employeeID, serviceTypeID, start, end, priceCents, key, published).
		Scan(&partnerID); err != nil {
		return visitMoveResult{}, refuse(http.StatusInternalServerError, "could not add the second carer")
	}
	if published {
		var clientName string
		_ = e.Q.QueryRow(e.Ctx, `SELECT first_name || ' ' || last_name FROM clients WHERE tenant_id=$1 AND id=$2`, c.TenantID, clientID).Scan(&clientName)
		if err := e.notifyEmployee(employeeID, noticeVisitAssigned,
			"Neuer Einsatz bei "+clientName+", "+noticeWhen(start), partnerID); err != nil {
			return visitMoveResult{}, refuse(http.StatusInternalServerError, "could not notify the employee")
		}
	}
	e.audit("second_employee", "visit", id, nil, map[string]any{"partner": partnerID, "employeeId": employeeID, "warnings": withoutWageAmounts(warnings)})
	item, refusal := e.loadVisit(partnerID)
	if refusal != nil {
		return visitMoveResult{}, refusal
	}
	return visitMoveResult{Visit: item, Warnings: warnings}, nil
}

// refuseGerman is a refusal whose text is German already.
func refuseGerman(status int, text string) *actionError {
	return &actionError{Status: status, Body: map[string]any{"error": text, "message": text}}
}
