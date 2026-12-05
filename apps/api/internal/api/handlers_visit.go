package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"matthias/api/internal/auth"
)

const visitSelect = `
	SELECT v.id::text, v.client_id::text, c.first_name || ' ' || c.last_name,
	       c.street, c.zip, c.city, c.phone,
	       v.employee_id::text, e.first_name || ' ' || e.last_name, e.first_name,
	       v.service_type_id::text, s.name,
	       v.planned_start, v.planned_end, v.actual_start, v.actual_end, v.status,
	       v.price_cents, v.notes, v.signature_data, v.photo_urls::text, v.voice_note_url,
	       COALESCE(v.invoice_id::text,''),
	       ` + publishStateSQL + `, v.original_employee_id::text, oe.first_name || ' ' || oe.last_name,
	       v.actual_start IS NOT NULL AND v.start_lat IS NULL, v.actual_end IS NOT NULL AND v.end_lat IS NULL
	FROM visits v
	JOIN clients c ON c.id=v.client_id
	JOIN employees e ON e.id=v.employee_id
	JOIN service_types s ON s.id=v.service_type_id
	LEFT JOIN employees oe ON oe.id=v.original_employee_id`

type checkInRequest struct {
	Lat       *float64   `json:"lat"`
	Lng       *float64   `json:"lng"`
	Accuracy  *float64   `json:"accuracy"`
	Timestamp *time.Time `json:"timestamp"`
}

type checkOutRequest struct {
	Lat           *float64   `json:"lat"`
	Lng           *float64   `json:"lng"`
	Accuracy      *float64   `json:"accuracy"`
	Timestamp     *time.Time `json:"timestamp"`
	Notes         string     `json:"notes"`
	SignatureData string     `json:"signatureData"`
	PhotoURLs     []string   `json:"photoUrls"`
	VoiceNoteURL  string     `json:"voiceNoteUrl"`
}

func (s *Server) listVisits(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if !can(c, "einsaetze.lesen") {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	ownClient := ownOnly(c, "einsaetze.lesen") && isClientAccount(c)
	ownStaff := ownOnly(c, "einsaetze.lesen") && !isClientAccount(c)
	where := []string{"v.tenant_id=$1"}
	args := []any{c.TenantID}
	if ownClient {
		if c.ClientID == "" {
			fail(w, http.StatusForbidden, "user is not linked to a client")
			return
		}
		args = append(args, c.ClientID)
		where = append(where, "v.client_id=$"+itoa(len(args)), "v.published_at IS NOT NULL")
	}
	if ownStaff {
		if c.EmployeeID == "" {
			fail(w, http.StatusForbidden, "user is not linked to an employee")
			return
		}
		args = append(args, c.EmployeeID)
		where = append(where, "v.employee_id=$"+itoa(len(args)), "v.published_at IS NOT NULL")
	}
	if scopeOf(c, "einsaetze.lesen") == ScopeTeam {
		where = append(where, teamScopeCond("e.team", len(args)+1))
		args = append(args, teamScopeParams(c, "einsaetze.lesen")...)
	}
	if v := strings.TrimSpace(r.URL.Query().Get("date")); v != "" {
		if d, err := parseDate(v); err == nil {
			args = append(args, d, d.AddDate(0, 0, 1))
			where = append(where, fmt.Sprintf("v.planned_start >= $%d AND v.planned_start < $%d", len(args)-1, len(args)))
		}
	}
	from := strings.TrimSpace(r.URL.Query().Get("from"))
	to := strings.TrimSpace(r.URL.Query().Get("to"))
	if from != "" || to != "" {
		if from == "" {
			from = to
		}
		fromDate, err1 := parseDate(from)
		toDate := fromDate
		var err2 error
		if to != "" {
			toDate, err2 = parseDate(to)
		}
		if err1 == nil && err2 == nil {
			args = append(args, fromDate, toDate.AddDate(0, 0, 1))
			where = append(where, fmt.Sprintf("v.planned_start >= $%d AND v.planned_start < $%d", len(args)-1, len(args)))
		}
	}
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "all" {
		args = append(args, v)
		where = append(where, "v.status=$"+itoa(len(args)))
	}
	if v := strings.TrimSpace(r.URL.Query().Get("employeeId")); v != "" && !ownStaff {
		args = append(args, v)
		where = append(where, "v.employee_id=$"+itoa(len(args)))
	}
	if v := strings.TrimSpace(r.URL.Query().Get("clientId")); v != "" && !ownClient {
		args = append(args, v)
		where = append(where, "v.client_id=$"+itoa(len(args)))
	}
	limit := 500
	if v := strings.TrimSpace(r.URL.Query().Get("limit")); v != "" {
		if n := atoiSafe(v); n > 0 && n <= 2000 {
			limit = n
		}
	}
	args = append(args, limit)

	rows, err := s.q(r).Query(r.Context(), visitSelect+" WHERE "+strings.Join(where, " AND ")+
		" ORDER BY v.planned_start LIMIT $"+itoa(len(args)), args...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load visits")
		return
	}
	defer rows.Close()
	items := make([]any, 0, 64)
	for rows.Next() {
		item, err := scanVisit(rows)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read visit")
			return
		}
		items = append(items, visitFor(c, item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) getVisit(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid visit id")
		return
	}
	item, err := scanVisit(s.q(r).QueryRow(r.Context(),
		visitSelect+" WHERE v.tenant_id=$1 AND v.id=$2 AND "+teamScopeCond("e.team", 3),
		append([]any{c.TenantID, id}, teamScopeParams(c, "einsaetze.lesen")...)...))
	if err != nil {
		fail(w, http.StatusNotFound, "visit not found")
		return
	}
	if !visitScopeOK(c, "einsaetze.lesen", item.EmployeeID, item.ClientID) {
		fail(w, http.StatusForbidden, "visit is not yours")
		return
	}
	if ownOnly(c, "einsaetze.lesen") && item.PublishState == "draft" {
		fail(w, http.StatusNotFound, "visit not found")
		return
	}
	writeJSON(w, http.StatusOK, visitFor(c, item))
}

func (s *Server) checkIn(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if !can(c, "einsaetze.durchfuehren") {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid visit id")
		return
	}
	var req checkInRequest
	if err := decode(r, &req); err != nil && err != io.EOF || !validPosition(req.Lat, req.Lng, req.Accuracy) {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}

	var (
		employeeID, clientID, status, invoiceID, originalID string
		published                                           bool
	)
	// The row lock lasts until the request commits, so a handover to a
	// substitute cannot land between this authorisation and the write below.
	err := s.q(r).QueryRow(r.Context(), `
		SELECT v.employee_id::text, v.client_id::text, v.status, COALESCE(v.invoice_id::text,''),
		       COALESCE(v.original_employee_id::text,''), v.published_at IS NOT NULL
		FROM visits v
		WHERE v.tenant_id=$1 AND v.id=$2
		FOR NO KEY UPDATE OF v`, c.TenantID, id).
		Scan(&employeeID, &clientID, &status, &invoiceID, &originalID, &published)
	if err != nil || (ownOnly(c, "einsaetze.durchfuehren") && !published) {
		fail(w, http.StatusNotFound, "visit not found")
		return
	}
	if !s.employeeInTeamScope(r, c, "einsaetze.durchfuehren", employeeID) {
		fail(w, http.StatusNotFound, "visit not found")
		return
	}
	if !visitScopeOK(c, "einsaetze.durchfuehren", employeeID, clientID) {
		rejectForeignVisit(w, c, originalID)
		return
	}
	if invoiceID != "" {
		failSyncConflict(w, "invoiced", "visit is already invoiced")
		return
	}
	if status == "completed" || status == "cancelled" || status == "missed" {
		failSyncConflict(w, status, "visit cannot be started from status "+status)
		return
	}

	now := s.checkTime(r.Context(), s.q(r), c.TenantID, id, req.Timestamp)
	if status == "planned" {
		_, err = s.q(r).Exec(r.Context(), `
			UPDATE visits SET status='in_progress', actual_start=$1, start_lat=$2, start_lng=$3, start_accuracy=$4
			WHERE tenant_id=$5 AND id=$6 AND status='planned'`,
			now, req.Lat, req.Lng, req.Accuracy, c.TenantID, id)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not check in")
			return
		}
		s.audit(r, "checkin", "visit", id, map[string]any{"status": "planned"}, map[string]any{"status": "in_progress", "actualStart": now})
		s.rebuildTripChain(r, employeeID, id)
	}

	item, err := scanVisit(s.q(r).QueryRow(r.Context(), visitSelect+" WHERE v.tenant_id=$1 AND v.id=$2", c.TenantID, id))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load visit")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) checkOut(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if !can(c, "einsaetze.durchfuehren") {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid visit id")
		return
	}
	var req checkOutRequest
	if err := decode(r, &req); err != nil && err != io.EOF || !validPosition(req.Lat, req.Lng, req.Accuracy) {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}

	var (
		employeeID, clientID, status, invoiceID, originalID string
		actualStart                                         *time.Time
		plannedStart                                        time.Time
		published                                           bool
	)
	err := s.q(r).QueryRow(r.Context(), `
		SELECT v.employee_id::text, v.client_id::text, v.status, COALESCE(v.invoice_id::text,''),
		       COALESCE(v.original_employee_id::text,''), v.actual_start, v.planned_start, v.published_at IS NOT NULL
		FROM visits v
		WHERE v.tenant_id=$1 AND v.id=$2
		FOR NO KEY UPDATE OF v`, c.TenantID, id).
		Scan(&employeeID, &clientID, &status, &invoiceID, &originalID, &actualStart, &plannedStart, &published)
	if err != nil || (ownOnly(c, "einsaetze.durchfuehren") && !published) {
		fail(w, http.StatusNotFound, "visit not found")
		return
	}
	if !s.employeeInTeamScope(r, c, "einsaetze.durchfuehren", employeeID) {
		fail(w, http.StatusNotFound, "visit not found")
		return
	}
	if !visitScopeOK(c, "einsaetze.durchfuehren", employeeID, clientID) {
		rejectForeignVisit(w, c, originalID)
		return
	}
	if invoiceID != "" {
		failSyncConflict(w, "invoiced", "visit is already invoiced")
		return
	}
	if status != "in_progress" {
		if status == "completed" {
			item, _ := scanVisit(s.q(r).QueryRow(r.Context(), visitSelect+" WHERE v.tenant_id=$1 AND v.id=$2", c.TenantID, id))
			writeJSON(w, http.StatusOK, item)
			return
		}
		reason := status
		if status == "planned" {
			reason = "not_started"
		}
		failSyncConflict(w, reason, "visit is not in progress")
		return
	}

	end := s.checkTime(r.Context(), s.q(r), c.TenantID, id, req.Timestamp)
	if actualStart != nil && end.Before(*actualStart) {
		end = *actualStart
	}
	photos, _ := json.Marshal(defaultStrings(req.PhotoURLs))
	_, err = s.q(r).Exec(r.Context(), `
		UPDATE visits SET status='completed', actual_end=$1, end_lat=$2, end_lng=$3, end_accuracy=$4,
		       notes=CASE WHEN $5 <> '' THEN $5 ELSE notes END,
		       signature_data=CASE WHEN $6 <> '' THEN $6 ELSE signature_data END,
		       photo_urls=CASE WHEN $7::jsonb <> '[]'::jsonb THEN $7::jsonb ELSE photo_urls END,
		       voice_note_url=CASE WHEN $8 <> '' THEN $8 ELSE voice_note_url END,
		       price_cents=CASE WHEN price_cents=0 THEN
		           service_price_at(service_type_id, $11::date)
		           ELSE price_cents END
		WHERE tenant_id=$9 AND id=$10 AND status='in_progress'`,
		end, req.Lat, req.Lng, req.Accuracy, req.Notes, req.SignatureData, string(photos), req.VoiceNoteURL,
		c.TenantID, id, plannedStart.In(time.Local).Format(dayLayout))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not check out")
		return
	}
	s.audit(r, "checkout", "visit", id, map[string]any{"status": "in_progress"}, map[string]any{"status": "completed", "actualEnd": end})
	s.rebuildTripChain(r, employeeID, id)

	item, err := scanVisit(s.q(r).QueryRow(r.Context(), visitSelect+" WHERE v.tenant_id=$1 AND v.id=$2", c.TenantID, id))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load visit")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// failSyncConflict rejects a change the visit's current state no longer allows. The
// reason is a stable code the field app maps to its conflict list.
func failSyncConflict(w http.ResponseWriter, reason, message string) {
	failWith(w, http.StatusConflict, message, userMessage{reason, syncConflictTexts[reason]})
}

var syncConflictTexts = map[string]string{
	"invoiced":    "Der Einsatz wurde inzwischen abgerechnet.",
	"cancelled":   "Der Einsatz wurde inzwischen abgesagt.",
	"missed":      "Der Einsatz wurde als nicht stattgefunden markiert.",
	"completed":   "Der Einsatz ist bereits abgeschlossen.",
	"reassigned":  "Der Einsatz wurde einer Kollegin oder einem Kollegen übergeben.",
	"not_started": "Der Einsatz wurde noch nicht gestartet.",
	"limit":       fmt.Sprintf("Zu diesem Einsatz sind höchstens %d Anhänge möglich.", maxAttachmentsPerVisit),
}

// rejectForeignVisit answers 403, except for an employee whose own visit was
// handed to a substitute: that is a sync conflict, not a permission problem.
func rejectForeignVisit(w http.ResponseWriter, c *auth.Claims, originalEmployeeID string) {
	if !isClientAccount(c) && c.EmployeeID != "" && c.EmployeeID == originalEmployeeID {
		failSyncConflict(w, "reassigned", "visit was reassigned to a colleague")
		return
	}
	fail(w, http.StatusForbidden, "visit is not yours")
}

// validPosition accepts no position at all (GPS unavailable) or a complete,
// plausible one; half a position is a malformed request.
func validPosition(lat, lng, accuracy *float64) bool {
	if lat == nil || lng == nil {
		return lat == nil && lng == nil && accuracy == nil
	}
	return *lat >= -90 && *lat <= 90 && *lng >= -180 && *lng <= 180 && (accuracy == nil || *accuracy >= 0)
}

func scanVisit(row interface{ Scan(...any) error }) (Visit, error) {
	var item Visit
	var photos string
	err := row.Scan(&item.ID, &item.ClientID, &item.ClientName, &item.ClientStreet, &item.ClientZip,
		&item.ClientCity, &item.ClientPhone, &item.EmployeeID, &item.EmployeeName, &item.employeeFirstName,
		&item.ServiceTypeID, &item.ServiceName, &item.PlannedStart, &item.PlannedEnd,
		&item.ActualStart, &item.ActualEnd, &item.Status, &item.PriceCents, &item.Notes,
		&item.SignatureData, &photos, &item.VoiceNoteURL, &item.InvoiceID,
		&item.PublishState, &item.OriginalEmployeeID, &item.OriginalEmployeeName,
		&item.StartPositionMissing, &item.EndPositionMissing)
	if err != nil {
		return item, err
	}
	_ = json.Unmarshal([]byte(photos), &item.PhotoURLs)
	if item.PhotoURLs == nil {
		item.PhotoURLs = []string{}
	}
	return item, nil
}

// clientVisit is what a client may see of a visit: when, what and the
// carer's first name. Documentation and GPS checks stay with the care service.
type clientVisit struct {
	ID           string    `json:"id"`
	ClientID     string    `json:"clientId"`
	ClientName   string    `json:"clientName"`
	ServiceName  string    `json:"serviceName"`
	EmployeeName string    `json:"employeeName"`
	PlannedStart time.Time `json:"plannedStart"`
	PlannedEnd   time.Time `json:"plannedEnd"`
	Status       string    `json:"status"`
	PublishState string    `json:"publishState"`
}

// visitFor returns the view of v the caller may see.
func visitFor(c *auth.Claims, v Visit) any {
	if !isClientAccount(c) {
		return v
	}
	return clientVisit{
		ID: v.ID, ClientID: v.ClientID, ClientName: v.ClientName, ServiceName: v.ServiceName,
		EmployeeName: v.employeeFirstName, PlannedStart: v.PlannedStart, PlannedEnd: v.PlannedEnd,
		Status: v.Status, PublishState: v.PublishState,
	}
}

// visitScopeOK reports whether permission reaches the visit: an own scope
// covers the visits of the linked employee or client only.
func visitScopeOK(c *auth.Claims, permission, visitEmployee, visitClient string) bool {
	if !ownOnly(c, permission) {
		return true
	}
	if isClientAccount(c) {
		return c.ClientID != "" && c.ClientID == visitClient
	}
	return c.EmployeeID != "" && c.EmployeeID == visitEmployee
}

func defaultStrings(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

func atoiSafe(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
		if n > 1000000 {
			return 0
		}
	}
	return n
}

// employeeInTeamScope reports whether a team scope of permission covers the employee.
// It runs as its own query after the visit row is locked: joining employees
// into the locking SELECT would recheck a concurrently reassigned visit
// against the previous employee's row and hide it.
func (s *Server) employeeInTeamScope(r *http.Request, c *auth.Claims, permission, employeeID string) bool {
	var ok bool
	err := s.q(r).QueryRow(r.Context(),
		`SELECT EXISTS (SELECT 1 FROM employees e WHERE e.id=$1 AND `+teamScopeCond("e.team", 2)+`)`,
		append([]any{employeeID}, teamScopeParams(c, permission)...)...).Scan(&ok)
	return err == nil && ok
}
