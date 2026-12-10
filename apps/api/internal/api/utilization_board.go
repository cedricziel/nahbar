package api

import (
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"
)

// The traffic light of the plus and minus hours on the planning board
// (auslastungsplanung): green from boardGreenFrom to boardGreenTo hours,
// yellow above (overtime), red below (minus hours). Matthias names no limits;
// his Excel examples fit ±1.0 hours. The thresholds live here and nowhere else:
// the board delivers the level with every row.
const (
	boardGreenFrom = -1.0
	boardGreenTo   = 1.0
)

// Levels of plusMinusLevel.
const (
	levelUnder = "under"
	levelOK    = "ok"
	levelOver  = "over"
)

// plusMinusLevel is the traffic light of the plus and minus hours of a carer.
func plusMinusLevel(hours float64) string {
	switch {
	case hours < boardGreenFrom:
		return levelUnder
	case hours > boardGreenTo:
		return levelOver
	}
	return levelOK
}

// Reasons a day is blocked on the board. The board names no reason for an
// absence, only that the carer is absent.
const (
	blockedAbsent      = "absent"
	blockedUnavailable = "unavailable"
	blockedNotEmployed = "not_employed"
)

// BoardVisit is one entry of a tour: a visit of a series or a single visit.
type BoardVisit struct {
	// AssignmentID is set for visits of a series; VisitID for single visits.
	AssignmentID  *string `json:"assignmentId"`
	VisitID       *string `json:"visitId"`
	ClientID      string  `json:"clientId"`
	ClientName    string  `json:"clientName"`
	Start         string  `json:"start"`
	End           string  `json:"end"`
	Hours         float64 `json:"hours"`
	IntervalWeeks int     `json:"intervalWeeks"`
	// PairedWith is the first name of the second carer of a double staffing.
	PairedWith *string `json:"pairedWith"`
}

// BoardDay is the cell of one carer on one day: the tour in order of start.
type BoardDay struct {
	Weekday int          `json:"weekday"`
	Blocked *string      `json:"blocked"`
	Visits  []BoardVisit `json:"visits"`
}

// BoardWeek holds the planned hours (Ist) of one week.
type BoardWeek struct {
	IstHours float64 `json:"istHours"`
	OverMax  bool    `json:"overMax"`
}

// BoardRow is a carer with Soll, Ist of both weeks and the tour of each day.
type BoardRow struct {
	EmployeeID          string                `json:"employeeId"`
	Name                string                `json:"name"`
	Team                string                `json:"team"`
	Location            string                `json:"location"`
	EmploymentType      string                `json:"employmentType"`
	Editable            bool                  `json:"editable"`
	WeeklyHours         float64               `json:"weeklyHours"`
	MaxWeeklyHours      *float64              `json:"maxWeeklyHours"`
	UnavailableWeekdays []int                 `json:"unavailableWeekdays"`
	PlanningNote        string                `json:"planningNote"`
	A                   BoardWeek             `json:"a"`
	B                   BoardWeek             `json:"b"`
	PlusMinus           float64               `json:"plusMinus"`
	PlusMinusLevel      string                `json:"plusMinusLevel"`
	Uneven              bool                  `json:"uneven"`
	Days                map[string][]BoardDay `json:"days"`
}

// BoardResponse is the planning board of a pair of weeks.
type BoardResponse struct {
	WeekA               TwoWeeksWeek `json:"weekA"`
	WeekB               TwoWeeksWeek `json:"weekB"`
	Rows                []BoardRow   `json:"rows"`
	Demand              []BoardCard  `json:"demand"`
	HiddenWeekendVisits int          `json:"hiddenWeekendVisits"`
	Teams               []string     `json:"teams"`
	Locations           []string     `json:"locations"`
}

// BoardCard is a card of the open demand on the board: a slot of a client that
// its series do not cover in week A. Draggable cards have a weekly or 14-day
// rhythm and can be laid into a cell; the others offer to plan the slot instead.
type BoardCard struct {
	OpenDemand
	Draggable bool `json:"draggable"`
}

// draggable says whether a slot can be dropped into a cell: one series of a
// weekly or 14-day rhythm.
func draggable(d OpenDemand) bool {
	weekly := d.Pattern == "" || d.Pattern == patternWeekly
	return weekly && d.IntervalWeeks != nil && (*d.IntervalWeeks == 1 || *d.IntervalWeeks == 2)
}

// boardCarer is a row under construction: the stored carer plus the visits by
// day, as local days.
type boardCarer struct {
	row    BoardRow
	start  time.Time
	exit   *time.Time
	visits map[string][]BoardVisit
}

// utilizationBoard is the planning board for the pair of weeks around ?week=:
// one row per carer with Soll, Ist per week, the plus and minus hours over both
// weeks and the tour of every day. The tour combines the visits of the two
// weeks with the series that run without a visit yet, so a week beyond the
// range visits are created for shows its plan too. It takes four queries,
// whatever the number of carers: carers, series, visits, absences.
func (s *Server) utilizationBoard(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	day := time.Now().In(time.Local)
	if raw := q.Get("week"); raw != "" {
		parsed, err := time.ParseInLocation(dayLayout, raw, time.Local)
		if err != nil {
			fail(w, http.StatusBadRequest, "week must be YYYY-MM-DD")
			return
		}
		day = parsed
	}
	employmentType := q.Get("employmentType")
	if employmentType != "" && !employmentTypes[employmentType] {
		fail(w, http.StatusBadRequest, "invalid employmentType")
		return
	}
	resp, err := s.boardOf(r, day, boardFilter{team: q.Get("team"), location: q.Get("location"), employmentType: employmentType})
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the board")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// boardFilter narrows the rows of the board; an empty field matches all.
// employees limits it to those carers, which the routes that change a plan use
// to answer with the rows they touched. noDemand leaves the cards out, for the
// routes that need only the tours.
type boardFilter struct {
	team, location, employmentType string
	employees                      []string
	noDemand                       bool
}

// boardOf is the board of the pair of weeks that holds day.
func (s *Server) boardOf(r *http.Request, day time.Time, f boardFilter) (BoardResponse, error) {
	weekA, weekB := weekPair(day)
	end := weekB.AddDate(0, 0, 7)
	resp := BoardResponse{WeekA: twoWeeksWeek(weekA), WeekB: twoWeeksWeek(weekB),
		Rows: []BoardRow{}, Demand: []BoardCard{}, Teams: []string{}, Locations: []string{}}
	carers, err := s.boardCarers(r, weekA)
	if err != nil {
		return resp, err
	}
	teams, locations := map[string]bool{}, map[string]bool{}
	var shown []*boardCarer
	byID := map[string]*boardCarer{}
	for _, carer := range carers {
		teams[carer.row.Team], locations[carer.row.Location] = true, true
		if f.team != "" && carer.row.Team != f.team || f.location != "" && carer.row.Location != f.location ||
			f.employmentType != "" && carer.row.EmploymentType != f.employmentType ||
			f.employees != nil && !slices.Contains(f.employees, carer.row.EmployeeID) {
			continue
		}
		shown = append(shown, carer)
		byID[carer.row.EmployeeID] = carer
	}
	delete(teams, "")
	delete(locations, "")
	resp.Teams, resp.Locations = sortedKeys(teams), sortedKeys(locations)

	if !f.noDemand {
		open, err := s.careCoverage(r, weekA, "", true)
		if err != nil {
			return resp, err
		}
		for _, d := range open {
			resp.Demand = append(resp.Demand, BoardCard{OpenDemand: d, Draggable: draggable(d)})
		}
	}

	if len(shown) > 0 {
		if err := s.boardTours(r, byID, weekA, end); err != nil {
			return resp, err
		}
		absences, err := s.approvedAbsencesBetween(r, weekA, end)
		if err != nil {
			return resp, err
		}
		for _, carer := range shown {
			resp.HiddenWeekendVisits += carer.finish(weekA, weekB, absences[carer.row.EmployeeID])
			resp.Rows = append(resp.Rows, carer.row)
		}
	}
	return resp, nil
}

func sortedKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for key := range set {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

// boardCarers loads the active carers the caller may see, who have not left
// before the week.
func (s *Server) boardCarers(r *http.Request, weekA time.Time) ([]*boardCarer, error) {
	c := claimsFrom(r.Context())
	mayPlan := can(c, "dienstplan.bearbeiten")
	rows, err := s.q(r).Query(r.Context(), `
		SELECT e.id::text, e.first_name || ' ' || e.last_name, e.team, e.location, e.employment_type, e.weekly_hours::float8,
		       e.start_date, e.exit_date, e.unavailable_weekdays::int[], e.planning_note, e.max_weekly_hours::float8
		FROM employees e
		WHERE e.tenant_id=$1 AND e.active=true AND e.archived_at IS NULL AND (e.exit_date IS NULL OR e.exit_date >= $2)
		  AND `+teamScopeCond("e.team", "e.id", 3)+`
		ORDER BY e.last_name, e.first_name, e.id`,
		append([]any{c.TenantID, weekA}, teamScopeParams(c, "dienstplan.lesen")...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*boardCarer
	for rows.Next() {
		carer := &boardCarer{visits: map[string][]BoardVisit{}}
		row := &carer.row
		if err := rows.Scan(&row.EmployeeID, &row.Name, &row.Team, &row.Location, &row.EmploymentType, &row.WeeklyHours,
			&carer.start, &carer.exit, &row.UnavailableWeekdays, &row.PlanningNote, &row.MaxWeeklyHours); err != nil {
			return nil, err
		}
		if row.UnavailableWeekdays == nil {
			row.UnavailableWeekdays = []int{}
		}
		row.Editable = mayPlan && canManageTeam(c, "dienstplan.bearbeiten", row.Team, row.EmployeeID)
		out = append(out, carer)
	}
	return out, rows.Err()
}

// partnerFirstNameSQL is the first name of the other carer of the double
// staffing series a belongs to, or NULL.
const partnerFirstNameSQL = `(SELECT pe.first_name FROM assignments p JOIN employees pe ON pe.id=p.employee_id
	WHERE a.staffing_pair_id IS NOT NULL AND p.tenant_id=a.tenant_id AND p.staffing_pair_id=a.staffing_pair_id
	  AND p.id<>a.id AND p.active ORDER BY p.valid_to DESC NULLS FIRST LIMIT 1)`

// boardTours puts the visits of the two weeks and the series that run on a day
// without a visit into the tours of the carers. A visit decides over its series
// on that day, whatever its status: a cancelled or moved one removes the
// series entry, a substitute takes it along.
func (s *Server) boardTours(r *http.Request, carers map[string]*boardCarer, weekA, end time.Time) error {
	c := claimsFrom(r.Context())
	ids := make([]string, 0, len(carers))
	for id := range carers {
		ids = append(ids, id)
	}
	seen := map[string]bool{} // series and series day of every visit
	visits, err := s.q(r).Query(r.Context(), `
		SELECT v.id::text, v.assignment_id::text, v.employee_id::text, v.client_id::text, cl.first_name || ' ' || cl.last_name,
		       v.planned_start, v.planned_end, v.status, `+seriesDaySQL+`, COALESCE(v.replan_reason, ''), COALESCE(a.interval_weeks, 0),
		       `+partnerFirstNameSQL+`
		FROM visits v
		JOIN clients cl ON cl.id=v.client_id
		LEFT JOIN assignments a ON a.id=v.assignment_id
		WHERE v.tenant_id=$1 AND v.employee_id = ANY($2::uuid[])
		  AND ((v.planned_start >= $3 AND v.planned_start < $4) OR `+seriesDaySQL+` >= $3::date AND `+seriesDaySQL+` < $4::date)
		ORDER BY v.planned_start, v.id`, c.TenantID, ids, weekA, end)
	if err != nil {
		return err
	}
	defer visits.Close()
	for visits.Next() {
		var (
			id, employee, status, reason string
			assignmentID                 *string
			entry                        BoardVisit
			start, finish                time.Time
			seriesDay                    time.Time
			paired                       *string
		)
		if err := visits.Scan(&id, &assignmentID, &employee, &entry.ClientID, &entry.ClientName, &start, &finish, &status, &seriesDay,
			&reason, &entry.IntervalWeeks, &paired); err != nil {
			return err
		}
		if assignmentID != nil {
			seen[*assignmentID+" "+seriesDay.Format(dayLayout)] = true
		}
		counts := status == "planned" || status == "in_progress" || status == "completed"
		if !counts || reason != "" {
			continue
		}
		start, finish = start.In(time.Local), finish.In(time.Local)
		entry.Start, entry.End, entry.Hours = start.Format("15:04"), finish.Format("15:04"), round2(durationHours(start, finish))
		entry.AssignmentID, entry.VisitID, entry.PairedWith = assignmentID, &id, paired
		if assignmentID != nil {
			entry.VisitID = nil
		}
		carer := carers[employee]
		carer.visits[start.Format(dayLayout)] = append(carer.visits[start.Format(dayLayout)], entry)
	}
	if err := visits.Err(); err != nil {
		return err
	}
	visits.Close()

	series, err := s.q(r).Query(r.Context(), `
		SELECT a.id::text, a.employee_id::text, a.client_id::text, cl.first_name || ' ' || cl.last_name, a.weekday,
		       to_char(a.start_time,'HH24:MI'), to_char(a.end_time,'HH24:MI'),
		       to_char(a.valid_from,'YYYY-MM-DD'), COALESCE(to_char(a.valid_to,'YYYY-MM-DD'),''), a.interval_weeks,
		       COALESCE(to_char(a.anchor_week,'YYYY-MM-DD'),''), `+patternColumnsSQL+`, `+partnerFirstNameSQL+`
		FROM assignments a JOIN clients cl ON cl.id=a.client_id
		WHERE a.tenant_id=$1 AND a.active AND a.employee_id = ANY($2::uuid[])
		  AND a.valid_from < $4::date AND (a.valid_to IS NULL OR a.valid_to >= $3::date)`, c.TenantID, ids, weekA, end)
	if err != nil {
		return err
	}
	defer series.Close()
	for series.Next() {
		var (
			a        Assignment
			employee string
			entry    BoardVisit
			paired   *string
		)
		targets := append([]any{&a.ID, &employee, &entry.ClientID, &entry.ClientName, &a.Weekday, &a.StartTime, &a.EndTime,
			&a.ValidFrom, &a.ValidTo, &a.IntervalWeeks, &a.AnchorWeek}, a.PatternFields.targets()...)
		if err := series.Scan(append(targets, &paired)...); err != nil {
			return err
		}
		pattern, carer := patternOf(a), carers[employee]
		id := a.ID
		for day := weekA; day.Before(end); day = day.AddDate(0, 0, 1) {
			if !seriesBindsOn(pattern, day) || day.Before(pattern.ValidFrom) || pattern.ValidTo != nil && day.After(*pattern.ValidTo) ||
				carer.exit != nil && day.After(inLocation(*carer.exit, time.Local)) || seen[id+" "+day.Format(dayLayout)] {
				continue
			}
			planned := entry
			planned.AssignmentID, planned.PairedWith, planned.IntervalWeeks = &id, paired, a.IntervalWeeks
			planned.Start, planned.End = a.StartTime, a.EndTime
			planned.Hours = round2(clockHours(a.StartTime, a.EndTime))
			carer.visits[day.Format(dayLayout)] = append(carer.visits[day.Format(dayLayout)], planned)
		}
	}
	return series.Err()
}

// clockHours is the length between two "HH:MM" clock times in hours.
func clockHours(start, end string) float64 {
	var sh, sm, eh, em int
	fmt.Sscanf(start, "%d:%d", &sh, &sm)
	fmt.Sscanf(end, "%d:%d", &eh, &em)
	return float64((eh*60+em)-(sh*60+sm)) / 60
}

// finish fills the row from the collected tours: seven days per week, blocked
// days, Ist and plus and minus hours. It returns the visits on Saturdays and
// Sundays.
func (c *boardCarer) finish(weekA, weekB time.Time, absent []period) (weekend int) {
	row := &c.row
	row.Days = map[string][]BoardDay{}
	ist := map[string]float64{}
	for name, monday := range map[string]time.Time{"a": weekA, "b": weekB} {
		days := make([]BoardDay, 0, 7)
		for i := 0; i < 7; i++ {
			day := monday.AddDate(0, 0, i)
			cell := BoardDay{Weekday: i + 1, Visits: c.visits[day.Format(dayLayout)]}
			if cell.Visits == nil {
				cell.Visits = []BoardVisit{}
			}
			slices.SortStableFunc(cell.Visits, func(x, y BoardVisit) int {
				return strings.Compare(x.Start+" "+x.ClientName, y.Start+" "+y.ClientName)
			})
			for _, visit := range cell.Visits {
				ist[name] += visit.Hours
				if i >= 5 {
					weekend++
				}
			}
			cell.Blocked = c.blockedOn(day, absent)
			days = append(days, cell)
		}
		row.Days[name] = days
	}
	row.A.IstHours, row.B.IstHours = round2(ist["a"]), round2(ist["b"])
	if row.MaxWeeklyHours != nil {
		row.A.OverMax, row.B.OverMax = row.A.IstHours > *row.MaxWeeklyHours, row.B.IstHours > *row.MaxWeeklyHours
	}
	row.PlusMinus = round2(row.A.IstHours + row.B.IstHours - 2*row.WeeklyHours)
	row.PlusMinusLevel = plusMinusLevel(row.PlusMinus)
	row.Uneven = isUneven(row.A.IstHours - row.B.IstHours)
	return weekend
}

// blockedOn says why the carer cannot be planned on the day, or nil.
func (c *boardCarer) blockedOn(day time.Time, absent []period) *string {
	reason := ""
	switch {
	case day.Before(inLocation(c.start, time.Local)) || c.exit != nil && day.After(inLocation(*c.exit, time.Local)):
		reason = blockedNotEmployed
	case absentOn(absent, day):
		reason = blockedAbsent
	case slices.Contains(c.row.UnavailableWeekdays, isoWeekday(day)):
		reason = blockedUnavailable
	default:
		return nil
	}
	return &reason
}
