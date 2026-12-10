package api

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
)

const (
	maxHintLength     = 500
	hintLengthMessage = "Der Hinweis darf höchstens 500 Zeichen lang sein."
)

func (s *Server) updateVisitHint(w http.ResponseWriter, r *http.Request) {
	const permission = "einsaetze.hinweisen"
	c := claimsFrom(r.Context())
	if isClientAccount(c) {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid visit id")
		return
	}
	if !s.lockRow(w, r, "visits", id, "visit") {
		return
	}
	var employeeID, before string
	var archived bool
	if err := s.q(r).QueryRow(r.Context(), `
		SELECT v.employee_id::text, v.team_hint, cl.archived_at IS NOT NULL
		FROM visits v JOIN clients cl ON cl.id=v.client_id
		WHERE v.tenant_id=$1 AND v.id=$2`, c.TenantID, id).Scan(&employeeID, &before, &archived); err != nil {
		fail(w, http.StatusInternalServerError, "could not load visit")
		return
	}
	if !s.employeeInTeamScope(r, c, permission, employeeID) {
		fail(w, http.StatusForbidden, "visit belongs to another team")
		return
	}
	if archived {
		fail(w, http.StatusConflict, "an archived client is read-only")
		return
	}
	var req struct {
		Hint *string `json:"hint"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if req.Hint == nil {
		failValidation(w, fieldErrors{"hint": "required"})
		return
	}
	if utf8.RuneCountInString(*req.Hint) > maxHintLength {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error": "validation failed", "fields": fieldErrors{"hint": "too_long"},
			"messages": map[string]string{"hint": hintLengthMessage},
		})
		return
	}
	if hint := strings.TrimSpace(*req.Hint); hint != before {
		if _, err := s.q(r).Exec(r.Context(), `
			UPDATE visits SET team_hint=$3, changed=(changed OR published_at IS NOT NULL),
			       team_hint_by=CASE WHEN $3 <> '' THEN $4::uuid END,
			       team_hint_at=CASE WHEN $3 <> '' THEN now() END
			WHERE tenant_id=$1 AND id=$2`, c.TenantID, id, hint, nilIfEmpty(c.UserID)); err != nil {
			failWith(w, http.StatusInternalServerError, "could not save visit hint",
				userMessage{text: "Der Einsatzhinweis konnte nicht gespeichert werden."})
			return
		}
		s.audit(r, "update_visit_hint", "visit", id, nil, nil)
	}
	w.WriteHeader(http.StatusNoContent)
}
