package api

import (
	"net/http"
	"time"
)

// OpenDemand is a client whose series do not cover the care demand in a week.
// The figures are per week: every pattern is converted to average visits per
// week (see visitRate), so a 14-day series counts half a visit and half its
// minutes in every week, also in the one it does not run in. The rhythm of the
// demand comes with the fields of CareDemand.
type OpenDemand struct {
	ClientID              string   `json:"clientId"`
	ClientName            string   `json:"clientName"`
	City                  string   `json:"city"`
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
	// Staff is the number of carers the client needs per visit; only a visit
	// with that many carers counts as planned. IncompletePairs is the number
	// of double-staffed series in the week that lost one carer.
	Staff           int     `json:"staff"`
	IncompletePairs int     `json:"incompletePairs"`
	ServiceTypeID   *string `json:"serviceTypeId"`
	ServiceTypeName *string `json:"serviceTypeName"`
}

// openDemandClientsSQL lists the active clients with a rhythm other than "nach
// Bedarf" whose contract touches the week. $1 is the tenant, $2 the Monday of
// the week, $3 one client or ” for all.
const openDemandClientsSQL = `
	SELECT cl.id::text, cl.first_name || ' ' || cl.last_name, cl.city,
	       cl.care_visits, cl.care_interval_weeks, cl.care_minutes, cl.care_staff,
	       cl.care_service_type_id::text, st.name,
	       cl.care_pattern, cl.care_weekdays, cl.care_daily_kind, cl.care_interval_days, cl.care_month_ordinal, cl.care_weekday, cl.care_skip_holidays
	FROM clients cl
	LEFT JOIN service_types st ON st.tenant_id=cl.tenant_id AND st.id=cl.care_service_type_id
	WHERE cl.tenant_id=$1 AND cl.status='active' AND cl.archived_at IS NULL
	  AND cl.care_pattern IS NOT NULL AND cl.care_pattern <> 'on_demand' AND ($3 = '' OR cl.id::text = $3)
	  AND cl.start_date <= $2::date + 6 AND (cl.end_date IS NULL OR cl.end_date >= $2::date)
	ORDER BY cl.last_name, cl.first_name, cl.id`

// openDemandSeriesSQL lists the active series that run in the week. A double
// staffing is the series of one staffing pair, which count together as one
// slot with as many carers as the pair has series in the week.
const openDemandSeriesSQL = `
	SELECT a.client_id::text, COALESCE(a.staffing_pair_id, a.id)::text, a.staffing_pair_id IS NOT NULL,
	       extract(epoch FROM a.end_time - a.start_time)::int / 60,
	       a.pattern, COALESCE(cardinality(a.weekdays), 0), a.interval_weeks, COALESCE(a.daily_kind, ''), COALESCE(a.interval_days, 0)
	FROM assignments a
	WHERE a.tenant_id=$1 AND a.active
	  AND a.valid_from <= $2::date + 6 AND (a.valid_to IS NULL OR a.valid_to >= $2::date)
	  AND ($3 = '' OR a.client_id::text = $3)`

// careSlot is what a series, or the series of a staffing pair, plans per week.
type careSlot struct {
	carers  int
	paired  bool
	minutes int
	rate    visitRate
}

// careCoverage compares the care demand with the series in the week that
// starts on the Monday week: one client (clientID) or all, only the open ones
// or every client with a demand. A slot counts only when it has the carers the
// client needs, so a pair counts once and a single carer does not cover a
// client who needs two. Visits and minutes are compared on two decimals.
func (s *Server) careCoverage(r *http.Request, week time.Time, clientID string, onlyOpen bool) ([]OpenDemand, error) {
	tenant, day := claimsFrom(r.Context()).TenantID, week.Format(dayLayout)
	slots, err := s.careSlots(r, tenant, day, clientID)
	if err != nil {
		return nil, err
	}
	rows, err := s.q(r).Query(r.Context(), openDemandClientsSQL, tenant, day, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]OpenDemand, 0, 32)
	for rows.Next() {
		var (
			d       OpenDemand
			read    careDemandRead
			demand  CareDemand
			scanned = []any{&d.ClientID, &d.ClientName, &d.City, &d.Visits, &d.IntervalWeeks, &d.Minutes, &d.Staff, &d.ServiceTypeID, &d.ServiceTypeName}
		)
		if err := rows.Scan(append(scanned, read.targets()...)...); err != nil {
			return nil, err
		}
		read.apply(&demand)
		d.Pattern, d.Weekdays, d.DailyKind, d.IntervalDays, d.MonthOrdinal, d.Weekday, d.SkipHolidays =
			demand.Pattern, demand.Weekdays, demand.DailyKind, demand.IntervalDays, demand.MonthOrdinal, demand.Weekday, demand.SkipHolidays
		if d.Pattern == patternWeekly {
			d.Pattern = ""
		}
		demand.Visits, demand.IntervalWeeks = d.Visits, d.IntervalWeeks
		needVisits := demand.rate().perWeek()
		d.NeededVisitsPerWeek = round2(needVisits)
		if d.Minutes != nil {
			needed := round2(needVisits * float64(*d.Minutes))
			d.NeededMinutesPerWeek = &needed
		}
		var planVisits, planMinutes float64
		for _, slot := range slots[d.ClientID] {
			if slot.carers < d.Staff {
				continue
			}
			planVisits += slot.rate.perWeek()
			planMinutes += slot.rate.perWeek() * float64(slot.minutes)
		}
		for _, slot := range slots[d.ClientID] {
			if slot.paired && slot.carers == 1 {
				d.IncompletePairs++
			}
		}
		d.PlannedVisitsPerWeek, d.PlannedMinutesPerWeek = round2(planVisits), round2(planMinutes)
		open := d.PlannedVisitsPerWeek < d.NeededVisitsPerWeek ||
			d.NeededMinutesPerWeek != nil && d.PlannedMinutesPerWeek < *d.NeededMinutesPerWeek
		if onlyOpen && !open {
			continue
		}
		items = append(items, d)
	}
	return items, rows.Err()
}

// careSlots reads the series of the week and groups them into slots by client.
func (s *Server) careSlots(r *http.Request, tenant, day, clientID string) (map[string][]careSlot, error) {
	rows, err := s.q(r).Query(r.Context(), openDemandSeriesSQL, tenant, day, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type key struct{ client, slot string }
	index := map[key]int{}
	slots := map[string][]careSlot{}
	for rows.Next() {
		var (
			client, slot string
			paired       bool
			minutes      int
			rate         visitRate
			weekdays     int
		)
		if err := rows.Scan(&client, &slot, &paired, &minutes, &rate.Kind, &weekdays, &rate.IntervalWeeks, &rate.DailyKind, &rate.IntervalDays); err != nil {
			return nil, err
		}
		rate.Visits = weekdays
		k := key{client, slot}
		if i, seen := index[k]; seen {
			slots[client][i].carers++
			slots[client][i].minutes = max(slots[client][i].minutes, minutes)
			continue
		}
		index[k] = len(slots[client])
		slots[client] = append(slots[client], careSlot{carers: 1, paired: paired, minutes: minutes, rate: rate})
	}
	return slots, rows.Err()
}

// openCareDemand lists the active clients whose series do not cover their care
// demand in the week of ?week=, by default the current one.
func (s *Server) openCareDemand(w http.ResponseWriter, r *http.Request) {
	week := parseWeekStart(r.URL.Query().Get("week"))
	items, err := s.careCoverage(r, week, "", true)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the open care demand")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"weekStart": week.Format(dayLayout), "items": items})
}
