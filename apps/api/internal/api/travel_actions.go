package api

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/png"
	"net/http"
	"strings"
	"time"
)

// Shared core of the travel statement actions, see actor.

func (e actionEnv) loadTravelStatement(id string) (TravelStatement, error) {
	return scanTravelStatement(e.Q.QueryRow(e.Ctx, travelStatementSelect+" WHERE ts.tenant_id=$1 AND ts.id=$2", e.Claims.TenantID, id))
}

// submitTravelStatement hands a draft or rejected statement to the approvers
// and refreshes its totals from the trips attached to it.
func (e actionEnv) submitTravelStatement(id string) (TravelStatement, *actionError) {
	c := e.Claims
	if !can(c, "fahrtkostenabrechnungen.einreichen") {
		return TravelStatement{}, refuse(http.StatusForbidden, "not allowed for this role")
	}
	if !mustUUID(id) {
		return TravelStatement{}, refuse(http.StatusBadRequest, "invalid travel statement id")
	}
	var employeeID, status, team string
	if err := e.Q.QueryRow(e.Ctx, `
		SELECT ts.employee_id::text, ts.status, e.team FROM travel_statements ts
		JOIN employees e ON e.id=ts.employee_id
		WHERE ts.tenant_id=$1 AND ts.id=$2 FOR UPDATE OF ts`, c.TenantID, id).Scan(&employeeID, &status, &team); err != nil {
		return TravelStatement{}, refuse(http.StatusNotFound, "travel statement not found")
	}
	if ownOnly(c, "fahrtkostenabrechnungen.einreichen") && c.EmployeeID != employeeID {
		return TravelStatement{}, refuse(http.StatusForbidden, "travel statement is not yours")
	}
	if !canManageTeam(c, "fahrtkostenabrechnungen.einreichen", team, employeeID) {
		return TravelStatement{}, refuse(http.StatusForbidden, "travel statement is not in your team")
	}
	if status != "draft" && status != "rejected" {
		return TravelStatement{}, refuse(http.StatusConflict, "only draft or rejected statements can be submitted")
	}
	// Trips may have been corrected since the statement was generated or rejected.
	if _, err := e.Q.Exec(e.Ctx, `
		UPDATE travel_statements ts SET status='submitted', submitted_at=now(), approved_at=NULL, approved_by=NULL,
		       total_km=x.km, total_cents=x.cents
		FROM (SELECT COALESCE(SUM(distance_km),0) AS km, COALESCE(SUM(amount_cents),0) AS cents
		      FROM trips WHERE tenant_id=$1 AND statement_id=$2 AND status='complete') x
		WHERE ts.tenant_id=$1 AND ts.id=$2`, c.TenantID, id); err != nil {
		return TravelStatement{}, refuse(http.StatusInternalServerError, "could not submit travel statement")
	}
	e.audit("submit", "travel_statement", id, map[string]any{"status": status}, map[string]any{"status": "submitted"})
	item, _ := e.loadTravelStatement(id)
	return item, nil
}

// approveTravelStatement accepts a submitted statement for payout.
func (e actionEnv) approveTravelStatement(id string) (TravelStatement, *actionError) {
	c := e.Claims
	if !mustUUID(id) {
		return TravelStatement{}, refuse(http.StatusBadRequest, "invalid travel statement id")
	}
	var employeeID, status, team string
	var periodStart time.Time
	var supplement bool
	if err := e.Q.QueryRow(e.Ctx, `
		SELECT ts.employee_id::text, ts.status, e.team, ts.period_start, ts.supplement FROM travel_statements ts
		JOIN employees e ON e.id=ts.employee_id
		WHERE ts.tenant_id=$1 AND ts.id=$2`, c.TenantID, id).Scan(&employeeID, &status, &team, &periodStart, &supplement); err != nil {
		return TravelStatement{}, refuse(http.StatusNotFound, "travel statement not found")
	}
	if !canManageTeam(c, "fahrtkostenabrechnungen.freigeben", team, employeeID) {
		return TravelStatement{}, refuse(http.StatusForbidden, "travel statement is not in your team")
	}
	if status != "submitted" {
		return TravelStatement{}, refuse(http.StatusConflict, "only submitted statements can be approved")
	}
	if _, err := e.Q.Exec(e.Ctx, `
		UPDATE travel_statements SET status='approved', approved_at=now(), approved_by=$1
		WHERE tenant_id=$2 AND id=$3`, nilIfEmpty(c.UserID), c.TenantID, id); err != nil {
		return TravelStatement{}, refuse(http.StatusInternalServerError, "could not approve travel statement")
	}
	e.audit("approve", "travel_statement", id, map[string]any{"status": "submitted"}, map[string]any{"status": "approved"})
	month := germanMonth(periodStart)
	if supplement {
		month += " (Nachtrag)"
	}
	text := fmt.Sprintf("Deine Fahrtkostenabrechnung %s ist genehmigt und wartet auf deine Unterschrift.", month)
	if err := e.notifyEmployee(employeeID, noticeTravelStatementApproved, text, ""); err != nil {
		return TravelStatement{}, refuse(http.StatusInternalServerError, "could not notify the employee")
	}
	item, _ := e.loadTravelStatement(id)
	return item, nil
}

// rejectTravelStatement sends a submitted statement back with a mandatory reason.
func (e actionEnv) rejectTravelStatement(id, reason string) (TravelStatement, *actionError) {
	c := e.Claims
	if !mustUUID(id) {
		return TravelStatement{}, refuse(http.StatusBadRequest, "invalid travel statement id")
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return TravelStatement{}, refuse(http.StatusBadRequest, "a rejection reason is required")
	}
	var employeeID, status, team string
	if err := e.Q.QueryRow(e.Ctx, `
		SELECT ts.employee_id::text, ts.status, e.team FROM travel_statements ts
		JOIN employees e ON e.id=ts.employee_id
		WHERE ts.tenant_id=$1 AND ts.id=$2`, c.TenantID, id).Scan(&employeeID, &status, &team); err != nil {
		return TravelStatement{}, refuse(http.StatusNotFound, "travel statement not found")
	}
	if !canManageTeam(c, "fahrtkostenabrechnungen.freigeben", team, employeeID) {
		return TravelStatement{}, refuse(http.StatusForbidden, "travel statement is not in your team")
	}
	if status != "submitted" {
		return TravelStatement{}, refuse(http.StatusConflict, "only submitted statements can be rejected")
	}
	if _, err := e.Q.Exec(e.Ctx, `
		UPDATE travel_statements SET status='rejected', note=$1 WHERE tenant_id=$2 AND id=$3`,
		reason, c.TenantID, id); err != nil {
		return TravelStatement{}, refuse(http.StatusInternalServerError, "could not reject travel statement")
	}
	e.audit("reject", "travel_statement", id, map[string]any{"status": "submitted"}, map[string]any{"status": "rejected", "reason": reason})
	item, _ := e.loadTravelStatement(id)
	return item, nil
}

// signTravelStatement lets the employee a statement belongs to confirm it once
// it is approved. Nobody else signs for her, not even the office.
func (e actionEnv) signTravelStatement(id, signature string, claimed *time.Time) (TravelStatement, *actionError) {
	c := e.Claims
	if !mustUUID(id) {
		return TravelStatement{}, refuse(http.StatusNotFound, "travel statement not found")
	}
	var employeeID, status string
	var signed bool
	var approvedAt *time.Time
	if err := e.Q.QueryRow(e.Ctx, `
		SELECT employee_id::text, status, signed_at IS NOT NULL, approved_at FROM travel_statements
		WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, c.TenantID, id).Scan(&employeeID, &status, &signed, &approvedAt); err != nil {
		return TravelStatement{}, refuse(http.StatusNotFound, "travel statement not found")
	}
	if c.EmployeeID == "" || c.EmployeeID != employeeID {
		return TravelStatement{}, refuse(http.StatusForbidden, "only the employee signs the statement")
	}
	if status != "approved" {
		return TravelStatement{}, refuse(http.StatusConflict, "only approved statements can be signed")
	}
	if signed {
		return TravelStatement{}, refuse(http.StatusConflict, "the statement is already signed")
	}
	if !validSignatureImage(signature) {
		return TravelStatement{}, refuse(http.StatusUnprocessableEntity, "a signature is required")
	}
	// A signature taken without a connection keeps the day it was signed, as
	// long as that lies between the approval and now.
	at := time.Now()
	if claimed != nil && !claimed.After(at) && approvedAt != nil && claimed.After(*approvedAt) {
		at = *claimed
	}
	if _, err := e.Q.Exec(e.Ctx, `
		UPDATE travel_statements SET signed_at=$1, signed_by=$2, signature_data=$3
		WHERE tenant_id=$4 AND id=$5`, at, nilIfEmpty(c.UserID), signature, c.TenantID, id); err != nil {
		return TravelStatement{}, refuse(http.StatusInternalServerError, "could not sign travel statement")
	}
	// The image is not repeated in the audit log.
	e.audit("sign", "travel_statement", id, map[string]any{"signed": false}, map[string]any{"signed": true})
	item, _ := e.loadTravelStatement(id)
	return item, nil
}

// validSignatureImage tells whether s is a PNG data URL the PDF can draw.
func validSignatureImage(s string) bool {
	header, payload, ok := strings.Cut(strings.TrimSpace(s), ",")
	if !ok || header != "data:image/png;base64" {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return false
	}
	_, err = png.DecodeConfig(bytes.NewReader(raw))
	return err == nil
}
