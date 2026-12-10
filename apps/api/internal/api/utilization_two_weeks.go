package api

import (
	"math"
	"net/http"
	"time"
)

// unevenAboveHours is the largest difference in planned hours between week A
// and week B that still counts as evenly distributed.
const unevenAboveHours = 2.0

// weekPair returns the Mondays of the pair of weeks day belongs to: week A is
// an odd ISO calendar week, week B the one after it. An even week leads back
// to the odd week before it, week 53 pairs with the following week 1.
func weekPair(day time.Time) (a, b time.Time) {
	a = mondayOf(day)
	if _, week := a.ISOWeek(); week%2 == 0 {
		a = a.AddDate(0, 0, -7)
	}
	return a, a.AddDate(0, 0, 7)
}

// weeklyTarget derives the target hours of the week starting on monday with
// the rules of monthlyTarget: the contractual weekly hours, reduced by the
// share of working days outside the employment and within approved absences.
func weeklyTarget(weeklyHours float64, start time.Time, exit *time.Time, absent []period, monday time.Time) float64 {
	due, total := dueWorkingDays(start, exit, absent, monday, monday.AddDate(0, 0, 6))
	if total == 0 {
		return 0
	}
	return weeklyHours * due / total
}

// isUneven reports whether the difference of planned hours between the two weeks is too large.
func isUneven(difference float64) bool { return math.Abs(difference) > unevenAboveHours }

func twoWeeksWeek(monday time.Time) TwoWeeksWeek {
	_, week := monday.ISOWeek()
	return TwoWeeksWeek{Start: monday.Format(dayLayout), ISOWeek: week}
}

func (w *WeekHours) add(o WeekHours) {
	w.TargetHours += o.TargetHours
	w.PlannedHours += o.PlannedHours
	w.ActualHours += o.ActualHours
}

func (w WeekHours) rounded() WeekHours {
	return WeekHours{TargetHours: round2(w.TargetHours), PlannedHours: round1(w.PlannedHours), ActualHours: round1(w.ActualHours)}
}

// utilizationTwoWeeks lists target, planned and worked hours per carer for the
// pair of weeks around ?week=, with the same visibility and filters as the
// monthly utilization. Carers who left before the pair or have no weekly hours
// appear only when they have visits in it.
func (s *Server) utilizationTwoWeeks(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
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
	weekA, weekB := weekPair(day)
	end := weekB.AddDate(0, 0, 7)

	absences, err := s.approvedAbsencesBetween(r, weekA, end)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load utilization")
		return
	}
	const planned = `v.status IN ('planned','in_progress','completed')`
	const planHours = `EXTRACT(EPOCH FROM (v.planned_end-v.planned_start))/3600.0`
	const workedHours = `v.status='completed' AND v.actual_end IS NOT NULL`
	const workedLength = `EXTRACT(EPOCH FROM (v.actual_end-v.actual_start))/3600.0`
	rows, err := s.q(r).Query(r.Context(), `
		SELECT e.id::text, e.first_name || ' ' || e.last_name, e.team, e.location, e.employment_type, e.weekly_hours, e.start_date, e.exit_date,
		       COALESCE(SUM(CASE WHEN `+planned+` AND v.planned_start < $3 THEN `+planHours+` END),0),
		       COALESCE(SUM(CASE WHEN `+planned+` AND v.planned_start >= $3 THEN `+planHours+` END),0),
		       COALESCE(SUM(CASE WHEN `+workedHours+` AND v.planned_start < $3 THEN `+workedLength+` END),0),
		       COALESCE(SUM(CASE WHEN `+workedHours+` AND v.planned_start >= $3 THEN `+workedLength+` END),0)
		FROM employees e
		LEFT JOIN visits v ON v.employee_id=e.id AND v.tenant_id=e.tenant_id
		     AND v.planned_start >= $2 AND v.planned_start < $4
		WHERE e.tenant_id=$1 AND e.active=true AND `+employeeFilterCond("e.", "e.id", 5)+`
		  AND ($11 = '' OR e.employment_type=$11)
		GROUP BY e.id, e.first_name, e.last_name, e.team, e.location, e.employment_type, e.weekly_hours, e.start_date, e.exit_date
		HAVING COUNT(v.id) FILTER (WHERE `+planned+`) > 0
		    OR ((e.exit_date IS NULL OR e.exit_date >= $2) AND e.weekly_hours > 0)
		ORDER BY e.last_name, e.first_name`,
		append(append([]any{c.TenantID, weekA, weekB, end}, employeeFilterArgs(c, q.Get("team"), q.Get("location"), "")...), employmentType)...)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load utilization")
		return
	}
	defer rows.Close()

	resp := TwoWeeksResponse{WeekA: twoWeeksWeek(weekA), WeekB: twoWeeksWeek(weekB), Items: make([]TwoWeeksItem, 0, 32)}
	for rows.Next() {
		var item TwoWeeksItem
		var weekly float64
		var start time.Time
		var exit *time.Time
		if err := rows.Scan(&item.EmployeeID, &item.Name, &item.Team, &item.Location, &item.EmploymentType, &weekly, &start, &exit,
			&item.A.PlannedHours, &item.B.PlannedHours, &item.A.ActualHours, &item.B.ActualHours); err != nil {
			fail(w, http.StatusInternalServerError, "could not read utilization")
			return
		}
		item.A.TargetHours = weeklyTarget(weekly, start, exit, absences[item.EmployeeID], weekA)
		item.B.TargetHours = weeklyTarget(weekly, start, exit, absences[item.EmployeeID], weekB)
		item.A, item.B = item.A.rounded(), item.B.rounded()
		item.PlannedDifference = round1(item.A.PlannedHours - item.B.PlannedHours)
		item.Uneven = isUneven(item.PlannedDifference)
		resp.Totals.A.add(item.A)
		resp.Totals.B.add(item.B)
		if item.Uneven {
			resp.Totals.Uneven++
		}
		resp.Items = append(resp.Items, item)
	}
	if err := rows.Err(); err != nil {
		fail(w, http.StatusInternalServerError, "could not read utilization")
		return
	}
	resp.Totals.A, resp.Totals.B = resp.Totals.A.rounded(), resp.Totals.B.rounded()

	resp.Teams, resp.Locations, err = s.employeeFilterOptions(r, weekA)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load utilization")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}
