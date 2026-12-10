package api

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// A double staffing (openspec change "doppelbesetzung") is two series that
// share staffing_pair_id, one per carer. Every row keeps exactly one carer, so
// everything that runs per carer needs no change. The helpers here keep the
// two series together.

const sameCarersMessage = "Bitte zwei verschiedene Betreuungskräfte wählen"

// partnerLateralSQL joins the partner of series a: the other active series of
// its pair that runs inside [lo, hi]. lo and hi are SQL date expressions.
func partnerLateralSQL(lo, hi string) string {
	return `
	LEFT JOIN LATERAL (
		SELECT p.id, p.employee_id, pe.first_name || ' ' || pe.last_name AS name
		FROM assignments p JOIN employees pe ON pe.id=p.employee_id
		WHERE a.staffing_pair_id IS NOT NULL AND p.tenant_id=a.tenant_id AND p.staffing_pair_id=a.staffing_pair_id
		  AND p.id<>a.id AND p.active
		  AND p.valid_from <= ` + hi + ` AND COALESCE(p.valid_to, 'infinity'::date) >= ` + lo + `
		ORDER BY COALESCE(p.valid_to, 'infinity'::date) DESC LIMIT 1
	) partner ON true`
}

// partnerColumnsSQL are the staffing columns appended to a select that joins
// partnerLateralSQL: the pair, the partner's carer and name, and whether the
// second seat of a running series is open.
const partnerColumnsSQL = `a.staffing_pair_id::text, partner.employee_id::text, partner.name,
	(a.staffing_pair_id IS NOT NULL AND partner.id IS NULL AND a.active
	 AND COALESCE(a.valid_to, 'infinity'::date) >= current_date)`

// partnerOf returns the active partner of series id, or nil while the seat is
// open or the series has no pair. It locks the rows of the pair, so two
// requests cannot fill the second seat twice.
func (s *Server) partnerOf(r *http.Request, id string) (*Assignment, error) {
	c := claimsFrom(r.Context())
	var partnerID string
	err := s.q(r).QueryRow(r.Context(), `
		SELECT p.id::text FROM assignments a
		JOIN assignments p ON p.tenant_id=a.tenant_id AND p.staffing_pair_id=a.staffing_pair_id AND p.id<>a.id AND p.active
		     AND COALESCE(p.valid_to, 'infinity'::date) >= GREATEST(a.valid_from, current_date)
		WHERE a.tenant_id=$1 AND a.id=$2
		ORDER BY COALESCE(p.valid_to, 'infinity'::date) DESC LIMIT 1 FOR UPDATE OF p`, c.TenantID, id).Scan(&partnerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	partner, err := scanAssignment(s.q(r).QueryRow(r.Context(), assignmentSelect+" WHERE a.tenant_id=$1 AND a.id=$2", c.TenantID, partnerID))
	if err != nil {
		return nil, err
	}
	return &partner, nil
}

func (s *Server) employeeName(r *http.Request, id string) string {
	var name string
	_ = s.q(r).QueryRow(r.Context(), `SELECT first_name || ' ' || last_name FROM employees WHERE tenant_id=$1 AND id=$2`,
		claimsFrom(r.Context()).TenantID, id).Scan(&name)
	return name
}

// newPairID draws the identifier two series share.
func (s *Server) newPairID(r *http.Request) (string, error) {
	var id string
	err := s.q(r).QueryRow(r.Context(), `SELECT gen_random_uuid()::text`).Scan(&id)
	return id, err
}

// sharedMatches reports whether the partner series already has the shared
// fields of req; a partner that matches is left alone, so its visits and what
// was changed on them stay.
func (a Assignment) sharedMatches(req assignmentRequest) bool {
	validTo := ""
	if req.ValidTo != nil {
		validTo = *req.ValidTo
	}
	p, _ := req.pattern()
	anchorWeek := ""
	if !p.Anchor.IsZero() {
		anchorWeek = p.Anchor.Format(dayLayout)
	}
	return a.ClientID == req.ClientID && a.ServiceTypeID == req.ServiceTypeID && a.Weekday == p.weekdayColumn() &&
		a.StartTime == req.StartTime && a.EndTime == req.EndTime && a.IntervalWeeks == p.IntervalWeeks &&
		a.AnchorWeek == anchorWeek && a.ValidFrom == parseDateOrToday(req.ValidFrom).Format(dayLayout) &&
		a.ValidTo == validTo && a.Active == req.Active && a.Notes == req.Notes &&
		a.Pattern == p.Kind && slices.Equal(a.Weekdays, p.weekdaysList()) && a.DailyKind == p.DailyKind &&
		a.IntervalDays == p.IntervalDays && a.MonthOrdinal == p.MonthOrdinal && a.SkipHolidays == p.SkipHolidays
}

// forCarer is the request of one seat of a pair: the shared fields of req
// with the carer of that seat.
func (req assignmentRequest) forCarer(employeeID string) assignmentRequest {
	req.EmployeeID, req.SecondEmployeeID = employeeID, ""
	return req
}

// carerConflicts runs the conflict check for every seat of a pair and names the
// carer in front of each conflict, so the office sees whom it concerns. seats
// maps a carer to the series to leave out of the check ("" for a new series).
func (s *Server) carerConflicts(r *http.Request, req assignmentRequest, seats []seat) (conflicts []string, byEmployee map[string][]string, warnings map[string][]string, err error) {
	byEmployee, warnings = map[string][]string{}, map[string][]string{}
	for _, seat := range seats {
		found, soft, err := s.validateAssignment(r, req.forCarer(seat.employeeID), seat.excludeID)
		if err != nil {
			return nil, nil, nil, err
		}
		name := s.employeeName(r, seat.employeeID)
		for _, conflict := range found {
			conflicts = append(conflicts, name+": "+conflict)
		}
		if len(found) > 0 {
			byEmployee[seat.employeeID] = found
		}
		warnings[seat.employeeID] = soft
	}
	return conflicts, byEmployee, warnings, nil
}

type seat struct{ employeeID, excludeID string }

// writeCarerConflict answers 409 with the conflicts of every carer.
func writeCarerConflict(w http.ResponseWriter, conflicts []string, byEmployee, warnings map[string][]string) {
	writeGerman(w, http.StatusConflict, map[string]any{
		"error": conflicts[0], "conflicts": conflicts, "conflictsByEmployee": byEmployee, "warnings": warnings,
	})
}

// createDoubleAssignment creates the two series of a double staffing, all or
// none: a hard conflict of either carer refuses both.
func (s *Server) createDoubleAssignment(w http.ResponseWriter, r *http.Request, req assignmentRequest) {
	c := claimsFrom(r.Context())
	if req.SecondEmployeeID == req.EmployeeID {
		writeGerman(w, http.StatusBadRequest, map[string]any{"error": sameCarersMessage})
		return
	}
	second := req.forCarer(req.SecondEmployeeID)
	if !s.allowTeam(w, r, employeeTeamSQL, req.EmployeeID, "employee") || !s.assignmentInTenant(w, r, req, "") ||
		!s.allowTeam(w, r, employeeTeamSQL, second.EmployeeID, "employee") || !s.assignmentInTenant(w, r, second, "") ||
		!s.careSlotOfClient(w, r, req) {
		return
	}
	conflicts, byEmployee, warnings, err := s.carerConflicts(r, req, []seat{{req.EmployeeID, ""}, {second.EmployeeID, ""}})
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not check conflicts")
		return
	}
	if len(conflicts) > 0 {
		writeCarerConflict(w, conflicts, byEmployee, warnings)
		return
	}
	pairID, err := s.newPairID(r)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create assignment")
		return
	}
	ids := make([]string, 0, 2)
	for _, seatReq := range []assignmentRequest{req.forCarer(req.EmployeeID), second} {
		seatReq.pairID = pairID
		id, err := s.insertAssignment(r, seatReq)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not create assignment")
			return
		}
		s.ensureVisits(r, c.TenantID, id)
		s.audit(r, "create", "assignment", id, nil, seatReq)
		ids = append(ids, id)
	}
	// Read the series once both exist, so each names its partner.
	items := make([]Assignment, 0, 2)
	for _, id := range ids {
		item, _ := scanAssignment(s.q(r).QueryRow(r.Context(), assignmentSelect+" WHERE a.tenant_id=$1 AND a.id=$2", c.TenantID, id))
		items = append(items, item)
	}
	writeJSON(w, http.StatusCreated, map[string]any{"assignments": items, "warnings": warnings})
}

// secondEmployeeRequest names the carer of the open seat of a series.
type secondEmployeeRequest struct {
	EmployeeID string `json:"employeeId"`
	ValidFrom  string `json:"validFrom"`
}

// addSecondEmployee fills the open seat of a double staffing, or makes a
// single series a double one, with a partner series that has the shared
// fields of the series from the later of its start and today (or validFrom).
func (s *Server) addSecondEmployee(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	var in secondEmployeeRequest
	if err := decode(r, &in); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "assignment not found")
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `SELECT 1 FROM assignments WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, c.TenantID, id); err != nil {
		fail(w, http.StatusInternalServerError, "could not lock assignment")
		return
	}
	if !s.allowTeam(w, r, assignmentTeamSQL, id, "assignment") {
		return
	}
	own, err := scanAssignment(s.q(r).QueryRow(r.Context(), assignmentSelect+" WHERE a.tenant_id=$1 AND a.id=$2", c.TenantID, id))
	if err != nil {
		fail(w, http.StatusNotFound, "assignment not found")
		return
	}
	if !own.Active {
		fail(w, http.StatusConflict, "an ended series cannot get a second carer")
		return
	}
	partner, err := s.partnerOf(r, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the staffing pair")
		return
	}
	if partner != nil {
		writeGerman(w, http.StatusConflict, map[string]any{"error": "Die Doppelbesetzung hat schon zwei Kräfte"})
		return
	}
	if in.EmployeeID == own.EmployeeID {
		writeGerman(w, http.StatusBadRequest, map[string]any{"error": sameCarersMessage})
		return
	}
	validFrom := parseDateOrToday(own.ValidFrom)
	if now := truncateDay(time.Now()); validFrom.Before(now) {
		validFrom = now
	}
	if in.ValidFrom != "" {
		if given, err := parseDate(in.ValidFrom); err != nil || given.Format(dayLayout) < own.ValidFrom {
			fail(w, http.StatusBadRequest, "validFrom must not lie before the series starts")
			return
		} else {
			validFrom = given
		}
	}
	req := assignmentRequest{
		ClientID: own.ClientID, EmployeeID: in.EmployeeID, ServiceTypeID: own.ServiceTypeID, Weekday: own.Weekday,
		StartTime: own.StartTime, EndTime: own.EndTime, ValidFrom: validFrom.Format(dayLayout), Active: true,
		Notes: own.Notes, IntervalWeeks: own.IntervalWeeks, AnchorWeek: own.AnchorWeek, CareSlotID: own.CareSlotID,
	}
	if own.ValidTo != "" {
		req.ValidTo = &own.ValidTo
	}
	if !s.allowTeam(w, r, employeeTeamSQL, in.EmployeeID, "employee") || !s.assignmentInTenant(w, r, req, "") {
		return
	}
	conflicts, byEmployee, warnings, err := s.carerConflicts(r, req, []seat{{in.EmployeeID, ""}})
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not check conflicts")
		return
	}
	if len(conflicts) > 0 {
		writeCarerConflict(w, conflicts, byEmployee, warnings)
		return
	}
	pairID := ""
	if own.StaffingPairID != nil {
		pairID = *own.StaffingPairID
	} else if pairID, err = s.newPairID(r); err == nil {
		_, err = s.q(r).Exec(r.Context(), `UPDATE assignments SET staffing_pair_id=$3::uuid WHERE tenant_id=$1 AND id=$2`, c.TenantID, id, pairID)
		if err == nil {
			err = s.keyPairVisits(r, id)
		}
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create the staffing pair")
		return
	}
	req.pairID = pairID
	partnerID, err := s.insertAssignment(r, req)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not create assignment")
		return
	}
	s.ensureVisits(r, c.TenantID, partnerID)
	s.audit(r, "second_employee", "assignment", id, nil, map[string]any{"partner": partnerID, "employeeId": in.EmployeeID})
	item, _ := scanAssignment(s.q(r).QueryRow(r.Context(), assignmentSelect+" WHERE a.tenant_id=$1 AND a.id=$2", c.TenantID, partnerID))
	writeJSON(w, http.StatusCreated, assignmentResponse{item, warnings[in.EmployeeID]})
}

// keyPairVisits gives the future visits of a series that just got a partner
// the key its partner series' visits will share.
func (s *Server) keyPairVisits(r *http.Request, assignmentID string) error {
	_, err := s.q(r).Exec(r.Context(), `
		UPDATE visits v SET staffing_pair_key=md5(a.staffing_pair_id::text || ':' || to_char(`+seriesDaySQL+`, 'YYYY-MM-DD'))::uuid
		FROM assignments a
		WHERE a.id=v.assignment_id AND a.tenant_id=v.tenant_id AND a.tenant_id=$1 AND a.id=$2
		  AND v.status <> 'cancelled' AND v.planned_start > now() AND v.staffing_pair_key IS NULL`,
		claimsFrom(r.Context()).TenantID, assignmentID)
	return err
}

// dissolveStaffingPair makes the series of a pair independent single series
// again; their future visits lose the shared key.
func (s *Server) dissolveStaffingPair(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "assignment not found")
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `SELECT 1 FROM assignments WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, c.TenantID, id); err != nil {
		fail(w, http.StatusInternalServerError, "could not lock assignment")
		return
	}
	if !s.allowTeam(w, r, assignmentTeamSQL, id, "assignment") {
		return
	}
	var pairID *string
	if err := s.q(r).QueryRow(r.Context(), `SELECT staffing_pair_id::text FROM assignments WHERE tenant_id=$1 AND id=$2`, c.TenantID, id).Scan(&pairID); err != nil {
		fail(w, http.StatusNotFound, "assignment not found")
		return
	}
	if pairID == nil {
		fail(w, http.StatusConflict, "the series has no staffing pair")
		return
	}
	partner, err := s.partnerOf(r, id)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the staffing pair")
		return
	}
	if partner != nil && !s.allowTeam(w, r, assignmentTeamSQL, partner.ID, "assignment") {
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `
		UPDATE visits SET staffing_pair_key=NULL
		WHERE tenant_id=$1 AND status <> 'cancelled' AND planned_start > now()
		  AND assignment_id IN (SELECT id FROM assignments WHERE tenant_id=$1 AND staffing_pair_id=$2::uuid)`, c.TenantID, *pairID); err != nil {
		fail(w, http.StatusInternalServerError, "could not dissolve the staffing pair")
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `UPDATE assignments SET staffing_pair_id=NULL WHERE tenant_id=$1 AND staffing_pair_id=$2::uuid`, c.TenantID, *pairID); err != nil {
		fail(w, http.StatusInternalServerError, "could not dissolve the staffing pair")
		return
	}
	s.audit(r, "dissolve_staffing_pair", "assignment", id, nil, map[string]any{"staffingPairId": *pairID})
	w.WriteHeader(http.StatusNoContent)
}

// carersOfPair lists the carers of a pair for the conflict text of a change.
func carersOfPair(names ...string) string {
	return strings.Join(slices.DeleteFunc(names, func(n string) bool { return n == "" }), " und ")
}
