package api

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/travel"
)

// The suggestions look at the working days of both weeks of the board. With a
// routing service the best routedCells cells are measured by road, together
// within routeBudget; the others keep an estimate.
const (
	boardSuggestionDays = 5
	routedCells         = 10
	routeBudget         = 600 * time.Millisecond
)

const reasonRegularCarer = "Stammkraft"

type boardSuggestionRequest struct {
	SlotID string `json:"slotId"`
	Week   string `json:"week"`
	// Start, if set, is the only time the cells are checked for.
	Start string `json:"start"`
	// Cell, if set, is the one cell to judge, the way a drop onto it is
	// judged: an excluded carer or an unavailable day is no reason to leave it
	// out but a warning. IntervalWeeks (1 or 2, default the rhythm of the card)
	// says whether the series runs in the other week too, which is judged then.
	Cell          *boardCellRef `json:"cell"`
	IntervalWeeks *int          `json:"intervalWeeks"`
}

// boardCellRef names a cell of the board: a carer, a week ("a" or "b") and a
// weekday (1 = Monday).
type boardCellRef struct {
	EmployeeID string `json:"employeeId"`
	Week       string `json:"week"`
	Weekday    int    `json:"weekday"`
}

func (c boardCellRef) valid() bool {
	return mustUUID(c.EmployeeID) && (c.Week == "a" || c.Week == "b") && c.Weekday >= 1 && c.Weekday <= 7
}

func otherWeek(week string) string {
	if week == "a" {
		return "b"
	}
	return "a"
}

// BoardSuggestion is the judgement of one cell of the board for the card that
// was picked up: the cell of a carer, a week ("a" or "b") and a weekday.
// Rank is 1 for the best cell and 0 for a cell that is blocked; Conflicts then
// names why. DetourKm is nil while a position is missing.
type BoardSuggestion struct {
	EmployeeID     string   `json:"employeeId"`
	Week           string   `json:"week"`
	Weekday        int      `json:"weekday"`
	Rank           int      `json:"rank"`
	Start          string   `json:"start"`
	End            string   `json:"end"`
	Fits           bool     `json:"fits"`
	DetourKm       *float64 `json:"detourKm"`
	DetourMinutes  *int     `json:"detourMinutes"`
	DistanceSource string   `json:"distanceSource,omitempty"`
	RemainingHours float64  `json:"remainingHours"`
	Conflicts      []string `json:"conflicts"`
	Warnings       []string `json:"warnings"`
	Reasons        []string `json:"reasons"`
}

// boardCell is a suggestion with what the order of the cells needs besides.
type boardCell struct {
	BoardSuggestion
	// group is 0 for the regular carer of the slot, 1 for a preferred carer of
	// the client, 2 for everyone else.
	group int
	known int
	name  string
	// tour, startMin and endMin are what the detour is measured on, and
	// detourAt is where its reason stands in Reasons (-1 while none).
	tour             BoardDay
	startMin, endMin int
	detourAt         int
}

// orderBoardCells sorts the cells and numbers those that fit. Blocked cells
// follow them. Among the cells that fit: the regular carer, then preferred
// carers, then the rest; within a group those without a warning first, then
// less detour (a cell with an unknown way after those with one), more hours to
// the Soll, more earlier visits at the client, then name, week and weekday.
func orderBoardCells(cells []boardCell) {
	slices.SortStableFunc(cells, func(a, b boardCell) int {
		if a.Fits != b.Fits {
			if a.Fits {
				return -1
			}
			return 1
		}
		if a.Fits {
			if c := cmp.Or(
				cmp.Compare(a.group, b.group),
				cmp.Compare(boolInt(len(a.Warnings) > 0), boolInt(len(b.Warnings) > 0)),
				cmp.Compare(detourKey(a), detourKey(b)),
				-cmp.Compare(a.RemainingHours, b.RemainingHours),
				-cmp.Compare(a.known, b.known),
			); c != 0 {
				return c
			}
		}
		return cmp.Or(strings.Compare(a.name, b.name), strings.Compare(a.Week, b.Week), cmp.Compare(a.Weekday, b.Weekday))
	})
	rank := 0
	for i := range cells {
		if cells[i].Fits {
			rank++
			cells[i].Rank = rank
		}
	}
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// detourKey sorts a known detour by its minutes and an unknown one after all.
func detourKey(c boardCell) float64 {
	if c.DetourMinutes == nil {
		return math.Inf(1)
	}
	return float64(*c.DetourMinutes)
}

// boardDistances measures distances between positions, each pair once per
// request, safe for the parallel routing of the best cells.
type boardDistances struct {
	ctx   context.Context
	calc  travel.Calculator
	mu    sync.Mutex
	cache map[[2]travel.Point]*travel.Distance
}

func newBoardDistances(ctx context.Context, calc travel.Calculator) *boardDistances {
	return &boardDistances{ctx: ctx, calc: calc, cache: map[[2]travel.Point]*travel.Distance{}}
}

// between is the distance from a to b; ok is false while a position is missing.
func (d *boardDistances) between(a, b travel.Point) (travel.Distance, bool) {
	key := [2]travel.Point{a, b}
	d.mu.Lock()
	known, seen := d.cache[key]
	d.mu.Unlock()
	if seen {
		if known == nil {
			return travel.Distance{}, false
		}
		return *known, true
	}
	got, ok := d.calc.Distance(d.ctx, a, b)
	d.mu.Lock()
	defer d.mu.Unlock()
	if !ok {
		d.cache[key] = nil
		return got, false
	}
	d.cache[key] = &got
	return got, true
}

// boardSuggestions judges every cell of the two weeks for the card of a slot:
// where the visit fits into the tour, what it costs in detour and hours, and
// what speaks against it. It answers with the cells in the order of the
// suggestion; cells of excluded carers and of days a carer is not available on
// are left out.
func (s *Server) boardSuggestions(w http.ResponseWriter, r *http.Request) {
	var in boardSuggestionRequest
	if err := decode(r, &in); err != nil || !mustUUID(in.SlotID) || in.Cell != nil && !in.Cell.valid() ||
		in.IntervalWeeks != nil && (*in.IntervalWeeks < 1 || *in.IntervalWeeks > 2) {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	day, err := time.ParseInLocation(dayLayout, in.Week, time.Local)
	if err != nil {
		fail(w, http.StatusBadRequest, "week must be YYYY-MM-DD")
		return
	}
	window := gapWindow{}
	if in.Start != "" {
		at, err := time.Parse("15:04", in.Start)
		if err != nil {
			fail(w, http.StatusBadRequest, "start must be HH:MM")
			return
		}
		minute := at.Hour()*60 + at.Minute()
		window = gapWindow{earliest: minute, latest: minute}
	}
	weekA, weekB := weekPair(day)
	demand, err := s.careCoverage(r, weekA, "", true)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the care demand")
		return
	}
	idx := slices.IndexFunc(demand, func(d OpenDemand) bool { return d.SlotID == in.SlotID })
	if idx < 0 {
		fail(w, http.StatusNotFound, "care slot not found")
		return
	}
	card := demand[idx]
	if !draggable(card) || card.Minutes == nil {
		writeCareProblem(w, http.StatusUnprocessableEntity, "Dieser Bedarfseinsatz lässt sich nicht auf der Tafel ablegen")
		return
	}
	if in.Start == "" {
		window = suggestionWindow(card)
	}

	board, err := s.boardOf(r, day, boardFilter{noDemand: true})
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the board")
		return
	}
	facts, err := s.suggestionFacts(r, card, board.Rows, weekA, weekB.AddDate(0, 0, 7))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the board")
		return
	}
	mondays := map[string]time.Time{"a": weekA, "b": weekB}
	cells := []boardCell{}
	for _, row := range board.Rows {
		switch {
		case !row.Editable:
		case in.Cell != nil:
			if row.EmployeeID == in.Cell.EmployeeID {
				cells = append(cells, facts.dropCell(row, card, window, in, mondays))
			}
		case !slices.Contains(facts.excluded, row.EmployeeID):
			cells = append(cells, facts.cellsOf(row, card, window, in.Start != "", mondays, nil)...)
		}
	}
	if in.Cell != nil && len(cells) == 0 {
		fail(w, http.StatusNotFound, "employee not found")
		return
	}
	orderBoardCells(cells)
	facts.routeBest(cells)
	out := make([]BoardSuggestion, len(cells))
	for i, cell := range cells {
		out[i] = cell.BoardSuggestion
	}
	writeJSON(w, http.StatusOK, map[string]any{"cells": out})
}

// suggestionWindow is where the card may start: at its fixed start, within its
// time window, or anywhere in the planning day.
func suggestionWindow(card OpenDemand) gapWindow {
	switch {
	case card.TimeFrom != nil && card.TimeTo != nil:
		return gapWindow{earliest: clockMinutes(*card.TimeFrom), latest: clockMinutes(*card.TimeTo)}
	case card.TimeFrom != nil:
		return gapWindow{earliest: clockMinutes(*card.TimeFrom), latest: clockMinutes(*card.TimeFrom)}
	}
	return planningDay
}

// clockMinutes is "HH:MM" as minutes since midnight.
func clockMinutes(clock string) int {
	var h, m int
	fmt.Sscanf(clock, "%d:%d", &h, &m)
	return h*60 + m
}

func minutesClock(minutes int) string { return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60) }

// suggestionFacts is what the cells are judged by besides the tours: positions,
// the client's preferences and the earlier visits at the client.
type suggestionFacts struct {
	// estimates measure every leg by Luftlinie; routes, set while a routing
	// service is configured, measure by road for the best cells.
	estimates  *boardDistances
	routes     *boardDistances
	clientPos  map[string]travel.Point
	homePos    map[string]travel.Point
	contractTo map[string]*time.Time
	absences   map[string][]period
	preferred  []string
	excluded   []string
	known      map[string]int
	regular    string
	target     travel.Point
}

func (s *Server) suggestionFacts(r *http.Request, card OpenDemand, rows []BoardRow, from, before time.Time) (*suggestionFacts, error) {
	tenant := claimsFrom(r.Context()).TenantID
	f := &suggestionFacts{
		estimates:  newBoardDistances(r.Context(), travel.Calculator{DetourFactor: s.cfg.RouteDetourFactor}),
		clientPos:  map[string]travel.Point{},
		homePos:    map[string]travel.Point{},
		contractTo: map[string]*time.Time{},
		known:      map[string]int{},
		target:     travel.Point{Lat: card.Lat, Lng: card.Lng},
	}
	if card.EmployeeID != nil {
		f.regular = *card.EmployeeID
	}
	if calc := s.tripCalculator(); calc.Router != nil {
		f.routes = newBoardDistances(r.Context(), calc)
	}
	clients, carers := []string{card.ClientID}, make([]string, 0, len(rows))
	for _, row := range rows {
		carers = append(carers, row.EmployeeID)
		for _, days := range row.Days {
			for _, day := range days {
				for _, visit := range day.Visits {
					clients = append(clients, visit.ClientID)
				}
			}
		}
	}
	q := s.q(r)
	positions, err := q.Query(r.Context(), `SELECT id::text, lat, lng FROM clients WHERE tenant_id=$1 AND id = ANY($2::uuid[])`, tenant, clients)
	if err != nil {
		return nil, err
	}
	defer positions.Close()
	for positions.Next() {
		var (
			id string
			p  travel.Point
		)
		if err := positions.Scan(&id, &p.Lat, &p.Lng); err != nil {
			return nil, err
		}
		f.clientPos[id] = p
	}
	if err := positions.Err(); err != nil {
		return nil, err
	}
	positions.Close()

	homes, err := q.Query(r.Context(), `SELECT id::text, home_lat, home_lng, contract_end FROM employees WHERE tenant_id=$1 AND id = ANY($2::uuid[])`, tenant, carers)
	if err != nil {
		return nil, err
	}
	defer homes.Close()
	for homes.Next() {
		var (
			id  string
			p   travel.Point
			end *time.Time
		)
		if err := homes.Scan(&id, &p.Lat, &p.Lng, &end); err != nil {
			return nil, err
		}
		f.homePos[id], f.contractTo[id] = p, end
	}
	if err := homes.Err(); err != nil {
		return nil, err
	}
	homes.Close()

	if err := q.QueryRow(r.Context(), `
		SELECT ARRAY(SELECT x::text FROM unnest(preferred_employee_ids) x), ARRAY(SELECT x::text FROM unnest(excluded_employee_ids) x)
		FROM clients WHERE tenant_id=$1 AND id=$2`, tenant, card.ClientID).Scan(&f.preferred, &f.excluded); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	visits, err := q.Query(r.Context(), `
		SELECT employee_id::text, count(*) FROM visits
		WHERE tenant_id=$1 AND client_id=$2 AND status='completed' AND employee_id IS NOT NULL GROUP BY employee_id`, tenant, card.ClientID)
	if err != nil {
		return nil, err
	}
	defer visits.Close()
	for visits.Next() {
		var (
			id string
			n  int
		)
		if err := visits.Scan(&id, &n); err != nil {
			return nil, err
		}
		f.known[id] = n
	}
	if err := visits.Err(); err != nil {
		return nil, err
	}
	visits.Close()
	f.absences, err = s.approvedAbsencesBetween(r, from, before)
	return f, err
}

// cellsOf judges the working days of both weeks of a carer. fixedStart says the
// time was asked for, so a cell that does not fit names that time as the reason.
func (f *suggestionFacts) cellsOf(row BoardRow, card OpenDemand, window gapWindow, fixedStart bool, mondays map[string]time.Time, only *boardCellRef) []boardCell {
	var cells []boardCell
	first := strings.Fields(row.Name)[0]
	today := truncateDay(time.Now())
	duration := *card.Minutes
	for _, name := range []string{"a", "b"} {
		ist := row.A.IstHours
		if name == "b" {
			ist = row.B.IstHours
		}
		for i := 0; i < boardSuggestionDays || only != nil && i < 7; i++ {
			if only != nil && (only.Week != name || only.Weekday != i+1) {
				continue
			}
			day := mondays[name].AddDate(0, 0, i)
			tour := row.Days[name][i]
			if only == nil && (day.Before(today) || tour.Blocked != nil && *tour.Blocked != blockedAbsent) {
				continue
			}
			cell := boardCell{
				BoardSuggestion: BoardSuggestion{EmployeeID: row.EmployeeID, Week: name, Weekday: i + 1,
					RemainingHours: round2(row.WeeklyHours - ist), Conflicts: []string{}, Warnings: []string{}, Reasons: []string{}},
				name: row.Name, known: f.known[row.EmployeeID], group: 2,
			}
			switch {
			case row.EmployeeID == f.regular:
				cell.group = 0
			case slices.Contains(f.preferred, row.EmployeeID):
				cell.group = 1
			}
			if only != nil {
				if problem := dropProblem(first, day, today, tour); problem != "" {
					cell.Conflicts = append(cell.Conflicts, problem)
					cells = append(cells, cell)
					continue
				}
			}
			stops := make([]gapStop, len(tour.Visits))
			for j, visit := range tour.Visits {
				stops[j] = gapStop{start: clockMinutes(visit.Start), end: clockMinutes(visit.End), km: -1}
				if d, ok := f.estimates.between(f.clientPos[visit.ClientID], f.target); ok {
					stops[j].km = d.Km
				}
			}
			start, ok := findGap(stops, duration, window)
			if !ok {
				switch {
				case (fixedStart || window.earliest == window.latest) && overlapsStop(stops, window.earliest, duration):
					cell.Conflicts = append(cell.Conflicts, first+" ist um "+minutesClock(window.earliest)+" schon eingeplant")
				case fixedStart || window.earliest == window.latest:
					cell.Conflicts = append(cell.Conflicts, "kein freies Zeitfenster um "+minutesClock(window.earliest))
				default:
					cell.Conflicts = append(cell.Conflicts, "kein freies Zeitfenster zwischen "+minutesClock(window.earliest)+" und "+minutesClock(window.latest))
				}
				cells = append(cells, cell)
				continue
			}
			cell.Fits, cell.Start, cell.End = true, minutesClock(start), minutesClock(start+duration)
			f.judge(&cell, row, first, tour, start, duration, day, ist)
			cells = append(cells, cell)
		}
	}
	return cells
}

// dropProblem is why nothing can be dropped on the day, or "".
func dropProblem(first string, day, today time.Time, tour BoardDay) string {
	switch {
	case day.Before(today):
		return "Der Tag liegt in der Vergangenheit"
	case tour.Blocked != nil && *tour.Blocked == blockedNotEmployed:
		return first + " ist an diesem Tag nicht beschäftigt"
	}
	return ""
}

// overlapsStop reports whether a visit of duration minutes from start overlaps
// a stop of the tour.
func overlapsStop(stops []gapStop, start, duration int) bool {
	return slices.ContainsFunc(stops, func(stop gapStop) bool { return stop.start < start+duration && stop.end > start })
}

// dropCell judges the one cell a card is dropped on. A series that runs every
// week is judged in the other week of the pair at the same time too; its
// conflicts and warnings are those of both weeks.
func (f *suggestionFacts) dropCell(row BoardRow, card OpenDemand, window gapWindow, in boardSuggestionRequest, mondays map[string]time.Time) boardCell {
	ref := *in.Cell
	cells := f.cellsOf(row, card, window, in.Start != "", mondays, &ref)
	cell := cells[0]
	if slices.Contains(f.excluded, row.EmployeeID) {
		cell.Warnings = append(cell.Warnings, "Der Kunde möchte diese Betreuungskraft nicht")
	}
	weekly := card.IntervalWeeks != nil && *card.IntervalWeeks == 1
	if in.IntervalWeeks != nil {
		weekly = *in.IntervalWeeks == 1
	}
	if weekly && cell.Fits {
		start := clockMinutes(cell.Start)
		other := f.cellsOf(row, card, gapWindow{earliest: start, latest: start}, true, mondays, &boardCellRef{EmployeeID: ref.EmployeeID, Week: otherWeek(ref.Week), Weekday: ref.Weekday})[0]
		cell.Warnings = dedupe(append(cell.Warnings, other.Warnings...))
		if !other.Fits {
			cell.Fits, cell.Conflicts = false, dedupe(append(cell.Conflicts, other.Conflicts...))
		}
	}
	cell.Warnings = dedupe(cell.Warnings)
	if cell.Fits {
		cell.Rank = 1
	}
	return cell
}

// judge fills the detour, the warnings and the reasons of a cell that fits.
func (f *suggestionFacts) judge(cell *boardCell, row BoardRow, first string, tour BoardDay, start, duration int, day time.Time, ist float64) {
	if tour.Blocked != nil && *tour.Blocked == blockedUnavailable {
		cell.Warnings = append(cell.Warnings, first+" ist "+germanWeekdayAdverbs[day.Weekday()%7]+" nicht verfügbar")
	}
	if tour.Blocked != nil && *tour.Blocked == blockedAbsent {
		cell.Warnings = append(cell.Warnings, first+" ist am "+day.Format("02.01.")+" abwesend")
		for _, p := range f.absences[row.EmployeeID] {
			if absentOn([]period{p}, day) {
				cell.Warnings[len(cell.Warnings)-1] = first + " ist vom " + p.start.Format("02.01.") + " bis " + p.end.Format("02.01.2006") + " abwesend"
			}
		}
	}
	hours := float64(duration) / 60
	week := strings.ToUpper(cell.Week)
	switch {
	case row.MaxWeeklyHours != nil && ist+hours > *row.MaxWeeklyHours:
		cell.Warnings = append(cell.Warnings, fmt.Sprintf("Wochenstunden überschritten: %s hätte %s Std. in Woche %s, erlaubt sind höchstens %s Std.",
			first, germanHours(ist+hours), week, germanHours(*row.MaxWeeklyHours)))
	case ist+hours > row.WeeklyHours:
		cell.Warnings = append(cell.Warnings, fmt.Sprintf("Wochenstunden überschritten: %s hätte %s Std. in Woche %s, vereinbart sind %s Std.",
			first, germanHours(ist+hours), week, germanHours(row.WeeklyHours)))
	}
	if end := f.contractTo[row.EmployeeID]; end != nil {
		cell.Warnings = append(cell.Warnings, "Die Befristung von "+first+" endet am "+end.Format("02.01.2006"))
	}

	if cell.group == 0 {
		cell.Reasons = append(cell.Reasons, reasonRegularCarer)
	}
	if cell.group == 1 {
		cell.Reasons = append(cell.Reasons, reasonPreferred)
	}
	cell.Reasons = append(cell.Reasons, "passt "+cell.Start+"–"+cell.End)
	cell.tour, cell.startMin, cell.endMin = tour, start, start+duration
	cell.detourAt = len(cell.Reasons)
	cell.Reasons = append(cell.Reasons, "")
	f.setDetour(cell, f.estimates)
	if cell.RemainingHours > 0 {
		cell.Reasons = append(cell.Reasons, germanHours(cell.RemainingHours)+" Std. bis Soll")
	}
	if reason := knownReason(cell.known); reason != "" {
		cell.Reasons = append(cell.Reasons, reason)
	}
}

// setDetour measures the detour of the cell with the distances and words it.
// While a routing service is configured, a cell measured by Luftlinie is marked
// with ≈, because its way is an estimate next to routed ones.
func (f *suggestionFacts) setDetour(cell *boardCell, distances *boardDistances) {
	km, source, ok := f.detour(distances, cell.tour, cell.EmployeeID, cell.startMin, cell.endMin)
	if !ok {
		cell.DetourKm, cell.DetourMinutes, cell.DistanceSource = nil, nil, ""
		cell.Reasons[cell.detourAt] = "Weg unbekannt"
		return
	}
	minutes := int(math.Round(km * 60 / boardKmPerHour))
	cell.DetourKm, cell.DetourMinutes, cell.DistanceSource = &km, &minutes, source
	text := "kein Umweg"
	if km > 0 {
		text = "+" + germanHours(km) + " km Umweg"
	}
	if f.routes != nil && source != travel.SourceRouting {
		text = "≈ " + text
	}
	cell.Reasons[cell.detourAt] = text
}

// routeBest measures the detour of the best cells by road, all at once and
// within routeBudget; a cell whose legs are not answered in time keeps its
// estimate. The cells are ordered again afterwards.
func (f *suggestionFacts) routeBest(cells []boardCell) {
	if f.routes == nil {
		return
	}
	ctx, cancel := context.WithTimeout(f.routes.ctx, routeBudget)
	defer cancel()
	f.routes.ctx = ctx
	var wg sync.WaitGroup
	for i := 0; i < len(cells) && i < routedCells && cells[i].Fits; i++ {
		wg.Add(1)
		go func(cell *boardCell) {
			defer wg.Done()
			f.setDetour(cell, f.routes)
		}(&cells[i])
	}
	wg.Wait()
	orderBoardCells(cells)
}

// detour is the extra distance of the tour when the visit between start and
// end is added: from the stop before to the new client and on to the stop
// after, less the way between the two stops. The tour begins and ends at the
// home of the carer. ok is false while a position needed for it is missing.
func (f *suggestionFacts) detour(distances *boardDistances, tour BoardDay, employeeID string, start, end int) (km float64, source string, ok bool) {
	home := f.homePos[employeeID]
	before, after := home, home
	latestEnd, earliestStart := -1, 24*60+1
	for _, visit := range tour.Visits {
		vs, ve := clockMinutes(visit.Start), clockMinutes(visit.End)
		if ve <= start && ve > latestEnd {
			before, latestEnd = f.clientPos[visit.ClientID], ve
		}
		if vs >= end && vs < earliestStart {
			after, earliestStart = f.clientPos[visit.ClientID], vs
		}
	}
	in, ok1 := distances.between(before, f.target)
	out, ok2 := distances.between(f.target, after)
	direct, ok3 := travel.Distance{Source: travel.SourceRouting}, before.Valid()
	if before != after {
		direct, ok3 = distances.between(before, after)
	}
	if !ok1 || !ok2 || !ok3 {
		return 0, "", false
	}
	source = travel.SourceRouting
	if in.Source != source || out.Source != source || direct.Source != source {
		source = travel.SourceEstimate
	}
	return math.Max(0, round1(in.Km+out.Km-direct.Km)), source, true
}
