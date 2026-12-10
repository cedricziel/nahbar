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
	// SlotID is the care demand slot to plan; without it the first slot.
	SlotID     string `json:"slotId"`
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
	// IntervalWeeks (1 or 2) overrides the rhythm of a weekly or 14-day demand:
	// the planning board plans a weekly demand into one week only with 2. Nil
	// keeps the rhythm of the demand.
	IntervalWeeks *int `json:"intervalWeeks"`
}

// careClient is the part of a client the planning of its demand needs, read
// without the narrowing a role applies to client data: the demand of the slot
// being planned, and the slot itself, nil while the client has none.
type careClient struct {
	status             string
	demand             CareDemand
	slot               *CareSlot
	preferred, exclude []string
}

var errNoCareSlot = errors.New("care slot not found")

// loadCareClient reads the client and the slot slotID of its demand; an empty
// slotID is the first slot.
func (s *Server) loadCareClient(r *http.Request, id, slotID string) (careClient, error) {
	var c careClient
	err := s.q(r).QueryRow(r.Context(), `
		SELECT c.status,
		       ARRAY(SELECT x::text FROM unnest(c.preferred_employee_ids) x),
		       ARRAY(SELECT x::text FROM unnest(c.excluded_employee_ids) x)
		FROM clients c
		WHERE c.tenant_id=$1 AND c.id=$2 AND c.archived_at IS NULL`,
		claimsFrom(r.Context()).TenantID, id).Scan(&c.status, &c.preferred, &c.exclude)
	if err != nil {
		return c, err
	}
	if slotID != "" && !mustUUID(slotID) {
		return c, errNoCareSlot
	}
	slots, err := s.careSlotsOf(r, id)
	if err != nil {
		return c, err
	}
	for i, slot := range slots[id] {
		if slotID == "" && i == 0 || slot.ID == slotID {
			c.slot, c.demand = &slots[id][i], slot.CareDemand
			break
		}
	}
	if slotID != "" && c.slot == nil {
		return c, errNoCareSlot
	}
	return c, nil
}

// windowWarning is the soft warning for a start outside the time window of the
// slot, or "".
func (c careClient) windowWarning(start string) string {
	slot := c.slot
	if slot == nil || slot.TimeFrom == nil || slot.TimeTo == nil {
		return ""
	}
	if at, err := time.Parse(slotTimeLayout, start); err == nil && (at.Format(slotTimeLayout) < *slot.TimeFrom || at.Format(slotTimeLayout) > *slot.TimeTo) {
		return "Beginn liegt außerhalb des Zeitfensters " + *slot.TimeFrom + "–" + *slot.TimeTo
	}
	return ""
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
	if in.IntervalWeeks != nil && (d.kind() != patternWeekly || d.IntervalWeeks == nil || *d.IntervalWeeks > 2 || *in.IntervalWeeks < 1 || *in.IntervalWeeks > 2) {
		return nil, "Der Rhythmus lässt sich nur bei wöchentlichem oder 14-tägigem Bedarf auf 1 oder 2 Wochen setzen"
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
	if c.slot != nil {
		slotID := c.slot.ID
		base.CareSlotID = &slotID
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
	weeks := *d.IntervalWeeks
	if in.IntervalWeeks != nil {
		weeks = *in.IntervalWeeks
	}
	reqs := make([]assignmentRequest, 0, len(in.Weekdays))
	for _, weekday := range in.Weekdays {
		req := base
		req.Weekday, req.IntervalWeeks = weekday, weeks
		if weeks > 1 {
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
	query := r.URL.Query()
	client, err := s.loadCareClient(r, id, query.Get("slotId"))
	if !s.careClientLoaded(w, err) {
		return
	}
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
	conflictOf := map[string]string{}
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
				conflictOf[p.id] = conflicts[0]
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
	answer := careCandidatesAnswer{Items: items, Warnings: []string{}}
	if warning := client.windowWarning(in.StartTime); warning != "" {
		answer.Warnings = append(answer.Warnings, warning)
	}
	if client.slot != nil && client.slot.EmployeeID != nil && query.Get("excludeEmployeeId") == "" {
		id := *client.slot.EmployeeID
		inTeam := slices.ContainsFunc(people, func(p person) bool { return p.id == id })
		var first string
		_ = s.q(r).QueryRow(r.Context(), `SELECT first_name FROM employees WHERE tenant_id=$1 AND id=$2`, c.TenantID, id).Scan(&first)
		answer.putRegularCarerFirst(client.slot, first, in.StartTime, slices.Contains(client.exclude, id), inTeam, conflictOf[id])
	}
	if len(answer.Items) == 0 {
		answer.Hint = "Keine Betreuungskraft verfügbar"
	}
	writeJSON(w, http.StatusOK, answer)
}

// careCandidatesAnswer is the ranking of carers for a slot, with the carer
// the planning preselects and, when the regular carer cannot be, why not.
type careCandidatesAnswer struct {
	Items                 []substituteSuggestion `json:"items"`
	Hint                  string                 `json:"hint"`
	PreselectedEmployeeID *string                `json:"preselectedEmployeeId"`
	PreselectHint         string                 `json:"preselectHint,omitempty"`
	Warnings              []string               `json:"warnings"`
}

// putRegularCarerFirst moves the regular carer of the slot to the top and
// preselects them. The regular carer is among the items only when active, in
// the team the caller plans for, not excluded and free at the start; otherwise
// nobody is preselected, and the answer says why. conflict is the first hard
// conflict found for the carer.
func (a *careCandidatesAnswer) putRegularCarerFirst(slot *CareSlot, first, start string, excluded, inTeam bool, conflict string) {
	id := *slot.EmployeeID
	for i, item := range a.Items {
		if item.EmployeeID != id {
			continue
		}
		item.Reasons = append([]string{"Stammkraft"}, item.Reasons...)
		a.Items = slices.Concat([]substituteSuggestion{item}, a.Items[:i], a.Items[i+1:])
		a.PreselectedEmployeeID = &id
		return
	}
	switch {
	case slot.EmployeeActive != nil && !*slot.EmployeeActive:
		a.PreselectHint = first + " ist ausgeschieden"
	case excluded:
		a.PreselectHint = first + " ist bei diesem Kunden ausgeschlossen"
	case !inTeam:
		a.PreselectHint = first + " gehört zu einem anderen Team"
	case strings.HasPrefix(conflict, "Mitarbeiter:in hat bereits einen überschneidenden Einsatz"):
		a.PreselectHint = first + " ist um " + start + " schon eingeplant"
	case conflict != "":
		a.PreselectHint = strings.Replace(conflict, "Mitarbeiter:in", first, 1)
	}
}

// coverageProblem is the German reason when the chosen series would plan more
// than the demand lacks in the week, or "". A weekly demand takes up to as many
// weekdays as it lacks visits (each series counts one visit per N weeks); a
// daily or monthly one takes its one series only while nothing of it is planned.
func coverageProblem(d CareDemand, c OpenDemand, series, seriesWeeks int) string {
	missing := max(c.NeededVisitsPerWeek-c.PlannedVisitsPerWeek, 0)
	if d.kind() != patternWeekly {
		if missing+0.01 < d.rate().perWeek() {
			return "Der Bedarf ist in der gewählten Woche schon teilweise gedeckt. Beende oder ändere zuerst die vorhandene Serie"
		}
		return ""
	}
	weeks := float64(max(seriesWeeks, 1))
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
	board, ok := boardParam(w, r)
	if !ok {
		return
	}
	if !s.lockRow(w, r, "clients", id, "client") {
		return
	}
	client, err := s.loadCareClient(r, id, in.SlotID)
	if !s.careClientLoaded(w, err) {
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
	slotCoverage := slices.IndexFunc(coverage, func(d OpenDemand) bool { return d.SlotID == client.slot.ID })
	if slotCoverage < 0 {
		writeCareProblem(w, http.StatusUnprocessableEntity, "Für diesen Kunden besteht in der gewählten Woche kein Bedarf")
		return
	}
	if problem := coverageProblem(client.demand, coverage[slotCoverage], len(reqs), reqs[0].IntervalWeeks); problem != "" {
		writeCareProblem(w, http.StatusUnprocessableEntity, problem)
		return
	}

	// A double staffing is judged for both carers; the conflict names the carer.
	carers := []string{in.EmployeeID}
	if needsPair {
		carers = append(carers, in.SecondEmployeeID)
	}
	var conflicts, warnings []string
	if warning := client.windowWarning(reqs[0].StartTime); warning != "" {
		warnings = append(warnings, warning)
	}
	byWeekday := map[string][]string{}
	byEmployee := map[string][]string{}
	for _, req := range reqs {
		for _, carer := range carers {
			var found, soft []string
			var err error
			if board != nil {
				found, soft, err = s.placementChecks(r, req.forCarer(carer), client)
			} else {
				found, soft, err = s.validateAssignment(r, req.forCarer(carer), "")
			}
			if err != nil {
				fail(w, http.StatusInternalServerError, "could not check conflicts")
				return
			}
			prefix := germanWeekdays[req.Weekday%7] + ": "
			if board != nil {
				prefix = ""
			}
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
	answer := map[string]any{"items": items, "warnings": warnings}
	if board != nil {
		resp, err := s.boardOf(r, *board, boardFilter{employees: carers})
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not load the board")
			return
		}
		answer["board"] = map[string]any{"rows": resp.Rows, "demand": resp.Demand, "hiddenWeekendVisits": resp.HiddenWeekendVisits}
	}
	writeJSON(w, http.StatusCreated, answer)
}

// assignmentAnswer is the answer of a route that changes one series: the series
// and its warnings, and with ?board= the rows of the carers it touched and the
// cards of the open demand.
type assignmentAnswer struct {
	assignmentResponse
	Board *boardChanges `json:"board,omitempty"`
}

type boardChanges struct {
	Rows                []BoardRow  `json:"rows"`
	Demand              []BoardCard `json:"demand"`
	HiddenWeekendVisits int         `json:"hiddenWeekendVisits"`
}

// answerAssignment writes the changed series; with board set it adds the rows
// of the carers.
func (s *Server) answerAssignment(w http.ResponseWriter, r *http.Request, status int, item assignmentResponse, board *time.Time, carers []string) {
	answer := assignmentAnswer{assignmentResponse: item}
	if board != nil {
		resp, err := s.boardOf(r, *board, boardFilter{employees: carers})
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not load the board")
			return
		}
		answer.Board = &boardChanges{Rows: resp.Rows, Demand: resp.Demand, HiddenWeekendVisits: resp.HiddenWeekendVisits}
	}
	writeJSON(w, status, answer)
}

// boardParam reads ?board=YYYY-MM-DD, a day of the pair of weeks whose rows a
// route that changes a plan answers with. It is nil without the parameter; a
// malformed value is answered with 400 and reported as not ok.
func boardParam(w http.ResponseWriter, r *http.Request) (day *time.Time, ok bool) {
	raw := r.URL.Query().Get("board")
	if raw == "" {
		return nil, true
	}
	parsed, err := time.ParseInLocation(dayLayout, raw, time.Local)
	if err != nil {
		fail(w, http.StatusBadRequest, "board must be YYYY-MM-DD")
		return nil, false
	}
	return &parsed, true
}

// careClientLoaded answers a failed loadCareClient and reports whether the
// client and slot were found.
func (s *Server) careClientLoaded(w http.ResponseWriter, err error) bool {
	switch {
	case err == nil:
		return true
	case errors.Is(err, pgx.ErrNoRows):
		fail(w, http.StatusNotFound, "client not found")
	case errors.Is(err, errNoCareSlot):
		fail(w, http.StatusNotFound, "care slot not found")
	default:
		fail(w, http.StatusInternalServerError, "could not load client")
	}
	return false
}
