package api

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

// OpenDemand is one care demand slot of a client whose series do not cover it
// in a week: a client with two uncovered slots has two entries. The figures
// are per week: every pattern is converted to average visits per week (see
// visitRate), so a 14-day series counts half a visit and half its minutes in
// every week, also in the one it does not run in. The rhythm comes with the
// fields of CareDemand, the time and the regular carer with those of
// CareSlot. Lat and Lng are the coordinates of the client; the planning board
// uses them to place the slot on a map.
type OpenDemand struct {
	ClientID   string  `json:"clientId"`
	ClientName string  `json:"clientName"`
	City       string  `json:"city"`
	Lat        float64 `json:"lat"`
	Lng        float64 `json:"lng"`
	// SlotID and SlotLabel name the slot ("Einsatz 1", "morgens"), TimeFrom and
	// TimeTo its start time or window, EmployeeID its regular carer.
	SlotID                string   `json:"slotId"`
	SlotLabel             string   `json:"slotLabel"`
	TimeFrom              *string  `json:"timeFrom"`
	TimeTo                *string  `json:"timeTo"`
	EmployeeID            *string  `json:"employeeId"`
	EmployeeName          *string  `json:"employeeName"`
	EmployeeActive        *bool    `json:"employeeActive,omitempty"`
	Visits                *int     `json:"visits"`
	IntervalWeeks         *int     `json:"intervalWeeks"`
	Pattern               string   `json:"pattern,omitempty"`
	Weekdays              []int    `json:"weekdays,omitempty"`
	DailyKind             string   `json:"dailyKind,omitempty"`
	IntervalDays          *int     `json:"intervalDays,omitempty"`
	MonthOrdinal          *int     `json:"monthOrdinal,omitempty"`
	Weekday               *int     `json:"weekday,omitempty"`
	SkipHolidays          bool     `json:"skipHolidays,omitempty"`
	Minutes               *int     `json:"minutes"`
	NeededVisitsPerWeek   float64  `json:"neededVisitsPerWeek"`
	PlannedVisitsPerWeek  float64  `json:"plannedVisitsPerWeek"`
	NeededMinutesPerWeek  *float64 `json:"neededMinutesPerWeek"`
	PlannedMinutesPerWeek float64  `json:"plannedMinutesPerWeek"`
	// Staff is the number of carers the slot needs per visit; only a visit
	// with that many carers counts as planned. IncompletePairs is the number
	// of double-staffed series of the slot in the week that lost one carer.
	Staff           int     `json:"staff"`
	IncompletePairs int     `json:"incompletePairs"`
	ServiceTypeID   *string `json:"serviceTypeId"`
	ServiceTypeName *string `json:"serviceTypeName"`
	// UnassignedSeries is the number of the client's series in the week that
	// belong to none of its slots; it is the same on every entry of the client.
	UnassignedSeries int `json:"unassignedSeries"`
}

// openDemandSlotsSQL lists the slots of the active clients whose contract
// touches the week, with the client. $1 is the tenant, $2 the Monday of the
// week, $3 one client or ” for all. Slots "nach Bedarf" are listed too: a
// series can belong to one and so must not count as without a slot.
const openDemandSlotsSQL = `
	SELECT cl.id::text, cl.first_name || ' ' || cl.last_name, cl.city, cl.lat, cl.lng, ` + careSlotColumns + `
	FROM client_care_slots s
	JOIN clients cl ON cl.tenant_id=s.tenant_id AND cl.id=s.client_id
	LEFT JOIN employees e ON e.tenant_id=s.tenant_id AND e.id=s.employee_id
	LEFT JOIN service_types st ON st.tenant_id=s.tenant_id AND st.id=s.care_service_type_id
	WHERE cl.tenant_id=$1 AND cl.status='active' AND cl.archived_at IS NULL AND ($3 = '' OR cl.id::text = $3)
	  AND cl.start_date <= $2::date + 6 AND (cl.end_date IS NULL OR cl.end_date >= $2::date)
	ORDER BY cl.last_name, cl.first_name, cl.id, s.position`

// openDemandSeriesSQL lists the active series that run in the week. A series
// that ends before it starts, as an exit leaves it, runs never. A double
// staffing is the series of one staffing pair, which count together as one
// planned series with as many carers as the pair has series in the week.
const openDemandSeriesSQL = `
	SELECT a.client_id::text, COALESCE(a.staffing_pair_id, a.id)::text, a.staffing_pair_id IS NOT NULL,
	       extract(epoch FROM a.end_time - a.start_time)::int / 60,
	       a.pattern, COALESCE(cardinality(a.weekdays), 0), a.interval_weeks, COALESCE(a.daily_kind, ''), COALESCE(a.interval_days, 0),
	       a.care_slot_id::text, to_char(a.start_time, 'HH24:MI')
	FROM assignments a
	WHERE a.tenant_id=$1 AND a.active
	  AND a.valid_from <= $2::date + 6 AND (a.valid_to IS NULL OR a.valid_to >= GREATEST($2::date, a.valid_from))
	  AND ($3 = '' OR a.client_id::text = $3)`

// plannedSeries is what a series, or the series of a staffing pair, plans per
// week. SlotID is the slot it was planned from or assigned to, "" if none;
// Start is its start time.
type plannedSeries struct {
	carers  int
	paired  bool
	minutes int
	rate    visitRate
	slotID  string
	start   string
}

// slotWindow is the time of a slot as far as the assignment of series needs it.
type slotWindow struct {
	id       string
	from, to string
}

// slotOfSeries is the slot a series counts for, or -1. The series belongs to
// the slot it carries; without one, to the only slot of its client; otherwise
// to the one slot whose start time is the start of the series or whose window,
// ends included, contains it. A start that fits no slot or several belongs to
// none, because counting it twice would cover a demand twice. The rhythm of the
// series plays no part: it counts through its visits per week.
func slotOfSeries(series plannedSeries, slots []slotWindow) int {
	if series.slotID != "" {
		for i, slot := range slots {
			if slot.id == series.slotID {
				return i
			}
		}
		return -1
	}
	if len(slots) == 1 {
		return 0
	}
	match := -1
	for i, slot := range slots {
		fits := slot.to == "" && slot.from != "" && slot.from == series.start ||
			slot.to != "" && slot.from <= series.start && series.start <= slot.to
		if !fits {
			continue
		}
		if match >= 0 {
			return -1
		}
		match = i
	}
	return match
}

// careCoverage compares the care demand of each slot with the series in the
// week that starts on the Monday week: one client (clientID) or all, only the
// open slots or every slot with a rhythm. A series counts only when it has the
// carers the slot needs, so a pair counts once and a single carer does not
// cover a slot that needs two. Visits and minutes are compared on two decimals.
func (s *Server) careCoverage(r *http.Request, week time.Time, clientID string, onlyOpen bool) ([]OpenDemand, error) {
	tenant, day := claimsFrom(r.Context()).TenantID, week.Format(dayLayout)
	series, err := s.plannedSeriesOf(r, tenant, day, clientID)
	if err != nil {
		return nil, err
	}
	rows, err := s.q(r).Query(r.Context(), openDemandSlotsSQL, tenant, day, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type clientSlots struct {
		id, name, city string
		lat, lng       float64
		slots          []CareSlot
	}
	var clients []*clientSlots
	byID := map[string]*clientSlots{}
	for rows.Next() {
		var (
			id, name, city string
			lat, lng       float64
		)
		slot, client, err := scanCareSlot(careSlotRow{rows, []any{&id, &name, &city, &lat, &lng}})
		if err != nil {
			return nil, err
		}
		c := byID[client]
		if c == nil {
			c = &clientSlots{id: id, name: name, city: city, lat: lat, lng: lng}
			byID[client] = c
			clients = append(clients, c)
		}
		c.slots = append(c.slots, slot)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	items := make([]OpenDemand, 0, 32)
	for _, c := range clients {
		windows := make([]slotWindow, len(c.slots))
		for i, slot := range c.slots {
			windows[i] = slotWindow{id: slot.ID, from: derefString(slot.TimeFrom), to: derefString(slot.TimeTo)}
		}
		planned := make([][]plannedSeries, len(c.slots))
		unassigned := 0
		for _, one := range series[c.id] {
			if i := slotOfSeries(one, windows); i >= 0 {
				planned[i] = append(planned[i], one)
			} else {
				unassigned++
			}
		}
		for i, slot := range c.slots {
			if slot.kind() == "" || slot.kind() == careOnDemand {
				continue
			}
			d := OpenDemand{
				ClientID: c.id, ClientName: c.name, City: c.city, Lat: c.lat, Lng: c.lng,
				SlotID: slot.ID, SlotLabel: slot.Label, TimeFrom: slot.TimeFrom, TimeTo: slot.TimeTo,
				EmployeeID: slot.EmployeeID, EmployeeName: slot.EmployeeName, EmployeeActive: slot.EmployeeActive,
				Visits: slot.Visits, IntervalWeeks: slot.IntervalWeeks, Pattern: slot.Pattern, Weekdays: slot.Weekdays,
				DailyKind: slot.DailyKind, IntervalDays: slot.IntervalDays, MonthOrdinal: slot.MonthOrdinal,
				Weekday: slot.Weekday, SkipHolidays: slot.SkipHolidays, Minutes: slot.Minutes, Staff: slot.Staff,
				ServiceTypeID: slot.ServiceTypeID, ServiceTypeName: slot.ServiceTypeName, UnassignedSeries: unassigned,
			}
			needVisits := slot.rate().perWeek()
			d.NeededVisitsPerWeek = round2(needVisits)
			if d.Minutes != nil {
				needed := round2(needVisits * float64(*d.Minutes))
				d.NeededMinutesPerWeek = &needed
			}
			var planVisits, planMinutes float64
			for _, one := range planned[i] {
				if one.paired && one.carers == 1 {
					d.IncompletePairs++
				}
				if one.carers < d.Staff {
					continue
				}
				planVisits += one.rate.perWeek()
				planMinutes += one.rate.perWeek() * float64(one.minutes)
			}
			d.PlannedVisitsPerWeek, d.PlannedMinutesPerWeek = round2(planVisits), round2(planMinutes)
			open := d.PlannedVisitsPerWeek < d.NeededVisitsPerWeek ||
				d.NeededMinutesPerWeek != nil && d.PlannedMinutesPerWeek < *d.NeededMinutesPerWeek
			if onlyOpen && !open {
				continue
			}
			items = append(items, d)
		}
	}
	return items, nil
}

// careSlotRow scans the leading columns of a row first, then a slot.
type careSlotRow struct {
	row    pgx.Rows
	leader []any
}

func (c careSlotRow) Scan(dest ...any) error { return c.row.Scan(append(c.leader, dest...)...) }

// plannedSeriesOf reads the series of the week and groups them by client.
func (s *Server) plannedSeriesOf(r *http.Request, tenant, day, clientID string) (map[string][]plannedSeries, error) {
	rows, err := s.q(r).Query(r.Context(), openDemandSeriesSQL, tenant, day, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type key struct{ client, series string }
	index := map[key]int{}
	planned := map[string][]plannedSeries{}
	for rows.Next() {
		var (
			client, series string
			paired         bool
			minutes        int
			rate           visitRate
			weekdays       int
			slot           *string
			start          string
		)
		if err := rows.Scan(&client, &series, &paired, &minutes, &rate.Kind, &weekdays, &rate.IntervalWeeks, &rate.DailyKind, &rate.IntervalDays, &slot, &start); err != nil {
			return nil, err
		}
		rate.Visits = weekdays
		k := key{client, series}
		if i, seen := index[k]; seen {
			planned[client][i].carers++
			planned[client][i].minutes = max(planned[client][i].minutes, minutes)
			continue
		}
		index[k] = len(planned[client])
		planned[client] = append(planned[client], plannedSeries{carers: 1, paired: paired, minutes: minutes, rate: rate, slotID: derefString(slot), start: start})
	}
	return planned, rows.Err()
}

// openCareDemand lists the care demand slots of active clients whose series do
// not cover them in the week of ?week=, by default the current one.
func (s *Server) openCareDemand(w http.ResponseWriter, r *http.Request) {
	week := parseWeekStart(r.URL.Query().Get("week"))
	items, err := s.careCoverage(r, week, "", true)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the open care demand")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"weekStart": week.Format(dayLayout), "items": items})
}
