package api

import (
	"net/http"
	"time"
)

// OpenDemand is a client whose series do not cover the care demand in a week.
// The figures are per week: a 14-day series counts half a visit and half its
// minutes in every week, also in the one it does not run in.
type OpenDemand struct {
	ClientID              string   `json:"clientId"`
	ClientName            string   `json:"clientName"`
	City                  string   `json:"city"`
	Visits                int      `json:"visits"`
	IntervalWeeks         int      `json:"intervalWeeks"`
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

// openDemandSQL compares need and plan in halves of a visit and of a minute,
// so that a 14-day series (half a visit) and a 14-day demand are whole numbers
// and no float rounding turns a covered client into an open one. $1 is the
// tenant, $2 the Monday of the week, $3 one client or ” for all, $4 whether
// covered clients are left out.
//
// The plan is counted in slots: a series without a staffing pair is a slot of
// one carer, the series of one pair are one slot of as many carers as the pair
// has series in the week. A slot counts only when it has the carers the client
// needs, so a pair counts once and a single carer does not cover a client who
// needs two. A pair with one series left is a slot with a missing second carer.
const openDemandSQL = `
	WITH slots AS (
		SELECT a.client_id, count(*) AS carers, bool_or(a.staffing_pair_id IS NOT NULL) AS paired,
		       max(a.interval_weeks) AS interval_weeks,
		       max(extract(epoch FROM a.end_time - a.start_time)::int / 60) AS minutes
		FROM assignments a
		WHERE a.tenant_id=$1 AND a.active
		  AND a.valid_from <= $2::date + 6 AND (a.valid_to IS NULL OR a.valid_to >= $2::date)
		GROUP BY a.client_id, COALESCE(a.staffing_pair_id, a.id)
	), plan AS (
		SELECT cl.id AS client_id,
		       COALESCE(sum(2 / s.interval_weeks) FILTER (WHERE s.carers >= cl.care_staff), 0) AS visits2,
		       COALESCE(sum(s.minutes * 2 / s.interval_weeks) FILTER (WHERE s.carers >= cl.care_staff), 0) AS minutes2,
		       count(*) FILTER (WHERE s.paired AND s.carers = 1) AS incomplete
		FROM clients cl
		LEFT JOIN slots s ON s.client_id=cl.id
		WHERE cl.tenant_id=$1
		GROUP BY cl.id, cl.care_staff
	)
	SELECT cl.id::text, cl.first_name || ' ' || cl.last_name, cl.city,
	       cl.care_visits, cl.care_interval_weeks, cl.care_minutes,
	       cl.care_visits * 2 / cl.care_interval_weeks, p.visits2,
	       cl.care_visits * 2 / cl.care_interval_weeks * cl.care_minutes, p.minutes2,
	       cl.care_staff, p.incomplete, cl.care_service_type_id::text, st.name
	FROM clients cl JOIN plan p ON p.client_id=cl.id
	LEFT JOIN service_types st ON st.tenant_id=cl.tenant_id AND st.id=cl.care_service_type_id
	WHERE cl.tenant_id=$1 AND cl.status='active' AND cl.archived_at IS NULL
	  AND cl.care_visits IS NOT NULL AND ($3 = '' OR cl.id::text = $3)
	  AND cl.start_date <= $2::date + 6 AND (cl.end_date IS NULL OR cl.end_date >= $2::date)
	  AND (NOT $4 OR p.visits2 < cl.care_visits * 2 / cl.care_interval_weeks
	       OR p.minutes2 < cl.care_visits * 2 / cl.care_interval_weeks * cl.care_minutes)
	ORDER BY cl.last_name, cl.first_name, cl.id`

// careCoverage compares the care demand with the series in the week that
// starts on the Monday week: one client (clientID) or all, only the open ones
// or every client with a demand.
func (s *Server) careCoverage(r *http.Request, week time.Time, clientID string, onlyOpen bool) ([]OpenDemand, error) {
	rows, err := s.q(r).Query(r.Context(), openDemandSQL, claimsFrom(r.Context()).TenantID, week.Format(dayLayout), clientID, onlyOpen)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]OpenDemand, 0, 32)
	for rows.Next() {
		var (
			d                                            OpenDemand
			needVisits2, plannedVisits2, plannedMinutes2 int
			needMinutes2                                 *int
		)
		if err := rows.Scan(&d.ClientID, &d.ClientName, &d.City, &d.Visits, &d.IntervalWeeks, &d.Minutes,
			&needVisits2, &plannedVisits2, &needMinutes2, &plannedMinutes2, &d.Staff, &d.IncompletePairs,
			&d.ServiceTypeID, &d.ServiceTypeName); err != nil {
			return nil, err
		}
		d.NeededVisitsPerWeek = float64(needVisits2) / 2
		d.PlannedVisitsPerWeek = float64(plannedVisits2) / 2
		d.PlannedMinutesPerWeek = float64(plannedMinutes2) / 2
		if needMinutes2 != nil {
			needed := float64(*needMinutes2) / 2
			d.NeededMinutesPerWeek = &needed
		}
		items = append(items, d)
	}
	return items, rows.Err()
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
