package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// maxVisitDuration bounds the actual times the office may set; a longer visit
// is a typing error.
const maxVisitDuration = 24 * time.Hour

// cancelVisitRequest names who cancelled ("client" or "service") and when the
// cancellation reached the service, by default now. Whether it came at short
// notice follows from that time and the day of the visit.
//
// Requests that change a visit may carry LockedMonthReason, the justification
// the team lead owes for a change in a month already released for billing.
type cancelVisitRequest struct {
	Status            string     `json:"status"`
	Reason            string     `json:"reason"`
	CancelledBy       string     `json:"cancelledBy"`
	CancelledAt       *time.Time `json:"cancelledAt"`
	LockedMonthReason string     `json:"lockedMonthReason"`
}

type visitTimesRequest struct {
	ActualStart       time.Time `json:"actualStart"`
	ActualEnd         time.Time `json:"actualEnd"`
	Reason            string    `json:"reason"`
	LockedMonthReason string    `json:"lockedMonthReason"`
}

type manualVisitRequest struct {
	ClientID      string `json:"clientId"`
	EmployeeID    string `json:"employeeId"`
	ServiceTypeID string `json:"serviceTypeId"`
	visitTimesRequest
}

func (s *Server) cancelVisit(w http.ResponseWriter, r *http.Request) {
	var req cancelVisitRequest
	if decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	item, refusal := s.env(r).cancelVisit(chi.URLParam(r, "id"), req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) correctVisitTimes(w http.ResponseWriter, r *http.Request) {
	s.correctTimes(w, r, "einsaetze.korrigieren")
}

// correctReviewedTimes is the correction as the day review offers it to the
// team lead, who corrects within the team they review.
func (s *Server) correctReviewedTimes(w http.ResponseWriter, r *http.Request) {
	s.correctTimes(w, r, reviewPermission)
}

func (s *Server) correctTimes(w http.ResponseWriter, r *http.Request, permission string) {
	var req visitTimesRequest
	if decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	item, refusal := s.env(r).correctVisitTimes(chi.URLParam(r, "id"), req, permission)
	if refusal != nil {
		refusal.write(w)
		return
	}
	s.rebuildTripChain(r, item.EmployeeID, item.ID)
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) addVisitAfterTheFact(w http.ResponseWriter, r *http.Request) {
	var req manualVisitRequest
	if decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	item, refusal := s.env(r).addVisitAfterTheFact(req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	s.rebuildTripChain(r, item.EmployeeID, item.ID)
	writeJSON(w, http.StatusCreated, item)
}

// cancelVisit records that a planned or started visit did not take place:
// "cancelled" when someone called it off, "missed" otherwise. A client who
// cancels on the day of the visit makes it an outage, which is billed with one
// hour; any other cancellation strikes the visit. The carer of a published
// visit hears of a cancellation at once.
func (e actionEnv) cancelVisit(id string, req cancelVisitRequest) (Visit, *actionError) {
	if req.Status != "cancelled" && req.Status != "missed" {
		return Visit{}, refuse(http.StatusBadRequest, "status must be cancelled or missed")
	}
	reason, refusal := requireReason(req.Reason)
	if refusal != nil {
		return Visit{}, refusal
	}
	cancelledBy, cancelledAt, refusal := cancellationOf(req)
	if refusal != nil {
		return Visit{}, refusal
	}
	v, refusal := e.lockVisitForCorrection(id, "einsaetze.korrigieren", req.LockedMonthReason)
	if refusal != nil {
		return Visit{}, refusal
	}
	if v.status != "planned" && v.status != "in_progress" {
		return Visit{}, refuse(http.StatusConflict, "only planned or started visits can be cancelled")
	}
	if cancelledAt != nil && !cancelledAt.Before(v.plannedEnd) {
		return Visit{}, refuse(http.StatusBadRequest, "the cancellation must come before the end of the visit")
	}
	shortNotice := cancelledBy == "client" && sameServiceDay(*cancelledAt, v.plannedStart)
	if _, err := e.Q.Exec(e.Ctx, `
		UPDATE visits SET status=$1, status_reason=$2, short_notice=$3, cancelled_by=$4, cancelled_at=$5,
		       price_cents=CASE WHEN $3 AND price_cents=0 THEN service_price_at(service_type_id, $6::date) ELSE price_cents END
		WHERE tenant_id=$7 AND id=$8`,
		req.Status, reason, shortNotice, cancelledBy, cancelledAt, v.plannedStart.In(time.Local).Format(dayLayout),
		e.Claims.TenantID, id); err != nil {
		return Visit{}, refuse(http.StatusInternalServerError, "could not cancel visit")
	}
	action := "cancel"
	if req.Status == "missed" {
		action = "miss"
	}
	e.audit(action, "visit", id, map[string]any{"status": v.status}, withLockNote(map[string]any{
		"status": req.Status, "reason": reason, "shortNotice": shortNotice,
		"cancelledBy": cancelledBy, "cancelledAt": cancelledAt}, v.lockNote))
	// The client or the office calls the whole visit off: a double-staffed
	// visit is cancelled for both carers. A carer who drops out is a
	// substitution, not a cancellation.
	if req.Status == "cancelled" {
		if partner, err := e.partnerVisit(id); err != nil {
			return Visit{}, refuse(http.StatusInternalServerError, "could not load the staffing pair")
		} else if partner != nil && (partner.status == "planned" || partner.status == "in_progress") {
			if _, refusal := e.cancelVisit(partner.id, req); refusal != nil {
				return Visit{}, refusal
			}
		}
	}
	visit, refusal := e.loadVisit(id)
	if refusal != nil || req.Status != "cancelled" || visit.PublishState == "draft" {
		return visit, refusal
	}
	if err := e.notifyEmployee(visit.EmployeeID, noticeVisitCancelled, cancellationNotice(visit), id); err != nil {
		return Visit{}, refuse(http.StatusInternalServerError, "could not notify the employee")
	}
	return visit, nil
}

// clockSkew is how far ahead of the server a device's clock may run before a
// time it sends counts as lying in the future.
const clockSkew = 5 * time.Minute

// cancellationOf validates who cancelled and when. A "missed" visit has no
// caller and no time.
func cancellationOf(req cancelVisitRequest) (by string, at *time.Time, refusal *actionError) {
	if req.Status != "cancelled" {
		return "", nil, nil
	}
	if req.CancelledBy != "client" && req.CancelledBy != "service" {
		return "", nil, refuse(http.StatusBadRequest, "cancelledBy must be client or service")
	}
	now := time.Now()
	when := now
	if req.CancelledAt != nil {
		when = *req.CancelledAt
	}
	if when.After(now.Add(clockSkew)) {
		return "", nil, refuse(http.StatusBadRequest, "the cancellation time must not lie in the future")
	}
	if when.After(now) {
		when = now
	}
	return req.CancelledBy, &when, nil
}

// sameServiceDay reports whether both times fall on the same calendar day of
// the service.
func sameServiceDay(a, b time.Time) bool {
	return a.In(time.Local).Format(dayLayout) == b.In(time.Local).Format(dayLayout)
}

// cancellationNotice is the text for the carer. It names no reason: that may
// be a health datum the carer has no need to know.
func cancellationNotice(v Visit) string {
	who, outcome := "vom Kunden", "abgesagt"
	if v.CancelledBy == "service" {
		who = "vom Dienst"
	}
	if v.ShortNotice {
		outcome = "kurzfristig abgesagt und gilt als Ausfall"
	}
	return fmt.Sprintf("Einsatz bei %s am %s, wurde %s %s", v.ClientName, noticeWhen(v.PlannedStart), who, outcome)
}

// correctVisitTimes sets the actual times of a visit and completes it, which
// also closes a visit nobody checked out of. It takes back a release from the
// day review, because the times it was based on have changed. The permission
// names the scope the caller corrects within: the office corrects with
// einsaetze.korrigieren, the team lead in the day review with leistungen.freigeben.
func (e actionEnv) correctVisitTimes(id string, req visitTimesRequest, permission string) (Visit, *actionError) {
	reason, refusal := checkVisitTimes(req)
	if refusal != nil {
		return Visit{}, refusal
	}
	v, refusal := e.lockVisitForCorrection(id, permission, req.LockedMonthReason)
	if refusal != nil {
		return Visit{}, refusal
	}
	if v.status == "cancelled" || v.status == "missed" {
		return Visit{}, refuse(http.StatusConflict, "a cancelled or missed visit cannot be corrected")
	}
	if _, err := e.Q.Exec(e.Ctx, `
		UPDATE visits SET status='completed', actual_start=$1, actual_end=$2, correction_reason=$3,
		       reviewed_at=NULL, reviewed_by=NULL,
		       price_cents=CASE WHEN price_cents=0 THEN service_price_at(service_type_id, $4::date) ELSE price_cents END
		WHERE tenant_id=$5 AND id=$6`,
		req.ActualStart, req.ActualEnd, reason, v.plannedStart.In(time.Local).Format(dayLayout),
		e.Claims.TenantID, id); err != nil {
		return Visit{}, refuse(http.StatusInternalServerError, "could not correct visit")
	}
	e.audit("correct_times", "visit", id,
		map[string]any{"status": v.status, "actualStart": v.actualStart, "actualEnd": v.actualEnd},
		withLockNote(map[string]any{"status": "completed", "actualStart": req.ActualStart, "actualEnd": req.ActualEnd, "reason": reason}, v.lockNote))
	return e.loadVisit(id)
}

// addVisitAfterTheFact enters a completed visit nobody planned, for instance
// when the carer's phone was dead. It is published at once, so the carer and
// the client see it like any other visit.
func (e actionEnv) addVisitAfterTheFact(req manualVisitRequest) (Visit, *actionError) {
	c := e.Claims
	if !mustUUID(req.ClientID) || !mustUUID(req.EmployeeID) || !mustUUID(req.ServiceTypeID) {
		return Visit{}, refuse(http.StatusBadRequest, "clientId, employeeId and serviceTypeId are required")
	}
	reason, refusal := checkVisitTimes(req.visitTimesRequest)
	if refusal != nil {
		return Visit{}, refusal
	}
	var (
		team                      *string
		clientFound, serviceFound bool
	)
	if err := e.Q.QueryRow(e.Ctx, `
		SELECT (SELECT team FROM employees WHERE tenant_id=$1 AND id=$2),
		       EXISTS (SELECT 1 FROM clients WHERE tenant_id=$1 AND id=$3),
		       EXISTS (SELECT 1 FROM service_types WHERE tenant_id=$1 AND id=$4)`,
		c.TenantID, req.EmployeeID, req.ClientID, req.ServiceTypeID).Scan(&team, &clientFound, &serviceFound); err != nil {
		return Visit{}, refuse(http.StatusInternalServerError, "could not load visit data")
	}
	switch {
	case team == nil:
		return Visit{}, refuse(http.StatusNotFound, "employee not found")
	case !canManageTeam(c, "einsaetze.korrigieren", *team, req.EmployeeID):
		return Visit{}, refuse(http.StatusForbidden, "employee belongs to another team")
	case !clientFound:
		return Visit{}, refuse(http.StatusNotFound, "client not found")
	case !serviceFound:
		return Visit{}, refuse(http.StatusNotFound, "service type not found")
	}
	lockNote, refusal := e.guardLockedMonth(req.ClientID, req.ActualStart, *team, req.EmployeeID, req.LockedMonthReason)
	if refusal != nil {
		return Visit{}, refusal
	}

	var id string
	if err := e.Q.QueryRow(e.Ctx, `
		INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end,
			actual_start, actual_end, status, price_cents, correction_reason, manual_entry, published_at)
		VALUES ($1,$2,$3,$4,$5,$6,$5,$6,'completed',service_price_at($4,$7::date),$8,true,now())
		RETURNING id::text`,
		c.TenantID, req.ClientID, req.EmployeeID, req.ServiceTypeID, req.ActualStart, req.ActualEnd,
		req.ActualStart.In(time.Local).Format(dayLayout), reason).Scan(&id); err != nil {
		return Visit{}, refuse(http.StatusInternalServerError, "could not add visit")
	}
	e.audit("manual_entry", "visit", id, nil, withLockNote(map[string]any{
		"clientId": req.ClientID, "employeeId": req.EmployeeID, "serviceTypeId": req.ServiceTypeID,
		"actualStart": req.ActualStart, "actualEnd": req.ActualEnd, "reason": reason}, lockNote))
	return e.loadVisit(id)
}

func requireReason(s string) (string, *actionError) {
	reason := strings.TrimSpace(s)
	if reason == "" {
		return "", refuse(http.StatusBadRequest, "a reason is required")
	}
	return reason, nil
}

// checkVisitTimes returns the trimmed reason of a plausible correction.
func checkVisitTimes(req visitTimesRequest) (string, *actionError) {
	reason, refusal := requireReason(req.Reason)
	if refusal != nil {
		return "", refusal
	}
	switch {
	case req.ActualStart.IsZero() || !req.ActualEnd.After(req.ActualStart):
		return "", refuse(http.StatusBadRequest, "actualEnd must be after a valid actualStart")
	case req.ActualEnd.After(time.Now()):
		return "", refuse(http.StatusBadRequest, "the end must not lie in the future")
	case req.ActualEnd.Sub(req.ActualStart) > maxVisitDuration:
		return "", refuse(http.StatusBadRequest, "a visit must not last longer than 24 hours")
	}
	return reason, nil
}

type lockedVisit struct {
	status                 string
	plannedStart           time.Time
	plannedEnd             time.Time
	actualStart, actualEnd *time.Time
	// lockNote is the justification the caller gave for a change in a locked
	// month, empty when the month is open.
	lockNote string
}

// lockVisitForCorrection locks a visit the caller may correct. A visit in a
// month released for billing changes only with the justification the caller
// passes; a visit on an invoice, even a draft, keeps its state: the invoice
// lines were summed from it.
func (e actionEnv) lockVisitForCorrection(id, permission, justification string) (lockedVisit, *actionError) {
	c := e.Claims
	if !mustUUID(id) {
		return lockedVisit{}, refuse(http.StatusNotFound, "visit not found")
	}
	var (
		v                                    lockedVisit
		clientID, employeeID, team, invoiced string
	)
	err := e.Q.QueryRow(e.Ctx, `
		SELECT v.status, v.planned_start, v.planned_end, v.actual_start, v.actual_end, v.client_id::text, v.employee_id::text, e.team,
		       COALESCE(i.status, '')
		FROM visits v JOIN employees e ON e.id=v.employee_id
		LEFT JOIN invoices i ON i.id=v.invoice_id
		WHERE v.tenant_id=$1 AND v.id=$2 FOR UPDATE OF v`, c.TenantID, id).
		Scan(&v.status, &v.plannedStart, &v.plannedEnd, &v.actualStart, &v.actualEnd, &clientID, &employeeID, &team, &invoiced)
	if errors.Is(err, pgx.ErrNoRows) {
		return lockedVisit{}, refuse(http.StatusNotFound, "visit not found")
	}
	if err != nil {
		return lockedVisit{}, refuse(http.StatusInternalServerError, "could not load visit")
	}
	if !canManageTeam(c, permission, team, employeeID) {
		return lockedVisit{}, refuse(http.StatusForbidden, "visit belongs to another team")
	}
	note, refusal := e.guardLockedMonth(clientID, v.plannedStart, team, employeeID, justification)
	if refusal != nil {
		return lockedVisit{}, refusal
	}
	v.lockNote = note
	if invoiced == "draft" {
		return lockedVisit{}, refuse(http.StatusConflict, "visit is on a draft invoice")
	}
	if invoiced != "" {
		return lockedVisit{}, refuse(http.StatusConflict, "visit is already invoiced")
	}
	return v, nil
}

func (e actionEnv) loadVisit(id string) (Visit, *actionError) {
	item, err := scanVisit(e.Q.QueryRow(e.Ctx, visitSelect+" WHERE v.tenant_id=$1 AND v.id=$2", e.Claims.TenantID, id))
	if err != nil {
		return Visit{}, refuse(http.StatusInternalServerError, "could not load visit")
	}
	return item, nil
}
