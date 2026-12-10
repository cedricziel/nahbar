package api

import (
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
)

// The Besonderheit of the carer (openspec change einsatz-besonderheit) is the
// visit's notes: the carer writes it while the visit runs, at check-out and
// afterwards, until the team lead reviews the visit.

const (
	maxBesonderheitLength     = 500
	besonderheitLengthMessage = "Die Besonderheit darf höchstens 500 Zeichen lang sein."
)

func tooLongBesonderheit(text string) bool {
	return utf8.RuneCountInString(text) > maxBesonderheitLength
}

func failBesonderheitTooLong(w http.ResponseWriter) {
	writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
		"error": "validation failed", "fields": fieldErrors{"notes": "too_long"},
		"messages": map[string]string{"notes": besonderheitLengthMessage},
	})
}

// hideBesonderheiten drops both Besonderheiten of the visit from a view of
// someone who may see the visit but not its care documentation.
func (v *Visit) hideBesonderheiten() {
	v.Notes, v.NotesBy, v.NotesAt = "", "", nil
	v.TeamHint, v.TeamHintBy, v.TeamHintAt = "", "", nil
}

// updateVisitNotes saves, changes or clears the Besonderheit of the carer. Only
// the visit's own carer may write it, and only while it is neither unstarted,
// cancelled, reviewed, in a released month nor invoiced.
func (s *Server) updateVisitNotes(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	if !can(c, "einsaetze.durchfuehren") || isClientAccount(c) {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid visit id")
		return
	}
	var req struct {
		Notes *string `json:"notes"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if req.Notes == nil {
		failValidation(w, fieldErrors{"notes": "required"})
		return
	}
	notes := strings.TrimSpace(*req.Notes)
	if tooLongBesonderheit(notes) {
		failBesonderheitTooLong(w)
		return
	}

	var (
		employeeID, clientID, status, invoiceID, originalID, before string
		published, reviewed                                         bool
		plannedStart                                                time.Time
	)
	err := s.q(r).QueryRow(r.Context(), `
		SELECT v.employee_id::text, v.client_id::text, v.status, COALESCE(v.invoice_id::text,''),
		       COALESCE(v.original_employee_id::text,''), v.published_at IS NOT NULL, v.reviewed_at IS NOT NULL,
		       v.planned_start, v.notes
		FROM visits v
		WHERE v.tenant_id=$1 AND v.id=$2
		FOR NO KEY UPDATE OF v`, c.TenantID, id).
		Scan(&employeeID, &clientID, &status, &invoiceID, &originalID, &published, &reviewed, &plannedStart, &before)
	if err != nil || !published {
		fail(w, http.StatusNotFound, "visit not found")
		return
	}
	if employeeID != c.EmployeeID {
		rejectForeignVisit(w, c, originalID)
		return
	}
	if invoiceID != "" {
		failSyncConflict(w, "invoiced", "visit is already invoiced")
		return
	}
	if s.failIfMonthLocked(w, r, clientID, plannedStart) {
		return
	}
	switch {
	case status == "planned":
		failSyncConflict(w, "not_started", "visit is not started")
		return
	case status == "cancelled" || status == "missed":
		failSyncConflict(w, status, "visit did not take place")
		return
	case reviewed:
		failSyncConflict(w, "reviewed", "visit is already reviewed")
		return
	}

	if notes != before {
		if _, err := s.q(r).Exec(r.Context(), `
			UPDATE visits SET notes=$3,
			       notes_by=CASE WHEN $3 <> '' THEN $4::uuid END,
			       notes_at=CASE WHEN $3 <> '' THEN now() END
			WHERE tenant_id=$1 AND id=$2`, c.TenantID, id, notes, nilIfEmpty(c.UserID)); err != nil {
			failWith(w, http.StatusInternalServerError, "could not save visit notes",
				userMessage{text: "Die Besonderheit konnte nicht gespeichert werden."})
			return
		}
		s.audit(r, "update_visit_notes", "visit", id, nil, nil)
	}
	item, err := scanVisit(s.q(r).QueryRow(r.Context(), visitSelect+" WHERE v.tenant_id=$1 AND v.id=$2", c.TenantID, id))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load visit")
		return
	}
	writeJSON(w, http.StatusOK, visitFor(c, item))
}
