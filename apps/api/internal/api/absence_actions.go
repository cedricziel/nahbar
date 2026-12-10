package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

// The functions below are the shared core of the absence actions: the REST
// handlers and the MCP/assistant tools both call them.

func (e actionEnv) loadAbsence(id string) (Absence, error) {
	return scanAbsence(e.Q.QueryRow(e.Ctx, absenceSelect+" WHERE a.tenant_id=$1 AND a.id=$2", e.Claims.TenantID, id))
}

// insufficientBalance is the 409 that names the requested and the available days.
func insufficientBalance(requested, available float64) *actionError {
	return &actionError{Status: http.StatusConflict, Body: map[string]any{
		"error": fmt.Sprintf("insufficient vacation balance: %.1f requested, %.1f available", requested, available),
		"message": fmt.Sprintf("Nicht genug Resturlaub: %s beantragt, %s verfügbar.",
			germanDays(requested), germanDays(available)),
		"reason":        "insufficient_balance",
		"requestedDays": requested,
		"availableDays": available,
	}}
}

// requestAbsence files an absence for req.EmployeeID, or for the caller's own
// employee record when that is empty or the caller may only file their own.
func (e actionEnv) requestAbsence(req absenceRequest) (Absence, *actionError) {
	c := e.Claims
	if !can(c, "abwesenheiten.beantragen") {
		return Absence{}, refuse(http.StatusForbidden, "not allowed for this role")
	}
	if req.Type != "vacation" && req.Type != "sick" && req.Type != "other" {
		return Absence{}, refuse(http.StatusBadRequest, "type must be vacation, sick or other")
	}
	employeeID := strings.TrimSpace(req.EmployeeID)
	if ownOnly(c, "abwesenheiten.beantragen") || employeeID == "" {
		employeeID = c.EmployeeID
	}
	if employeeID == "" {
		return Absence{}, refuse(http.StatusBadRequest, "employeeId is required")
	}
	start, err1 := parseDate(req.StartDate)
	end, err2 := parseDate(req.EndDate)
	if err1 != nil || err2 != nil {
		return Absence{}, refuse(http.StatusBadRequest, "startDate and endDate must be YYYY-MM-DD")
	}
	if end.Before(start) {
		return Absence{}, refuse(http.StatusBadRequest, "endDate must not be before startDate")
	}
	if end.Sub(start) > 366*24*time.Hour {
		return Absence{}, refuse(http.StatusBadRequest, "absence range is too long")
	}
	if req.Type == "vacation" && start.Year() != end.Year() {
		return Absence{}, refuse(http.StatusBadRequest, "vacation must not span two calendar years, file one request per year")
	}

	var team string
	// FOR UPDATE serialises concurrent requests of one employee so the
	// overlap and balance checks below cannot both pass for the same days.
	err := e.Q.QueryRow(e.Ctx, `SELECT team FROM employees WHERE tenant_id=$1 AND id=$2 AND active=true FOR UPDATE`,
		c.TenantID, employeeID).Scan(&team)
	if err != nil {
		return Absence{}, refuse(http.StatusNotFound, "employee not found")
	}
	if !canManageTeam(c, "abwesenheiten.beantragen", team, employeeID) {
		return Absence{}, refuse(http.StatusForbidden, "employee is not in your team")
	}

	var overlap int
	err = e.Q.QueryRow(e.Ctx, `
		SELECT count(*) FROM absences
		WHERE tenant_id=$1 AND employee_id=$2 AND status IN ('requested','approved')
		  AND start_date <= $4 AND end_date >= $3`,
		c.TenantID, employeeID, start, end).Scan(&overlap)
	if err != nil {
		return Absence{}, refuse(http.StatusInternalServerError, "could not check existing absences")
	}
	if overlap > 0 {
		return Absence{}, refuse(http.StatusConflict, "there is already an absence in this period")
	}

	days := workingDays(start, end)
	if days <= 0 {
		return Absence{}, refuse(http.StatusBadRequest, "the period contains no working days")
	}
	if req.Type == "vacation" {
		balance, err := loadVacationBalance(e.Ctx, e.Q, c.TenantID, employeeID, start.Year(), time.Now())
		if err != nil {
			return Absence{}, refuse(http.StatusInternalServerError, "could not check vacation balance")
		}
		if available := balance.availableFor(start, true); days > available {
			return Absence{}, insufficientBalance(days, available)
		}
	}

	// A sick note is a notification, not a request: it is recorded at once.
	status := "requested"
	switch {
	case req.Type == "sick":
		status = "approved"
	case req.Type == "other" && can(c, "abwesenheiten.freigeben"):
		status = "approved"
	}
	var id string
	err = e.Q.QueryRow(e.Ctx, `
		INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status, note, decided_at, decided_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id::text`,
		c.TenantID, employeeID, req.Type, start, end, days, status, req.Note,
		decidedAt(status), decidedBy(status, c.UserID)).Scan(&id)
	if err != nil {
		return Absence{}, refuse(http.StatusInternalServerError, "could not create absence")
	}
	e.audit("create", "absence", id, nil, map[string]any{
		"employeeId": employeeID, "type": req.Type, "startDate": req.StartDate,
		"endDate": req.EndDate, "days": days, "status": status,
	})
	item, _ := e.loadAbsence(id)
	return item, nil
}

// approveAbsence grants a requested absence. A vacation must fit the
// employee's remaining balance for its year.
func (e actionEnv) approveAbsence(id string) (Absence, *actionError) {
	c := e.Claims
	if !mustUUID(id) {
		return Absence{}, refuse(http.StatusBadRequest, "invalid absence id")
	}
	var (
		employeeID, absenceType, status, team string
		days                                  float64
		start                                 time.Time
	)
	err := e.Q.QueryRow(e.Ctx, `
		SELECT a.employee_id::text, a.type, a.status, a.days, a.start_date, e.team
		FROM absences a JOIN employees e ON e.id=a.employee_id
		WHERE a.tenant_id=$1 AND a.id=$2`, c.TenantID, id).
		Scan(&employeeID, &absenceType, &status, &days, &start, &team)
	if err != nil {
		return Absence{}, refuse(http.StatusNotFound, "absence not found")
	}
	if !canManageTeam(c, "abwesenheiten.freigeben", team, employeeID) {
		return Absence{}, refuse(http.StatusForbidden, "absence is not in your team")
	}
	if status != "requested" {
		return Absence{}, refuse(http.StatusConflict, "only requested absences can be approved")
	}
	if absenceType == "vacation" {
		balance, err := loadVacationBalance(e.Ctx, e.Q, c.TenantID, employeeID, start.Year(), time.Now())
		if err != nil {
			return Absence{}, refuse(http.StatusInternalServerError, "could not check vacation balance")
		}
		if available := balance.availableFor(start, false); days > available {
			return Absence{}, insufficientBalance(days, available)
		}
	}
	tag, err := e.Q.Exec(e.Ctx, `
		UPDATE absences SET status='approved', decided_at=now(), decided_by=$1
		WHERE tenant_id=$2 AND id=$3 AND status='requested'`, nilIfEmpty(c.UserID), c.TenantID, id)
	if err != nil || tag.RowsAffected() == 0 {
		return Absence{}, refuse(http.StatusConflict, "absence could not be approved")
	}
	e.audit("approve", "absence", id, map[string]any{"status": "requested"}, map[string]any{"status": "approved"})
	item, _ := e.loadAbsence(id)
	return item, nil
}

// rejectAbsence turns a requested absence into a rejected one. A blank reason
// becomes the default text.
func (e actionEnv) rejectAbsence(id, reason string) (Absence, *actionError) {
	c := e.Claims
	if !mustUUID(id) {
		return Absence{}, refuse(http.StatusBadRequest, "invalid absence id")
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "Antrag abgelehnt"
	}
	var employeeID, status, team string
	err := e.Q.QueryRow(e.Ctx, `
		SELECT a.employee_id::text, a.status, e.team FROM absences a JOIN employees e ON e.id=a.employee_id
		WHERE a.tenant_id=$1 AND a.id=$2`, c.TenantID, id).Scan(&employeeID, &status, &team)
	if err != nil {
		return Absence{}, refuse(http.StatusNotFound, "absence not found")
	}
	if !canManageTeam(c, "abwesenheiten.freigeben", team, employeeID) {
		return Absence{}, refuse(http.StatusForbidden, "absence is not in your team")
	}
	if status != "requested" {
		return Absence{}, refuse(http.StatusConflict, "only requested absences can be rejected")
	}
	tag, err := e.Q.Exec(e.Ctx, `
		UPDATE absences SET status='rejected', note=$1, decided_at=now(), decided_by=$2
		WHERE tenant_id=$3 AND id=$4 AND status='requested'`,
		reason, nilIfEmpty(c.UserID), c.TenantID, id)
	if err != nil || tag.RowsAffected() == 0 {
		return Absence{}, refuse(http.StatusConflict, "absence could not be rejected")
	}
	e.audit("reject", "absence", id, map[string]any{"status": "requested"}, map[string]any{"status": "rejected", "reason": reason})
	item, _ := e.loadAbsence(id)
	return item, nil
}

// cancelAbsence withdraws a request or cancels (Storno) an approved absence
// that has not fully passed. Cancelled days no longer count towards the balance.
func (e actionEnv) cancelAbsence(id string) (Absence, *actionError) {
	c := e.Claims
	if !can(c, "abwesenheiten.beantragen") {
		return Absence{}, refuse(http.StatusForbidden, "not allowed for this role")
	}
	if !mustUUID(id) {
		return Absence{}, refuse(http.StatusBadRequest, "invalid absence id")
	}
	var (
		employeeID, status, team string
		end                      time.Time
	)
	err := e.Q.QueryRow(e.Ctx, `
		SELECT a.employee_id::text, a.status, a.end_date, e.team
		FROM absences a JOIN employees e ON e.id=a.employee_id
		WHERE a.tenant_id=$1 AND a.id=$2`, c.TenantID, id).Scan(&employeeID, &status, &end, &team)
	if err != nil {
		return Absence{}, refuse(http.StatusNotFound, "absence not found")
	}
	if ownOnly(c, "abwesenheiten.beantragen") && employeeID != c.EmployeeID {
		return Absence{}, refuse(http.StatusForbidden, "absence belongs to another employee")
	}
	if !canManageTeam(c, "abwesenheiten.beantragen", team, employeeID) {
		return Absence{}, refuse(http.StatusForbidden, "absence is not in your team")
	}
	if status != "requested" && status != "approved" {
		return Absence{}, refuse(http.StatusConflict, "only requested or approved absences can be cancelled")
	}
	today := time.Now()
	if end.Before(time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)) {
		return Absence{}, refuse(http.StatusConflict, "the absence period is already over")
	}
	tag, err := e.Q.Exec(e.Ctx, `
		UPDATE absences SET status='cancelled', cancelled_at=now()
		WHERE tenant_id=$1 AND id=$2 AND status IN ('requested','approved')`, c.TenantID, id)
	if err != nil || tag.RowsAffected() == 0 {
		return Absence{}, refuse(http.StatusConflict, "absence could not be cancelled")
	}
	e.audit("cancel", "absence", id, map[string]any{"status": status}, map[string]any{"status": "cancelled"})
	item, _ := e.loadAbsence(id)
	return item, nil
}
