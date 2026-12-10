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
	EmployeeID string `json:"employeeId"`
	// SecondEmployeeID is the second carer of a client who needs two: each
	// weekday becomes a double staffing. It is required then and refused
	// otherwise.
	SecondEmployeeID string `json:"secondEmployeeId"`
	ServiceTypeID    string `json:"serviceTypeId"`
	Weekdays         []int  `json:"weekdays"`
	StartTime        string `json:"startTime"`
	EndTime          string `json:"endTime"`
	ValidFrom        string `json:"validFrom"`
	AnchorWeek       string `json:"anchorWeek"`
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
	var pattern careDemandRead
	err := s.q(r).QueryRow(r.Context(), `
		SELECT c.status, c.care_visits, c.care_interval_weeks, c.care_minutes, c.care_staff, c.care_service_type_id::text, st.active,
		       ARRAY(SELECT x::text FROM unnest(c.preferred_employee_ids) x),
		       ARRAY(SELECT x::text FROM unnest(c.excluded_employee_ids) x),
		       c.care_pattern, c.care_weekdays, c.care_daily_kind, c.care_interval_days, c.care_month_ordinal, c.care_weekday, c.care_skip_holidays
		FROM clients c LEFT JOIN service_types st ON st.tenant_id=c.tenant_id AND st.id=c.care_service_type_id
		WHERE c.tenant_id=$1 AND c.id=$2 AND c.archived_at IS NULL`,
		claimsFrom(r.Context()).TenantID, id).
		Scan(append([]any{&c.status, &c.demand.Visits, &c.demand.IntervalWeeks, &c.demand.Minutes, &c.demand.Staff,
			&c.demand.ServiceTypeID, &c.demand.ServiceTypeActive, &c.preferred, &c.exclude}, pattern.targets()...)...)
	pattern.apply(&c.demand)
	return c, err
}

// requests builds one series request per chosen weekday. The returned problem
// is a German message when the choice cannot become series; the employee and
// the service type are left to the caller.
func (c careClient) requests(clientID string, in careSeriesRequest) ([]assignmentRequest, string) {
	d := c.demand
	switch d.kind() {
	case "":
		return nil, "Für diesen Kunden ist kein Betreuungsrhythmus erfasst"
	case careOnDemand:
		return nil, "Dieser Kunde wird nach Bedarf betreut, es gibt nichts einzuplanen"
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
	base := assignmentRequest{
		ClientID: clientID, EmployeeID: in.EmployeeID, ServiceTypeID: in.ServiceTypeID,
		StartTime: start.Format("15:04"), EndTime: end, ValidFrom: in.ValidFrom, Active: true,
		SkipHolidays: d.SkipHolidays,
	}
	// A daily or monthly demand becomes one series with its own pattern; the
	// weekdays are not asked for.
	if d.kind() != patternWeekly {
		base.Pattern, base.DailyKind, base.Weekday = d.kind(), d.DailyKind, 1
		if d.IntervalDays != nil {
			base.IntervalDays = *d.IntervalDays
		}
		if d.MonthOrdinal != nil {
			base.MonthOrdinal = *d.MonthOrdinal
		}
		if d.Weekday != nil {
			base.Weekday = *d.Weekday
		}
		if _, problem := base.pattern(); problem != "" {
			return nil, problem
		}
		return []assignmentRequest{base}, ""
	}
	if d.Visits == nil || d.IntervalWeeks == nil {
		return nil, "Für diesen Kunden ist kein Betreuungsrhythmus erfasst"
	}
	if len(in.Weekdays) == 0 {
		return nil, "Wähle mindestens einen Wochentag"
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
	reqs := make([]assignmentRequest, 0, len(in.Weekdays))
	for _, weekday := range in.Weekdays {
		req := base
		req.Weekday, req.IntervalWeeks = weekday, *d.IntervalWeeks
		if *d.IntervalWeeks > 1 {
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

	// The first carer of a double staffing is not suggested for the second seat.
	args := []any{c.TenantID, id, client.exclude, query.Get("excludeEmployeeId")}
	where := "e.tenant_id=$1 AND e.active AND e.archived_at IS NULL AND e.id::text <> ALL($3::text[]) AND e.id::text <> $4"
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

// coverageProblem is the German reason when the chosen series would plan more
// than the demand lacks in the week, or "". A weekly demand takes up to as many
// weekdays as it lacks visits (each series counts one visit per N weeks); a
// daily or monthly one takes its one series only while nothing of it is planned.
func coverageProblem(d CareDemand, c OpenDemand, series int) string {
	missing := max(c.NeededVisitsPerWeek-c.PlannedVisitsPerWeek, 0)
	if d.kind() != patternWeekly {
		if missing+0.01 < d.rate().perWeek() {
			return "Der Bedarf ist in der gewählten Woche schon teilweise gedeckt. Beende oder ändere zuerst die vorhandene Serie"
		}
		return ""
	}
	weeks := float64(max(*d.IntervalWeeks, 1))
	allowed := int(math.Floor((missing+0.01)*weeks + 1e-9))
	switch {
	case series <= allowed:
		return ""
	case weeks > 1 && allowed == 0:
		return "Der Bedarf ist in der gewählten Woche bereits gedeckt"
	case weeks > 1:
		return fmt.Sprintf("Es fehlen nur noch %d Besuche je %d Wochen", allowed, int(weeks))
	}
	return missingVisitsMessage(missing)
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
	needsPair := client.demand.staff() == 2
	switch {
	case needsPair && in.SecondEmployeeID == "":
		writeCareProblem(w, http.StatusUnprocessableEntity, "Dieser Kunde braucht zwei Kräfte. Bitte eine zweite Betreuungskraft wählen")
		return
	case !needsPair && in.SecondEmployeeID != "":
		writeCareProblem(w, http.StatusUnprocessableEntity, "Dieser Kunde braucht nur eine Kraft")
		return
	case needsPair && in.SecondEmployeeID == in.EmployeeID:
		writeCareProblem(w, http.StatusBadRequest, sameCarersMessage)
		return
	}
	if needsPair {
		second := reqs[0].forCarer(in.SecondEmployeeID)
		if !s.allowTeam(w, r, employeeTeamSQL, in.SecondEmployeeID, "employee") || !s.assignmentInTenant(w, r, second, "") {
			return
		}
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
	if problem := coverageProblem(client.demand, coverage[0], len(reqs)); problem != "" {
		writeCareProblem(w, http.StatusUnprocessableEntity, problem)
		return
	}

	// A double staffing is judged for both carers; the conflict names the carer.
	carers := []string{in.EmployeeID}
	if needsPair {
		carers = append(carers, in.SecondEmployeeID)
	}
	var conflicts, warnings []string
	byWeekday := map[string][]string{}
	byEmployee := map[string][]string{}
	for _, req := range reqs {
		for _, carer := range carers {
			found, soft, err := s.validateAssignment(r, req.forCarer(carer), "")
			if err != nil {
				fail(w, http.StatusInternalServerError, "could not check conflicts")
				return
			}
			prefix := germanWeekdays[req.Weekday%7] + ": "
			if needsPair {
				prefix += s.employeeName(r, carer) + ": "
			}
			for _, conflict := range found {
				byWeekday[strconv.Itoa(req.Weekday)] = append(byWeekday[strconv.Itoa(req.Weekday)], conflict)
				byEmployee[carer] = append(byEmployee[carer], conflict)
				conflicts = append(conflicts, prefix+conflict)
			}
			for _, warning := range soft {
				if !slices.Contains(warnings, warning) {
					warnings = append(warnings, warning)
				}
			}
		}
	}
	if len(conflicts) > 0 {
		body := map[string]any{
			"error": conflicts[0], "conflicts": conflicts, "conflictsByWeekday": byWeekday, "warnings": warnings,
		}
		if needsPair {
			body["conflictsByEmployee"] = byEmployee
		}
		writeGerman(w, http.StatusConflict, body)
		return
	}

	ids := make([]string, 0, len(reqs)*len(carers))
	for _, req := range reqs {
		pairID := ""
		if needsPair {
			var err error
			if pairID, err = s.newPairID(r); err != nil {
				fail(w, http.StatusInternalServerError, "could not create assignment")
				return
			}
		}
		for _, carer := range carers {
			seatReq := req.forCarer(carer)
			seatReq.pairID = pairID
			seriesID, err := s.insertAssignment(r, seatReq)
			if err != nil {
				fail(w, http.StatusInternalServerError, "could not create assignment")
				return
			}
			s.ensureVisits(r, c.TenantID, seriesID)
			s.audit(r, "create", "assignment", seriesID, nil, seatReq)
			ids = append(ids, seriesID)
		}
	}
	// Read the series once all exist, so each names its partner.
	items := make([]assignmentResponse, 0, len(ids))
	for _, seriesID := range ids {
		item, err := scanAssignment(s.q(r).QueryRow(r.Context(), assignmentSelect+" WHERE a.tenant_id=$1 AND a.id=$2", c.TenantID, seriesID))
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not read assignment")
			return
		}
		items = append(items, assignmentResponse{item, warnings})
	}
	writeJSON(w, http.StatusCreated, map[string]any{"items": items, "warnings": warnings})
}
