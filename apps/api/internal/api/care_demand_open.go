package api

import (
	"net/http"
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
}

// openDemandSQL compares need and plan in halves of a visit and of a minute,
// so that a 14-day series (half a visit) and a 14-day demand are whole numbers
// and no float rounding turns a covered client into an open one. $1 is the
// tenant, $2 the Monday of the week.
const openDemandSQL = `
	WITH plan AS (
		SELECT cl.id AS client_id,
		       COALESCE(sum(2 / a.interval_weeks), 0) AS visits2,
		       COALESCE(sum(extract(epoch FROM a.end_time - a.start_time)::int / 60 * 2 / a.interval_weeks), 0) AS minutes2
		FROM clients cl
		LEFT JOIN assignments a ON a.tenant_id=cl.tenant_id AND a.client_id=cl.id AND a.active
		     AND a.valid_from <= $2::date + 6 AND (a.valid_to IS NULL OR a.valid_to >= $2::date)
		WHERE cl.tenant_id=$1
		GROUP BY cl.id
	)
	SELECT cl.id::text, cl.first_name || ' ' || cl.last_name, cl.city,
	       cl.care_visits, cl.care_interval_weeks, cl.care_minutes,
	       cl.care_visits * 2 / cl.care_interval_weeks, p.visits2,
	       cl.care_visits * 2 / cl.care_interval_weeks * cl.care_minutes, p.minutes2
	FROM clients cl JOIN plan p ON p.client_id=cl.id
	WHERE cl.tenant_id=$1 AND cl.status='active' AND cl.archived_at IS NULL
	  AND cl.care_visits IS NOT NULL
	  AND cl.start_date <= $2::date + 6 AND (cl.end_date IS NULL OR cl.end_date >= $2::date)
	  AND (p.visits2 < cl.care_visits * 2 / cl.care_interval_weeks
	       OR p.minutes2 < cl.care_visits * 2 / cl.care_interval_weeks * cl.care_minutes)
	ORDER BY cl.last_name, cl.first_name, cl.id`

// openCareDemand lists the active clients whose series do not cover their care
// demand in the week of ?week=, by default the current one.
func (s *Server) openCareDemand(w http.ResponseWriter, r *http.Request) {
	week := parseWeekStart(r.URL.Query().Get("week"))
	rows, err := s.q(r).Query(r.Context(), openDemandSQL, claimsFrom(r.Context()).TenantID, week.Format(dayLayout))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load the open care demand")
		return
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
			&needVisits2, &plannedVisits2, &needMinutes2, &plannedMinutes2); err != nil {
			fail(w, http.StatusInternalServerError, "could not read the open care demand")
			return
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
	if err := rows.Err(); err != nil {
		fail(w, http.StatusInternalServerError, "could not read the open care demand")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"weekStart": week.Format(dayLayout), "items": items})
}
