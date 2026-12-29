package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// CareLevelEntry is a Pflegegrad and its first day, null while not known. It
// holds until the day before the next entry.
type CareLevelEntry struct {
	ID        string  `json:"id"`
	ClientID  string  `json:"clientId"`
	CareLevel int     `json:"careLevel"`
	ValidFrom *string `json:"validFrom"`
}

type careLevelRequest struct {
	CareLevel *int   `json:"careLevel"`
	ValidFrom string `json:"validFrom"`
}

const careLevelSelect = `
	SELECT id::text, client_id::text, care_level, to_char(valid_from,'YYYY-MM-DD') FROM client_care_levels`

func (s *Server) listCareLevels(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	clientID := chi.URLParam(r, "id")
	if !mustUUID(clientID) || (ownOnly(c, "klienten.lesen") && c.ClientID != clientID) || !s.clientExists(r, clientID) {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	items, err := s.env(r).careLevels(clientID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load care levels")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

// careLevels are the entries of the client, newest first and the one without
// a first day last.
func (e actionEnv) careLevels(clientID string) ([]CareLevelEntry, error) {
	rows, err := e.Q.Query(e.Ctx, careLevelSelect+`
		WHERE tenant_id=$1 AND client_id=$2 ORDER BY valid_from DESC NULLS LAST`, e.Claims.TenantID, clientID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[CareLevelEntry])
}

func (s *Server) createCareLevel(w http.ResponseWriter, r *http.Request) {
	s.writeCareLevel(w, r, http.StatusCreated)
}

func (s *Server) updateCareLevel(w http.ResponseWriter, r *http.Request) {
	s.writeCareLevel(w, r, http.StatusOK)
}

func (s *Server) writeCareLevel(w http.ResponseWriter, r *http.Request, status int) {
	var req careLevelRequest
	if decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	fields := fieldErrors{}
	fields.ensure(req.CareLevel != nil && *req.CareLevel >= 0 && *req.CareLevel <= 5, "careLevel", "out_of_range")
	day, err := parseOptionalDate(&req.ValidFrom)
	fields.ensure(err == nil, "validFrom", "invalid")
	if len(fields) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "validation failed", "fields": fields})
		return
	}
	e, clientID := s.env(r), chi.URLParam(r, "id")
	if _, refusal := e.lockClient(clientID); refusal != nil {
		refusal.write(w)
		return
	}
	item, refusal := e.saveCareLevel(clientID, chi.URLParam(r, "entryId"), *req.CareLevel, day, "validFrom")
	if refusal == nil {
		refusal = e.repeatCareLevel(clientID)
	}
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, status, item)
}

func (s *Server) deleteCareLevel(w http.ResponseWriter, r *http.Request) {
	e, clientID, id := s.env(r), chi.URLParam(r, "id"), chi.URLParam(r, "entryId")
	_, refusal := e.lockClient(clientID)
	if refusal == nil {
		refusal = e.removeCareLevel(clientID, id)
	}
	if refusal == nil {
		refusal = e.repeatCareLevel(clientID)
	}
	if refusal != nil {
		refusal.write(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (e actionEnv) removeCareLevel(clientID, id string) *actionError {
	before, refusal := e.careLevel(clientID, id)
	if refusal != nil {
		return refusal
	}
	entries, err := e.careLevels(clientID)
	if err != nil {
		return refuse(http.StatusInternalServerError, "could not load care levels")
	}
	if len(entries) == 1 {
		return refuse(http.StatusConflict, "the last care level cannot be deleted")
	}
	if _, err := e.Q.Exec(e.Ctx, `DELETE FROM client_care_levels WHERE tenant_id=$1 AND id=$2`, e.Claims.TenantID, id); err != nil {
		return refuse(http.StatusInternalServerError, "could not delete care level")
	}
	e.audit("delete", "client_care_level", id, before, nil)
	return nil
}

func (e actionEnv) careLevel(clientID, id string) (CareLevelEntry, *actionError) {
	if !mustUUID(id) {
		return CareLevelEntry{}, refuse(http.StatusNotFound, "care level not found")
	}
	rows, err := e.Q.Query(e.Ctx, careLevelSelect+` WHERE tenant_id=$1 AND client_id=$2 AND id=$3`, e.Claims.TenantID, clientID, id)
	if err != nil {
		return CareLevelEntry{}, refuse(http.StatusInternalServerError, "could not load care level")
	}
	entry, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[CareLevelEntry])
	if errors.Is(err, pgx.ErrNoRows) {
		return entry, refuse(http.StatusNotFound, "care level not found")
	}
	if err != nil {
		return entry, refuse(http.StatusInternalServerError, "could not load care level")
	}
	return entry, nil
}

// saveCareLevel adds an entry (id empty) or corrects one. The caller holds the
// lock on the client. A second entry on the same day is refused on field.
func (e actionEnv) saveCareLevel(clientID, id string, level int, day *time.Time, field string) (CareLevelEntry, *actionError) {
	var before *CareLevelEntry
	if id != "" {
		entry, refusal := e.careLevel(clientID, id)
		if refusal != nil {
			return entry, refusal
		}
		before = &entry
	}
	var taken int
	err := e.Q.QueryRow(e.Ctx, `SELECT care_level FROM client_care_levels
		WHERE tenant_id=$1 AND client_id=$2 AND valid_from IS NOT DISTINCT FROM $3::date AND id::text <> $4`,
		e.Claims.TenantID, clientID, day, id).Scan(&taken)
	if err == nil {
		return CareLevelEntry{}, refuseCareLevelDay(field, taken, day)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return CareLevelEntry{}, refuse(http.StatusInternalServerError, "could not check care levels")
	}
	action := "update"
	if id == "" {
		action = "create"
		err = e.Q.QueryRow(e.Ctx, `INSERT INTO client_care_levels (tenant_id, client_id, care_level, valid_from)
			VALUES ($1,$2,$3,$4) RETURNING id::text`, e.Claims.TenantID, clientID, level, day).Scan(&id)
	} else {
		_, err = e.Q.Exec(e.Ctx, `UPDATE client_care_levels SET care_level=$3, valid_from=$4 WHERE tenant_id=$1 AND id=$2`,
			e.Claims.TenantID, id, level, day)
	}
	if err != nil {
		return CareLevelEntry{}, refuse(http.StatusInternalServerError, "could not save care level")
	}
	saved, refusal := e.careLevel(clientID, id)
	if refusal != nil {
		return saved, refusal
	}
	if before == nil {
		e.audit(action, "client_care_level", id, nil, saved)
	} else {
		e.audit(action, "client_care_level", id, before, saved)
	}
	return saved, nil
}

func refuseCareLevelDay(field string, level int, day *time.Time) *actionError {
	message := "Ohne Beginn ist bereits Pflegegrad " + itoa(level) + " eingetragen."
	if day != nil {
		message = "Ab dem " + deDay(*day) + " ist bereits Pflegegrad " + itoa(level) + " eingetragen."
	}
	return &actionError{Status: http.StatusUnprocessableEntity, Body: map[string]any{
		"error": message, "fields": fieldErrors{field: "taken"}, "messages": map[string]string{field: message}}}
}

// changeCurrentCareLevel applies the level and first day of the client form:
// another level with a later first day is a new entry, everything else
// corrects the entry of today. It returns the level that holds today.
func (e actionEnv) changeCurrentCareLevel(clientID string, current Client, req clientRequest) (int, *time.Time, *actionError) {
	if refusal := e.applyFormCareLevel(clientID, current, req); refusal != nil {
		return 0, nil, refusal
	}
	var level int
	var since *time.Time
	err := e.Q.QueryRow(e.Ctx, `SELECT care_level, valid_from FROM client_care_level_on($1, CURRENT_DATE)`, clientID).Scan(&level, &since)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, nil, refuse(http.StatusInternalServerError, "could not load care level")
	}
	return level, since, nil
}

func (e actionEnv) applyFormCareLevel(clientID string, current Client, req clientRequest) *actionError {
	since := strings.TrimSpace(derefString(req.CareLevelSince))
	if req.CareLevel == current.CareLevel && since == derefString(formatOptionalDate(current.CareLevelSince)) {
		return nil
	}
	day, err := parseOptionalDate(&since)
	if err != nil {
		return &actionError{Status: http.StatusUnprocessableEntity, Body: map[string]any{
			"error": "validation failed", "fields": fieldErrors{"careLevelSince": "invalid"}}}
	}
	var id string
	err = e.Q.QueryRow(e.Ctx, `SELECT id::text FROM client_care_levels
		WHERE tenant_id=$1 AND client_id=$2 AND valid_from IS NOT DISTINCT FROM $3::date`,
		e.Claims.TenantID, clientID, current.CareLevelSince).Scan(&id)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return refuse(http.StatusInternalServerError, "could not load care level")
	}
	if req.CareLevel != current.CareLevel && day != nil && (current.CareLevelSince == nil || day.After(*current.CareLevelSince)) {
		id = ""
	}
	_, refusal := e.saveCareLevel(clientID, id, req.CareLevel, day, "careLevelSince")
	return refusal
}

// repeatCareLevel copies today's level to the client row, see migration 107.
func (e actionEnv) repeatCareLevel(clientID string) *actionError {
	if _, err := e.Q.Exec(e.Ctx, `
		UPDATE clients c SET care_level=COALESCE(l.care_level, 0), care_level_since=l.valid_from
		FROM (SELECT 1) one LEFT JOIN client_care_level_on($2, CURRENT_DATE) l ON true
		WHERE c.tenant_id=$1 AND c.id=$2
		  AND (c.care_level, c.care_level_since) IS DISTINCT FROM (COALESCE(l.care_level, 0), l.valid_from)`,
		e.Claims.TenantID, clientID); err != nil {
		return refuse(http.StatusInternalServerError, "could not save care level")
	}
	return nil
}
