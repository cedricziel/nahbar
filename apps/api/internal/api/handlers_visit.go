package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

// signatureSourceSQL is where the visit's signature was given; visits signed
// before the source was recorded were signed at check-out.
const signatureSourceSQL = `CASE WHEN v.signature_data='' THEN '' ELSE COALESCE(NULLIF(v.signature_source,''),'carer_device') END`

var visitSelect = `
	SELECT v.id::text, v.client_id::text, c.first_name || ' ' || c.last_name,
	       c.street, c.zip, c.city, c.phone,
	       v.employee_id::text, e.first_name || ' ' || e.last_name, e.first_name,
	       v.service_type_id::text, s.name,
	       v.planned_start, v.planned_end, v.actual_start, v.actual_end, v.status,
	       v.price_cents, v.notes, v.signature_data, v.photo_urls::text, v.voice_note_url,
	       COALESCE(v.invoice_id::text,''),
	       ` + publishStateSQL + `, v.original_employee_id::text, oe.first_name || ' ' || oe.last_name,
	       v.actual_start IS NOT NULL AND v.start_lat IS NULL, v.actual_end IS NOT NULL AND v.end_lat IS NULL,
	       v.status_reason, v.short_notice, v.cancelled_at, v.cancelled_by, v.correction_reason, v.manual_entry, v.deviation_comment,
	       v.signed_at, ` + signatureSourceSQL + `, v.published_at, v.client_informed_at,
	       EXISTS (SELECT 1 FROM users u WHERE u.tenant_id=v.tenant_id AND u.client_id=v.client_id AND u.active),
 v.team_hint, COALESCE(v.replan_reason, ''), c.care_hints, c.contacts,
	       c.directions, c.tasks::text, c.tasks_note, c.agreements, c.health_notes::text, c.health_note,
	       ph.client_id IS NOT NULL, COALESCE(` + strings.ReplaceAll(photoVersionSQL, "p.", "ph.") + `, ''),
	       COALESCE(nu.name, ''), v.notes_at, COALESCE(hu.name, ''), v.team_hint_at, e.team, v.reviewed_at, COALESCE(ru.name, ''),
	       ` + partnerVisitColumns + `
	FROM visits v
	JOIN clients c ON c.id=v.client_id
	JOIN employees e ON e.id=v.employee_id
	JOIN service_types s ON s.id=v.service_type_id
	LEFT JOIN employees oe ON oe.id=v.original_employee_id
	LEFT JOIN client_photos ph ON ph.tenant_id=v.tenant_id AND ph.client_id=v.client_id
	LEFT JOIN users nu ON nu.tenant_id=v.tenant_id AND nu.id=v.notes_by
	LEFT JOIN users hu ON hu.tenant_id=v.tenant_id AND hu.id=v.team_hint_by
	LEFT JOIN users ru ON ru.tenant_id=v.tenant_id AND ru.id=v.reviewed_by` + partnerVisitSQL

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
	// Why the visit ran more than maxUncommentedDeviation off its plan.
	DeviationComment string `json:"deviationComment"`
}

func (s *Server) listVisits(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if !can(c, "einsaetze.lesen") {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	filters := newListFilters(r)
	day, hasDay := filters.date("date")
	from, hasFrom := filters.date("from")
	to, hasTo := filters.date("to")
	status := filters.oneOf("status", "all", "planned", "in_progress", "completed", "missed", "cancelled")
	employeeID, clientID := filters.uuid("employeeId"), filters.uuid("clientId")
	limit := filters.limit("limit", 500, 2000)
	if filters.refused(w) {
		return
	}
	ownClient := ownOnly(c, "einsaetze.lesen") && isClientAccount(c)
	ownStaff := ownOnly(c, "einsaetze.lesen") && !isClientAccount(c)
	where := []string{"v.tenant_id=$1"}
	args := []any{c.TenantID}
	if ownClient {
		args = append(args, c.ClientID)
		where = append(where, "v.client_id=$"+itoa(len(args)), "v.published_at IS NOT NULL", boundVisitSQL)
	}
	if ownStaff {
		args = append(args, ownEmployeeID(c))
		where = append(where, "v.employee_id=$"+itoa(len(args)), "v.published_at IS NOT NULL", boundVisitSQL)
	}
	if scopeOf(c, "einsaetze.lesen") == ScopeTeam {
		where = append(where, teamScopeCond("e.team", "e.id", len(args)+1))
		args = append(args, teamScopeParams(c, "einsaetze.lesen")...)
	}
	if hasDay {
		args = append(args, day, day.AddDate(0, 0, 1))
		where = append(where, fmt.Sprintf("v.planned_start >= $%d AND v.planned_start < $%d", len(args)-1, len(args)))
	}
	if hasFrom || hasTo {
		if !hasFrom {
			from = to
		}
		if !hasTo {
			to = from
		}
		args = append(args, from, to.AddDate(0, 0, 1))
		where = append(where, fmt.Sprintf("v.planned_start >= $%d AND v.planned_start < $%d", len(args)-1, len(args)))
	}
	if status != "" && status != "all" {
		args = append(args, status)
		where = append(where, "v.status=$"+itoa(len(args)))
	}
	if employeeID != "" && !ownStaff {
		args = append(args, employeeID)
		where = append(where, "v.employee_id=$"+itoa(len(args)))
	}
	if clientID != "" && !ownClient {
		args = append(args, clientID)
		where = append(where, "v.client_id=$"+itoa(len(args)))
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
	if !can(c, "einsaetze.lesen") {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid visit id")
		return
	}
	item, err := scanVisit(s.q(r).QueryRow(r.Context(),
		visitSelect+" WHERE v.tenant_id=$1 AND v.id=$2 AND "+teamScopeCond("e.team", "e.id", 3),
		append([]any{c.TenantID, id}, teamScopeParams(c, "einsaetze.lesen")...)...))
	if err != nil {
		fail(w, http.StatusNotFound, "visit not found")
		return
	}
	if !visitScopeOK(c, "einsaetze.lesen", item.EmployeeID, item.ClientID) {
		fail(w, http.StatusForbidden, "visit is not yours")
		return
	}
	if ownOnly(c, "einsaetze.lesen") && (item.PublishState == "draft" || item.ReplanReason != "") {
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
		plannedStart                                        time.Time
	)
	// The row lock lasts until the request commits, so a handover to a
	// substitute cannot land between this authorisation and the write below.
	err := s.q(r).QueryRow(r.Context(), `
		SELECT v.employee_id::text, v.client_id::text, v.status, COALESCE(v.invoice_id::text,''),
		       COALESCE(v.original_employee_id::text,''), v.published_at IS NOT NULL, v.planned_start
		FROM visits v
		WHERE v.tenant_id=$1 AND v.id=$2
		FOR NO KEY UPDATE OF v`, c.TenantID, id).
		Scan(&employeeID, &clientID, &status, &invoiceID, &originalID, &published, &plannedStart)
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
	if s.failIfMonthLocked(w, r, clientID, plannedStart) {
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
	writeJSON(w, http.StatusOK, visitFor(c, item))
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
	req.Notes = strings.TrimSpace(req.Notes)
	if tooLongBesonderheit(req.Notes) {
		failBesonderheitTooLong(w)
		return
	}

	var (
		employeeID, clientID, status, invoiceID, originalID string
		actualStart                                         *time.Time
		plannedStart, plannedEnd                            time.Time
		published                                           bool
	)
	err := s.q(r).QueryRow(r.Context(), `
		SELECT v.employee_id::text, v.client_id::text, v.status, COALESCE(v.invoice_id::text,''),
		       COALESCE(v.original_employee_id::text,''), v.actual_start, v.planned_start, v.planned_end,
		       v.published_at IS NOT NULL
		FROM visits v
		WHERE v.tenant_id=$1 AND v.id=$2
		FOR NO KEY UPDATE OF v`, c.TenantID, id).
		Scan(&employeeID, &clientID, &status, &invoiceID, &originalID, &actualStart, &plannedStart, &plannedEnd, &published)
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
	if s.failIfMonthLocked(w, r, clientID, plannedStart) {
		return
	}
	if invoiceID != "" {
		failSyncConflict(w, "invoiced", "visit is already invoiced")
		return
	}
	if status != "in_progress" {
		if status == "completed" {
			item, _ := scanVisit(s.q(r).QueryRow(r.Context(), visitSelect+" WHERE v.tenant_id=$1 AND v.id=$2", c.TenantID, id))
			writeJSON(w, http.StatusOK, visitFor(c, item))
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
	deviationComment := strings.TrimSpace(req.DeviationComment)
	if actualStart != nil && deviationComment == "" {
		if minutes := deviationMinutes(end.Sub(*actualStart), plannedEnd.Sub(plannedStart)); minutes > maxUncommentedDeviation {
			failDeviationComment(w, minutes)
			return
		}
	}
	photos, _ := json.Marshal(defaultStrings(req.PhotoURLs))
	_, err = s.q(r).Exec(r.Context(), `
		UPDATE visits SET status='completed', actual_end=$1, end_lat=$2, end_lng=$3, end_accuracy=$4,
		       notes=CASE WHEN $5 <> '' THEN $5 ELSE notes END,
		       notes_by=CASE WHEN $5 <> '' THEN $13::uuid ELSE notes_by END,
		       notes_at=CASE WHEN $5 <> '' THEN $1 ELSE notes_at END,
		       signature_data=CASE WHEN $6 <> '' THEN $6 ELSE signature_data END,
		       signed_at=CASE WHEN $6 <> '' THEN $1 ELSE signed_at END,
		       signature_source=CASE WHEN $6 <> '' THEN 'carer_device' ELSE signature_source END,
		       photo_urls=CASE WHEN $7::jsonb <> '[]'::jsonb THEN $7::jsonb ELSE photo_urls END,
		       voice_note_url=CASE WHEN $8 <> '' THEN $8 ELSE voice_note_url END,
		       deviation_comment=$12,
		       price_cents=CASE WHEN price_cents=0 THEN
		           service_price_at(service_type_id, $11::date)
		           ELSE price_cents END
		WHERE tenant_id=$9 AND id=$10 AND status='in_progress'`,
		end, req.Lat, req.Lng, req.Accuracy, req.Notes, req.SignatureData, string(photos), req.VoiceNoteURL,
		c.TenantID, id, plannedStart.In(time.Local).Format(dayLayout), deviationComment, nilIfEmpty(c.UserID))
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
	writeJSON(w, http.StatusOK, visitFor(c, item))
}

// maxUncommentedDeviation is how many whole minutes a visit may run over or
// under its plan before check-out needs a comment. The field app applies the
// same whole-minute rule.
const maxUncommentedDeviation = 30

// deviationMinutes is how many whole minutes the actual duration is off the
// planned one, either way.
func deviationMinutes(actual, planned time.Duration) int {
	return int((actual - planned).Abs() / time.Minute)
}

// failDeviationComment is the 422 for a check-out that needs a comment on its
// deviation; the field app asks for it before queueing, so a queued check-out
// only meets this when the visit was changed meanwhile.
func failDeviationComment(w http.ResponseWriter, minutes int) {
	writeGerman(w, http.StatusUnprocessableEntity, map[string]any{
		"error":  fmt.Sprintf("Der Einsatz weicht um %d Minuten von der Planzeit ab. Bitte einen Kommentar zur Abweichung angeben.", minutes),
		"reason": "deviation_comment_required",
		"fields": fieldErrors{"deviationComment": "required"},
	})
}

// failIfMonthLocked answers a request from a device with the conflict "locked"
// when the visit's month was released for billing, and says so. A check-in or
// check-out, even one queued offline, does not change a released month.
func (s *Server) failIfMonthLocked(w http.ResponseWriter, r *http.Request, clientID string, plannedStart time.Time) bool {
	locked, err := s.env(r).monthIsLocked(clientID, plannedStart)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not check the month")
		return true
	}
	if locked {
		failSyncConflict(w, "locked", "month is locked")
	}
	return locked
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
	"locked":      "Der Monat wurde inzwischen zur Abrechnung freigegeben.",
	"limit":       fmt.Sprintf("Zu diesem Einsatz sind höchstens %d Anhänge möglich.", maxAttachmentsPerVisit),
	"reviewed":    "Der Einsatz ist bereits geprüft.",
}

// rejectForeignVisit answers 403, except for an employee whose own visit was
// handed to a substitute: that is a sync conflict, not a permission problem.
func rejectForeignVisit(w http.ResponseWriter, c *Caller, originalEmployeeID string) {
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
	var photos, tasks, healthNotes string
	var partnerID, partnerFirst, partnerLast *string
	err := row.Scan(&item.ID, &item.ClientID, &item.ClientName, &item.ClientStreet, &item.ClientZip,
		&item.ClientCity, &item.ClientPhone, &item.EmployeeID, &item.EmployeeName, &item.employeeFirstName,
		&item.ServiceTypeID, &item.ServiceName, &item.PlannedStart, &item.PlannedEnd,
		&item.ActualStart, &item.ActualEnd, &item.Status, &item.PriceCents, &item.Notes,
		&item.SignatureData, &photos, &item.VoiceNoteURL, &item.InvoiceID,
		&item.PublishState, &item.OriginalEmployeeID, &item.OriginalEmployeeName,
		&item.StartPositionMissing, &item.EndPositionMissing,
		&item.StatusReason, &item.ShortNotice, &item.CancelledAt, &item.CancelledBy, &item.CorrectionReason, &item.ManualEntry, &item.DeviationComment,
		&item.SignedAt, &item.SignatureSource, &item.PublishedAt, &item.ClientInformedAt, &item.ClientHasApp, &item.TeamHint, &item.ReplanReason, &item.careHints, &item.clientContacts,
		&item.intake.Directions, &tasks, &item.intake.TasksNote, &item.intake.Agreements, &healthNotes, &item.intake.HealthNote,
		&item.ClientHasPhoto, &item.ClientPhotoVersion,
		&item.NotesBy, &item.NotesAt, &item.TeamHintBy, &item.TeamHintAt, &item.employeeTeam, &item.ReviewedAt, &item.ReviewedBy,
		&item.StaffingPairKey, &partnerID, &partnerFirst, &partnerLast, &item.PartnerMissing)
	if err != nil {
		return item, err
	}
	_ = json.Unmarshal([]byte(tasks), &item.intake.Tasks)
	_ = json.Unmarshal([]byte(healthNotes), &item.intake.HealthNotes)
	if partnerID != nil {
		item.Partner = &VisitPartner{EmployeeID: *partnerID, FirstName: derefString(partnerFirst), LastName: derefString(partnerLast)}
		item.partnerFirstName = item.Partner.FirstName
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
	// PartnerFirstName is the first name of the second carer of a
	// double-staffed visit.
	PartnerFirstName string `json:"partnerFirstName,omitempty"`
	// Signed is whether the client's signature is on the visit; the image
	// stays with the care service.
	Signed          bool       `json:"signed"`
	SignedAt        *time.Time `json:"signedAt,omitempty"`
	SignatureSource string     `json:"signatureSource"`
}

// visitFor returns the view of v the caller may see.
func visitFor(c *Caller, v Visit) any {
	if !isClientAccount(c) {
		if !canManageTeam(c, "einsaetze.hinweisen", v.employeeTeam, v.EmployeeID) {
			v.hideBesonderheiten()
		}
		ownPublished := c.EmployeeID != "" && v.EmployeeID == c.EmployeeID && v.PublishedAt != nil
		if ownOnly(c, "einsaetze.lesen") {
			v.StatusReason = "" // may be a health datum a carer has no need to know
			if !ownPublished {
				v.ClientPhone = ""
				v.TeamHint, v.TeamHintBy, v.TeamHintAt = "", "", nil
				v.ClientHasPhoto, v.ClientPhotoVersion = false, ""
			}
		}
		if ownPublished {
			return struct {
				Visit
				CareHints      string         `json:"careHints,omitempty"`
				ClientContacts []VisitContact `json:"clientContacts,omitempty"`
				VisitIntake
			}{v, v.careHints, v.clientContacts, v.intake}
		}
		return v
	}
	return clientVisit{
		ID: v.ID, ClientID: v.ClientID, ClientName: v.ClientName, ServiceName: v.ServiceName,
		EmployeeName: v.employeeFirstName, PlannedStart: v.PlannedStart, PlannedEnd: v.PlannedEnd,
		Status: v.Status, PublishState: v.PublishState, PartnerFirstName: v.partnerFirstName,
		Signed: v.SignatureData != "", SignedAt: v.SignedAt, SignatureSource: v.SignatureSource,
	}
}

// visitScopeOK reports whether permission reaches the visit: an own scope
// covers the visits of the linked employee or client only.
func visitScopeOK(c *Caller, permission, visitEmployee, visitClient string) bool {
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

// employeeInTeamScope reports whether a team scope of permission covers the employee.
// It runs as its own query after the visit row is locked: joining employees
// into the locking SELECT would recheck a concurrently reassigned visit
// against the previous employee's row and hide it.
func (s *Server) employeeInTeamScope(r *http.Request, c *Caller, permission, employeeID string) bool {
	var ok bool
	err := s.q(r).QueryRow(r.Context(),
		`SELECT EXISTS (SELECT 1 FROM employees e WHERE e.id=$1 AND `+teamScopeCond("e.team", "e.id", 2)+`)`,
		append([]any{employeeID}, teamScopeParams(c, permission)...)...).Scan(&ok)
	return err == nil && ok
}
