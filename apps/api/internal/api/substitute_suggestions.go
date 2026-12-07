package api

import (
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/go-chi/chi/v5"
)

// substituteSuggestion is one possible substitute with the reasons the ranking
// put them there and the soft warnings the office should know about.
type substituteSuggestion struct {
	EmployeeID   string   `json:"employeeId"`
	EmployeeName string   `json:"employeeName"`
	Reasons      []string `json:"reasons"`
	Warnings     []string `json:"warnings"`
}

// substituteSuggestionsAnswer is the ranked list and the hint that explains an
// empty one.
type substituteSuggestionsAnswer struct {
	Items []substituteSuggestion `json:"items"`
	Hint  string                 `json:"hint"`
}

// substituteSuggestions ranks the employees who can cover a visit: preferred
// first, then those who already worked for the client (more visits first), then
// the rest. An excluded employee never appears.
func (s *Server) substituteSuggestions(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid visit id")
		return
	}
	answer, refusal := s.env(r).substituteSuggestions(id)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, answer)
}

func (e actionEnv) substituteSuggestions(id string) (substituteSuggestionsAnswer, *actionError) {
	c := e.Claims
	if !can(c, "einsaetze.umplanen") {
		return substituteSuggestionsAnswer{}, refuse(http.StatusForbidden, "not allowed for this role")
	}
	var (
		currentID, clientID, currentTeam, currentQuals string
		start, end, day                                time.Time
		wanted                                         bool
		preferred, excluded                            []string
	)
	err := e.Q.QueryRow(e.Ctx, `
		SELECT v.employee_id::text, v.client_id::text, e.team, e.qualifications::text,
		       v.planned_start, v.planned_end, v.planned_start::date,
		       cl.substitute_wanted,
		       ARRAY(SELECT x::text FROM unnest(cl.preferred_employee_ids) x),
		       ARRAY(SELECT x::text FROM unnest(cl.excluded_employee_ids) x)
		FROM visits v JOIN employees e ON e.id=v.employee_id JOIN clients cl ON cl.id=v.client_id
		WHERE v.tenant_id=$1 AND v.id=$2`, c.TenantID, id).
		Scan(&currentID, &clientID, &currentTeam, &currentQuals, &start, &end, &day, &wanted, &preferred, &excluded)
	if err != nil {
		return substituteSuggestionsAnswer{}, refuse(http.StatusNotFound, "visit not found")
	}
	if !canManageTeam(c, "einsaetze.umplanen", currentTeam, currentID) {
		return substituteSuggestionsAnswer{}, refuse(http.StatusForbidden, "visit belongs to another team")
	}
	if !wanted {
		return substituteSuggestionsAnswer{Items: []substituteSuggestion{}, Hint: "Kunde wünscht keine Vertretung"}, nil
	}

	args := []any{c.TenantID, day.Format(dayLayout), currentID, excluded, clientID, start, end, id}
	where := `e.tenant_id=$1 AND e.active AND e.archived_at IS NULL
		AND (e.exit_date IS NULL OR e.exit_date >= $2::date)
		AND e.id <> $3::uuid
		AND e.id::text <> ALL($4::text[])
		AND NOT EXISTS (SELECT 1 FROM visits o WHERE o.tenant_id=e.tenant_id AND o.employee_id=e.id
			AND o.id<>$8::uuid AND o.status IN ('planned','in_progress','completed')
			AND o.planned_start < $7 AND o.planned_end > $6)
		AND NOT EXISTS (SELECT 1 FROM absences a WHERE a.tenant_id=e.tenant_id AND a.employee_id=e.id
			AND a.status='approved' AND a.start_date <= $2::date AND a.end_date >= $2::date)`
	if scopeOf(c, "einsaetze.umplanen") == ScopeTeam {
		where += " AND " + teamScopeCond("e.team", "e.id", len(args)+1)
		args = append(args, teamScopeParams(c, "einsaetze.umplanen")...)
	}
	// $5 is the client whose completed visits count as prior acquaintance.
	// $6 is the visit itself, so a candidate already on it is no conflict.
	rows, err := e.Q.Query(e.Ctx, `
		SELECT e.id::text, e.first_name || ' ' || e.last_name, e.qualifications::text,
		       COALESCE((SELECT count(*) FROM visits cv WHERE cv.tenant_id=e.tenant_id AND cv.client_id=$5
		                 AND cv.employee_id=e.id AND cv.status='completed'),0)
		FROM employees e WHERE `+where+` ORDER BY e.last_name, e.first_name`, args...)
	if err != nil {
		return substituteSuggestionsAnswer{}, refuse(http.StatusInternalServerError, "could not load substitutes")
	}
	defer rows.Close()

	preferredSet := make(map[string]bool, len(preferred))
	for _, id := range preferred {
		preferredSet[id] = true
	}
	type candidate struct {
		id, name, qualifications string
		known                    int
	}
	people := make([]candidate, 0, 16)
	for rows.Next() {
		var c candidate
		if err := rows.Scan(&c.id, &c.name, &c.qualifications, &c.known); err != nil {
			return substituteSuggestionsAnswer{}, refuse(http.StatusInternalServerError, "could not read substitutes")
		}
		people = append(people, c)
	}
	if err := rows.Err(); err != nil {
		return substituteSuggestionsAnswer{}, refuse(http.StatusInternalServerError, "could not read substitutes")
	}
	rows.Close()

	type ranked struct {
		substituteSuggestion
		preferred bool
		known     int
		warned    bool
	}
	candidates := make([]ranked, 0, len(people))
	for _, person := range people {
		conflicts, warnings, err := e.visitMoveConflicts(substituteWho, person.id, id, start, end, day, currentQuals, person.qualifications)
		if err != nil {
			return substituteSuggestionsAnswer{}, refuse(http.StatusInternalServerError, "could not check substitutes")
		}
		if len(conflicts) > 0 {
			continue
		}
		candidate := ranked{substituteSuggestion: substituteSuggestion{
			EmployeeID: person.id, EmployeeName: person.name, Reasons: []string{}, Warnings: warnings,
		}, known: person.known, warned: len(warnings) > 0}
		candidate.preferred = preferredSet[person.id]
		if candidate.preferred {
			candidate.Reasons = append(candidate.Reasons, "bevorzugt")
		}
		if candidate.known > 0 {
			candidate.Reasons = append(candidate.Reasons, fmt.Sprintf("war %d-mal bei diesem Kunden", candidate.known))
		}
		candidates = append(candidates, candidate)
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.preferred != b.preferred {
			return a.preferred
		}
		// Preferred first; among them and among the rest the order is warning,
		// then name. Only the known group sorts by the number of visits first.
		if !a.preferred && a.known != b.known {
			return a.known > b.known
		}
		if a.warned != b.warned {
			return !a.warned
		}
		return a.EmployeeName < b.EmployeeName
	})
	items := make([]substituteSuggestion, 0, len(candidates))
	for _, candidate := range candidates {
		items = append(items, candidate.substituteSuggestion)
	}
	hint := ""
	if len(items) == 0 {
		hint = "Keine Vertretung verfügbar"
	}
	return substituteSuggestionsAnswer{Items: items, Hint: hint}, nil
}

// markClientInformed records that the office telephoned a client about a
// substitute. The hint disappears from the plan once it is set.
func (s *Server) markClientInformed(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid visit id")
		return
	}
	item, refusal := s.env(r).markClientInformed(id)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, visitFor(claimsFrom(r.Context()), item))
}

func (e actionEnv) markClientInformed(id string) (Visit, *actionError) {
	c := e.Claims
	if !can(c, "einsaetze.umplanen") {
		return Visit{}, refuse(http.StatusForbidden, "not allowed for this role")
	}
	var employeeID, team string
	if err := e.Q.QueryRow(e.Ctx, `
		SELECT v.employee_id::text, e.team FROM visits v JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND v.id=$2`, c.TenantID, id).Scan(&employeeID, &team); err != nil {
		return Visit{}, refuse(http.StatusNotFound, "visit not found")
	}
	if !canManageTeam(c, "einsaetze.umplanen", team, employeeID) {
		return Visit{}, refuse(http.StatusForbidden, "visit belongs to another team")
	}
	if _, err := e.Q.Exec(e.Ctx, `
		UPDATE visits SET client_informed_at=COALESCE(client_informed_at, now())
		WHERE tenant_id=$1 AND id=$2`, c.TenantID, id); err != nil {
		return Visit{}, refuse(http.StatusInternalServerError, "could not mark the client informed")
	}
	e.audit("client_informed", "visit", id, nil, map[string]any{"clientInformed": true})
	return e.loadVisit(id)
}
