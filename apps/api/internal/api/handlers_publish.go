package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"matthias/api/internal/holidays"
)

// publishStateSQL derives the visit's publish state; it expects the visits
// table aliased as v.
const publishStateSQL = `CASE WHEN v.published_at IS NULL THEN 'draft' WHEN v.changed THEN 'changed' ELSE 'published' END`

type publishRequest struct {
	WeekStart string `json:"weekStart"`
}

// publishSchedule publishes every draft visit of a week and re-publishes the
// ones edited since. Team leads only touch visits of their own team.
func (s *Server) publishSchedule(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req publishRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	day, err := parseDate(req.WeekStart)
	if err != nil {
		fail(w, http.StatusBadRequest, "weekStart must be a date (YYYY-MM-DD)")
		return
	}
	weekStart := mondayOf(day).Format("2006-01-02")

	args := []any{c.TenantID, weekStart}
	team := ""
	if scopeOf(c, "dienstplan.bearbeiten") == ScopeTeam {
		team = " AND " + teamScopeCond("e.team", "e.id", len(args)+1)
		args = append(args, teamScopeParams(c, "dienstplan.bearbeiten")...)
	}
	var published, republished int
	err = s.q(r).QueryRow(r.Context(), `
		WITH target AS (
			SELECT v.id, v.published_at IS NULL AS was_draft
			FROM visits v JOIN employees e ON e.id=v.employee_id
			WHERE v.tenant_id=$1 AND v.status <> 'cancelled' AND `+boundVisitSQL+`
			  AND v.planned_start >= $2::date AND v.planned_start < $2::date + 7
			  AND (v.published_at IS NULL OR v.changed)`+team+`
		), upd AS (
			UPDATE visits SET published_at=now(), changed=false
			WHERE tenant_id=$1 AND id IN (SELECT id FROM target)
		)
		SELECT count(*) FILTER (WHERE was_draft), count(*) FILTER (WHERE NOT was_draft) FROM target`, args...).
		Scan(&published, &republished)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not publish schedule")
		return
	}
	if err := s.env(r).dropPlanReminder(mondayOf(day)); err != nil {
		fail(w, http.StatusInternalServerError, "could not publish schedule")
		return
	}
	result := map[string]any{"weekStart": weekStart, "published": published, "republished": republished}
	s.audit(r, "publish", "schedule", "", nil, result)
	writeJSON(w, http.StatusOK, result)
}

type substituteRequest struct {
	EmployeeID        string `json:"employeeId"`
	LockedMonthReason string `json:"lockedMonthReason"`
}

// visitMoveResult is the visit after a substitution or reschedule and the soft
// conflicts the office should know about.
type visitMoveResult struct {
	Visit    Visit    `json:"visit"`
	Warnings []string `json:"warnings"`
}

func (s *Server) substituteVisit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req substituteRequest
	if !mustUUID(id) || decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid visit or employee id")
		return
	}
	result, refusal := s.env(r).substituteVisit(id, req)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// substituteVisit hands a planned visit to another employee. Hard conflicts
// (overlap, approved absence) refuse the change; soft ones come back as
// warnings. The replaced employee stays on the visit as original_employee_id.
func (e actionEnv) substituteVisit(id string, req substituteRequest) (visitMoveResult, *actionError) {
	c := e.Claims
	employeeID := req.EmployeeID
	if !mustUUID(id) || !mustUUID(employeeID) {
		return visitMoveResult{}, refuse(http.StatusBadRequest, "invalid visit or employee id")
	}

	var (
		currentID, clientID, clientName, status, currentTeam string
		start, end, day                                      time.Time
		published                                            bool
		excluded                                             []string
	)
	err := e.Q.QueryRow(e.Ctx, `
		SELECT v.employee_id::text, v.client_id::text, cl.first_name || ' ' || cl.last_name, v.status, e.team,
		       v.planned_start, v.planned_end, v.planned_start::date, v.published_at IS NOT NULL,
		       ARRAY(SELECT x::text FROM unnest(cl.excluded_employee_ids) x)
		FROM visits v JOIN employees e ON e.id=v.employee_id JOIN clients cl ON cl.id=v.client_id
		WHERE v.tenant_id=$1 AND v.id=$2 FOR UPDATE OF v`, c.TenantID, id).
		Scan(&currentID, &clientID, &clientName, &status, &currentTeam, &start, &end, &day, &published, &excluded)
	if err != nil {
		return visitMoveResult{}, refuse(http.StatusNotFound, "visit not found")
	}
	if !canManageTeam(c, "einsaetze.umplanen", currentTeam, currentID) {
		return visitMoveResult{}, refuse(http.StatusForbidden, "visit belongs to another team")
	}
	lockNote, refusal := e.guardLockedMonth(clientID, start, currentTeam, currentID, req.LockedMonthReason)
	if refusal != nil {
		return visitMoveResult{}, refusal
	}
	if status != "planned" {
		return visitMoveResult{}, refuse(http.StatusConflict, "only planned visits can be reassigned")
	}
	if employeeID == currentID {
		return visitMoveResult{}, refuse(http.StatusBadRequest, "visit is already assigned to this employee")
	}

	var active bool
	var subTeam, subQuals, currentQuals, subFirstName string
	err = e.Q.QueryRow(e.Ctx, `
		SELECT e.active, e.team, e.qualifications::text, e.first_name, (SELECT qualifications::text FROM employees WHERE tenant_id=$1 AND id=$3)
		FROM employees e WHERE e.tenant_id=$1 AND e.id=$2`, c.TenantID, employeeID, currentID).
		Scan(&active, &subTeam, &subQuals, &subFirstName, &currentQuals)
	if err != nil {
		return visitMoveResult{}, refuse(http.StatusNotFound, "employee not found")
	}
	if !canManageTeam(c, "einsaetze.umplanen", subTeam, employeeID) {
		return visitMoveResult{}, refuse(http.StatusForbidden, "employee belongs to another team")
	}
	if !active {
		return visitMoveResult{}, refuse(http.StatusConflict, "substitute is not active")
	}

	conflicts, warnings, err := e.visitMoveConflicts(substituteWho, employeeID, id, start, end, day, currentQuals, subQuals)
	if err != nil {
		return visitMoveResult{}, refuse(http.StatusInternalServerError, "could not check conflicts")
	}
	if len(conflicts) > 0 {
		return visitMoveResult{}, conflictRefusal(conflicts, warnings)
	}
	if slices.Contains(excluded, employeeID) {
		warnings = append(warnings, "Der Kunde möchte diese Betreuungskraft nicht")
	}

	// The first replaced employee stays the original; handing the visit back clears it.
	if _, err := e.Q.Exec(e.Ctx, `
		UPDATE visits SET employee_id=$1,
		       original_employee_id=NULLIF(COALESCE(original_employee_id, employee_id), $1::uuid),
		       changed=(published_at IS NOT NULL), client_informed_at=NULL
		WHERE tenant_id=$2 AND id=$3`, employeeID, c.TenantID, id); err != nil {
		return visitMoveResult{}, refuse(http.StatusInternalServerError, "could not substitute visit")
	}
	if published {
		if err := e.notifyVisitChange(visitChange{
			visitID: id, clientName: clientName, fromEmployee: currentID, toEmployee: employeeID,
			fromStart: start, toStart: start, fromEnd: end, toEnd: end,
		}); err != nil {
			return visitMoveResult{}, refuse(http.StatusInternalServerError, "could not notify the employees")
		}
		if err := e.notifyClientSubstituted(clientID, subFirstName, start, id); err != nil {
			return visitMoveResult{}, refuse(http.StatusInternalServerError, "could not notify the client")
		}
	}
	e.audit("substitute", "visit", id,
		map[string]any{"employeeId": currentID},
		withLockNote(map[string]any{"employeeId": employeeID, "warnings": withoutWageAmounts(warnings)}, lockNote))
	item, refusal := e.loadVisit(id)
	if refusal != nil {
		return visitMoveResult{}, refusal
	}
	return visitMoveResult{Visit: item, Warnings: warnings}, nil
}

// mover names the employee a visit lands on in conflict messages.
type mover struct{ who, forWho string }

var (
	substituteWho = mover{"Vertretung", "die Vertretung"}
	employeeWho   = mover{"Mitarbeiter", "den Mitarbeiter"}
)

// visitMoveConflicts checks a visit landing on employeeID at start-end for
// overlap and approved absence (hard) as well as pending absence requests,
// missing qualifications and weekly hours (soft).
func (e actionEnv) visitMoveConflicts(m mover, employeeID, visitID string, start, end, day time.Time, currentQuals, subQuals string) (conflicts, warnings []string, err error) {
	conflicts, warnings = []string{}, []string{}
	c := e.Claims

	var overlaps int
	if err = e.Q.QueryRow(e.Ctx, `
		SELECT count(*) FROM visits
		WHERE tenant_id=$1 AND employee_id=$2 AND id<>$3 AND status IN ('planned','in_progress','completed')
		  AND replan_reason IS NULL
		  AND planned_start < $5 AND planned_end > $4`, c.TenantID, employeeID, visitID, start, end).Scan(&overlaps); err != nil {
		return nil, nil, err
	}
	if overlaps > 0 {
		conflicts = append(conflicts, m.who+" überschneidet sich mit einem anderen Einsatz")
	}
	exit, err := e.employeeExit(employeeID)
	if err != nil {
		return nil, nil, err
	}
	if exit != nil && day.After(*exit) {
		conflicts = append(conflicts, m.who+" ist nach dem Austritt am "+exit.Format("02.01.2006")+" nicht mehr einplanbar")
	}

	rows, err := e.Q.Query(e.Ctx, `
		SELECT type, status FROM absences
		WHERE tenant_id=$1 AND employee_id=$2 AND status IN ('approved','requested')
		  AND start_date <= $3::date AND end_date >= $3::date`, c.TenantID, employeeID, day)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	labels := map[string]string{"vacation": "Urlaub", "sick": "Krankheit", "other": "Abwesenheit"}
	for rows.Next() {
		var typ, status string
		if err = rows.Scan(&typ, &status); err != nil {
			return nil, nil, err
		}
		switch {
		case status == "approved":
			conflicts = append(conflicts, fmt.Sprintf("%s ist am %s abwesend (%s)", m.who, day.Format("02.01.2006"), labels[typ]))
		default:
			warnings = append(warnings, fmt.Sprintf("Für %s liegt am %s ein offener Antrag vor (%s)", m.forWho, day.Format("02.01.2006"), labels[typ]))
		}
	}
	if missing := missingQualifications(currentQuals, subQuals, day); len(missing) > 0 {
		warnings = append(warnings, m.who+" fehlt Qualifikation: "+strings.Join(missing, ", "))
	}
	if err = rows.Err(); err != nil {
		return nil, nil, err
	}

	if w, err := e.contractEndWarning(employeeID, &day); err != nil {
		return nil, nil, err
	} else if w != "" {
		warnings = append(warnings, w)
	}

	week := mondayOf(day)
	w, err := e.weekHoursWarning(employeeID, week, end.Sub(start).Hours(), visitWeekHoursSQL, visitID)
	if err != nil {
		return nil, nil, err
	}
	if w != "" {
		warnings = append(warnings, w)
	}
	if w, err = e.minijobVisitWarning(employeeID, visitID, start, end); err != nil {
		return nil, nil, err
	}
	if w != "" {
		warnings = append(warnings, w)
	}
	return conflicts, warnings, nil
}

// missingQualifications lists qualifications valid on day for the replaced
// employee that the substitute does not hold on that day.
func missingQualifications(current, substitute string, day time.Time) []string {
	validOn := func(raw string) []string {
		var quals []Qualification
		_ = json.Unmarshal([]byte(raw), &quals)
		date := day.Format("2006-01-02")
		names := make([]string, 0, len(quals))
		for _, q := range quals {
			if q.ValidUntil == nil || *q.ValidUntil == "" || *q.ValidUntil >= date {
				names = append(names, q.Name)
			}
		}
		return names
	}
	have := validOn(substitute)
	var missing []string
	for _, name := range validOn(current) {
		if !slices.Contains(have, name) {
			missing = append(missing, name)
		}
	}
	return missing
}

type visitCarry struct {
	Day         string
	PublishedAt *time.Time
	ClientID    string
	TeamHint    string
	// KeptHoliday marks a visit the office let take place on a holiday its
	// series skips: a binding visit there can only come from that decision.
	KeptHoliday bool
}

func (s *Server) snapshotFutureVisits(r *http.Request, tenantID, assignmentID string, previousEnd *time.Time) []visitCarry {
	rows, err := s.q(r).Query(r.Context(), `
		SELECT to_char(planned_start,'YYYY-MM-DD'), published_at, client_id::text, team_hint,
		       replan_reason IS NULL AND (SELECT a.skip_holidays FROM assignments a WHERE a.tenant_id=visits.tenant_id AND a.id=visits.assignment_id)
		FROM visits
		WHERE `+regenerableVisitsSQL+` ORDER BY id FOR UPDATE`, tenantID, assignmentID, previousEnd)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []visitCarry
	for rows.Next() {
		var v visitCarry
		var skipsHolidays bool
		if rows.Scan(&v.Day, &v.PublishedAt, &v.ClientID, &v.TeamHint, &skipsHolidays) != nil {
			continue
		}
		if day, err := time.ParseInLocation(dayLayout, v.Day, time.Local); err == nil {
			v.KeptHoliday = skipsHolidays && holidays.IsNRW(day)
		}
		if v.PublishedAt != nil || v.TeamHint != "" || v.KeptHoliday {
			out = append(out, v)
		}
	}
	return out
}

// A series edit can regenerate a visit on another day of the same week.
// Its hint follows the visit only if it still concerns the same client. The
// decision to let a holiday visit take place survives on its date, like a
// cancelled one that is not regenerated.
func (s *Server) restoreVisitState(r *http.Request, tenantID, assignmentID string, carry []visitCarry) {
	for _, v := range carry {
		if v.KeptHoliday {
			_, _ = s.q(r).Exec(r.Context(), `UPDATE visits SET replan_reason=NULL
				WHERE tenant_id=$1 AND assignment_id=$2 AND replan_reason IS NOT NULL AND planned_start::date=$3::date`,
				tenantID, assignmentID, v.Day)
		}
		if v.PublishedAt == nil && v.TeamHint == "" {
			continue
		}
		_, _ = s.q(r).Exec(r.Context(), `
			UPDATE visits SET published_at=$1, changed=($1::timestamptz IS NOT NULL),
				team_hint=CASE WHEN client_id=$5 THEN $6 ELSE team_hint END
			WHERE tenant_id=$2 AND assignment_id=$3 AND published_at IS NULL
			  AND planned_start::date BETWEEN date_trunc('week', $4::date)::date AND date_trunc('week', $4::date)::date + 6`,
			v.PublishedAt, tenantID, assignmentID, v.Day, v.ClientID, v.TeamHint)
	}
}
