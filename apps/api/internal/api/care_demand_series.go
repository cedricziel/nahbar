package api

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// Planning a care demand into series (openspec change "betreuungsbedarf"):
// the office picks employee, weekdays and start, the service proposes
// nothing on its own. The series take the rhythm of the demand, and their end
// is the start plus the duration of a visit.

// careSeriesRequest is what the office chooses. EndTime is read only for a
// demand without a duration; AnchorWeek only for a 14-day demand.
type careSeriesRequest struct {
	EmployeeID    string `json:"employeeId"`
	ServiceTypeID string `json:"serviceTypeId"`
	Weekdays      []int  `json:"weekdays"`
	StartTime     string `json:"startTime"`
	EndTime       string `json:"endTime"`
	ValidFrom     string `json:"validFrom"`
	AnchorWeek    string `json:"anchorWeek"`
}

// careClient is the part of a client the planning of its demand needs, read
// without the narrowing a role applies to client data.
type careClient struct {
	status             string
	demand             CareDemand
	preferred, exclude []string
}

func (s *Server) loadCareClient(r *http.Request, id string) (careClient, error) {
	var c careClient
	err := s.q(r).QueryRow(r.Context(), `
		SELECT c.status, c.care_visits, c.care_interval_weeks, c.care_minutes, c.care_service_type_id::text, st.active,
		       ARRAY(SELECT x::text FROM unnest(c.preferred_employee_ids) x),
		       ARRAY(SELECT x::text FROM unnest(c.excluded_employee_ids) x)
		FROM clients c LEFT JOIN service_types st ON st.tenant_id=c.tenant_id AND st.id=c.care_service_type_id
		WHERE c.tenant_id=$1 AND c.id=$2 AND c.archived_at IS NULL`,
		claimsFrom(r.Context()).TenantID, id).
		Scan(&c.status, &c.demand.Visits, &c.demand.IntervalWeeks, &c.demand.Minutes,
			&c.demand.ServiceTypeID, &c.demand.ServiceTypeActive, &c.preferred, &c.exclude)
	return c, err
}

// requests builds one series request per chosen weekday. The returned problem
// is a German message when the choice cannot become series; the employee and
// the service type are left to the caller.
func (c careClient) requests(clientID string, in careSeriesRequest) ([]assignmentRequest, string) {
	d := c.demand
	if d.Visits == nil || d.IntervalWeeks == nil {
		return nil, "Für diesen Kunden ist kein Betreuungsrhythmus erfasst"
	}
	if len(in.Weekdays) == 0 {
		return nil, "Wähle mindestens einen Wochentag"
	}
	if *d.IntervalWeeks == 2 && len(in.Weekdays) != 1 {
		return nil, "Für einen 14-tägigen Bedarf ist genau ein Wochentag zu wählen"
	}
	seen := map[int]bool{}
	for _, weekday := range in.Weekdays {
		if weekday < 1 || weekday > 7 {
			return nil, "Wochentag muss zwischen 1 und 7 liegen"
		}
		if seen[weekday] {
			return nil, "Jeder Wochentag darf nur einmal gewählt werden"
		}
		seen[weekday] = true
	}
	start, err := time.Parse("15:04", in.StartTime)
	if err != nil {
		return nil, "Der Beginn muss als HH:MM angegeben werden"
	}
	var end string
	if d.Minutes != nil {
		endAt := start.Add(time.Duration(*d.Minutes) * time.Minute)
		if endAt.Day() != start.Day() {
			return nil, "Das Ende läge nach Mitternacht"
		}
		end = endAt.Format("15:04")
	} else if parsed, err := time.Parse("15:04", in.EndTime); err != nil {
		return nil, "Ohne Dauer muss das Ende als HH:MM angegeben werden"
	} else {
		end = parsed.Format("15:04")
	}
	reqs := make([]assignmentRequest, 0, len(in.Weekdays))
	for _, weekday := range in.Weekdays {
		req := assignmentRequest{
			ClientID: clientID, EmployeeID: in.EmployeeID, ServiceTypeID: in.ServiceTypeID,
			Weekday: weekday, StartTime: start.Format("15:04"), EndTime: end,
			ValidFrom: in.ValidFrom, Active: true, IntervalWeeks: *d.IntervalWeeks,
		}
		if *d.IntervalWeeks == 2 {
			req.AnchorWeek = in.AnchorWeek
		}
		reqs = append(reqs, req)
	}
	if _, _, problem := reqs[0].rhythm(); problem != "" {
		return nil, problem
	}
	return reqs, ""
}

func writeCareProblem(w http.ResponseWriter, status int, problem string) {
	writeGerman(w, status, map[string]any{"error": problem})
}

// careCandidates ranks the employees who can take the chosen weekdays: the
// ranking of the substitute suggestion, minus everyone with a hard conflict on
// one of the weekdays. Nobody is picked for the office.
func (s *Server) careCandidates(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	client, err := s.loadCareClient(r, id)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load client")
		return
	}
	query := r.URL.Query()
	in := careSeriesRequest{
		StartTime: query.Get("start"), EndTime: query.Get("end"),
		ValidFrom: query.Get("validFrom"), AnchorWeek: query.Get("anchorWeek"),
	}
	for _, part := range strings.Split(query.Get("weekdays"), ",") {
		if part = strings.TrimSpace(part); part != "" {
			weekday, err := strconv.Atoi(part)
			if err != nil {
				weekday = 0
			}
			in.Weekdays = append(in.Weekdays, weekday)
		}
	}
	reqs, problem := client.requests(id, in)
	if problem != "" {
		writeCareProblem(w, http.StatusUnprocessableEntity, problem)
		return
	}

	args := []any{c.TenantID, id, client.exclude}
	where := "e.tenant_id=$1 AND e.active AND e.archived_at IS NULL AND e.id::text <> ALL($3::text[])"
	if scopeOf(c, "dienstplan.bearbeiten") == ScopeTeam {
		where += " AND " + teamScopeCond("e.team", "e.id", len(args)+1)
		args = append(args, teamScopeParams(c, "dienstplan.bearbeiten")...)
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT e.id::text, e.first_name || ' ' || e.last_name,
		       COALESCE((SELECT count(*) FROM visits cv WHERE cv.tenant_id=e.tenant_id AND cv.client_id=$2::uuid
		                 AND cv.employee_id=e.id AND cv.status='completed'),0)
		FROM employees e WHERE `+where+` ORDER BY e.last_name, e.first_name`, args...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load employees")
		return
	}
	defer rows.Close()
	type person struct {
		id, name string
		known    int
	}
	var people []person
	for rows.Next() {
		var p person
		if err := rows.Scan(&p.id, &p.name, &p.known); err != nil {
			fail(w, http.StatusInternalServerError, "could not read employees")
			return
		}
		people = append(people, p)
	}
	if err := rows.Err(); err != nil {
		fail(w, http.StatusInternalServerError, "could not read employees")
		return
	}
	rows.Close()

	candidates := make([]suggestionCandidate, 0, len(people))
	for _, p := range people {
		conflicted := false
		var warnings []string
		for _, req := range reqs {
			req.EmployeeID = p.id
			conflicts, found, err := s.validateAssignment(r, req, "")
			if err != nil {
				fail(w, http.StatusInternalServerError, "could not check conflicts")
				return
			}
			if conflicted = len(conflicts) > 0; conflicted {
				break
			}
			for _, warning := range found {
				if !slices.Contains(warnings, warning) {
					warnings = append(warnings, warning)
				}
			}
		}
		if !conflicted {
			candidates = append(candidates, newSuggestionCandidate(p.id, p.name, p.known, slices.Contains(client.preferred, p.id), warnings))
		}
	}
	items := rankSuggestions(candidates)
	hint := ""
	if len(items) == 0 {
		hint = "Keine Betreuungskraft verfügbar"
	}
	writeJSON(w, http.StatusOK, substituteSuggestionsAnswer{Items: items, Hint: hint})
}

// missingVisitsMessage words how many visits per week the demand still lacks.
func missingVisitsMessage(missing float64) string {
	switch whole := int(math.Floor(missing + 1e-9)); whole {
	case 0:
		return "Es fehlt kein ganzer Besuch je Woche"
	case 1:
		return "Es fehlt nur noch 1 Besuch je Woche"
	default:
		return fmt.Sprintf("Es fehlen nur noch %d Besuche je Woche", whole)
	}
}

// createCareSeries creates one series per chosen weekday, all or none: a hard
// conflict on any weekday answers 409 with the conflicts of every weekday and
// creates nothing.
func (s *Server) createCareSeries(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	var in careSeriesRequest
	if err := decode(r, &in); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if !s.lockRow(w, r, "clients", id, "client") {
		return
	}
	client, err := s.loadCareClient(r, id)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load client")
		return
	}
	if in.ServiceTypeID == "" && client.demand.ServiceTypeID != nil && client.demand.ServiceTypeActive != nil && *client.demand.ServiceTypeActive {
		in.ServiceTypeID = *client.demand.ServiceTypeID
	}
	reqs, problem := client.requests(id, in)
	if problem == "" && in.ServiceTypeID == "" {
		problem = "Bitte eine Leistung wählen"
	}
	if problem != "" {
		writeCareProblem(w, http.StatusUnprocessableEntity, problem)
		return
	}
	if !s.allowTeam(w, r, employeeTeamSQL, in.EmployeeID, "employee") || !s.assignmentInTenant(w, r, reqs[0], "") {
		return
	}

	week := mondayOf(parseDateOrToday(in.ValidFrom))
	coverage, err := s.careCoverage(r, week, id, false)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not check the care demand")
		return
	}
	if len(coverage) == 0 {
		writeCareProblem(w, http.StatusUnprocessableEntity, "Für diesen Kunden besteht in der gewählten Woche kein Bedarf")
		return
	}
	missing := coverage[0].NeededVisitsPerWeek - coverage[0].PlannedVisitsPerWeek
	if *client.demand.IntervalWeeks == 2 {
		if missing < 0.5-1e-9 {
			writeCareProblem(w, http.StatusUnprocessableEntity, "Der Bedarf ist in der gewählten Woche bereits gedeckt")
			return
		}
	} else if float64(len(reqs)) > missing+1e-9 {
		writeCareProblem(w, http.StatusUnprocessableEntity, missingVisitsMessage(missing))
		return
	}

	var conflicts, warnings []string
	byWeekday := map[string][]string{}
	for _, req := range reqs {
		found, soft, err := s.validateAssignment(r, req, "")
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not check conflicts")
			return
		}
		if len(found) > 0 {
			byWeekday[strconv.Itoa(req.Weekday)] = found
		}
		for _, conflict := range found {
			conflicts = append(conflicts, germanWeekdays[req.Weekday%7]+": "+conflict)
		}
		for _, warning := range soft {
			if !slices.Contains(warnings, warning) {
				warnings = append(warnings, warning)
			}
		}
	}
	if len(conflicts) > 0 {
		writeGerman(w, http.StatusConflict, map[string]any{
			"error": conflicts[0], "conflicts": conflicts, "conflictsByWeekday": byWeekday, "warnings": warnings,
		})
		return
	}

	items := make([]assignmentResponse, 0, len(reqs))
	for _, req := range reqs {
		seriesID, err := s.insertAssignment(r, req)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not create assignment")
			return
		}
		s.ensureVisits(r, c.TenantID, seriesID)
		s.audit(r, "create", "assignment", seriesID, nil, req)
		item, err := scanAssignment(s.q(r).QueryRow(r.Context(), assignmentSelect+" WHERE a.tenant_id=$1 AND a.id=$2", c.TenantID, seriesID))
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read assignment")
			return
		}
		items = append(items, assignmentResponse{item, warnings})
	}
	writeJSON(w, http.StatusCreated, map[string]any{"items": items, "warnings": warnings})
}
