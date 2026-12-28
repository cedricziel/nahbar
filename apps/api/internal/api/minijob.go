package api

import (
	"slices"
	"strings"
	"time"
)

// minijobLimit is the most a Minijob may earn per month from ValidFrom on.
type minijobLimit struct {
	ValidFrom string
	Cents     int
}

// minijobLimits are the limits of § 8 Abs. 1a SGB IV, oldest first: the
// statutory minimum wage times 130, divided by three and rounded up to full
// euros. The next minimum wage brings a new entry.
var minijobLimits = []minijobLimit{
	{"2025-01-01", 55600}, // minimum wage 12,82 €
	{"2026-01-01", 60300}, // minimum wage 13,90 €
	{"2027-01-01", 63300}, // minimum wage 14,60 €
}

// minijobWarningText is the whole warning for callers who may not see wages.
const minijobWarningText = "Minijob-Grenze überschritten"

// minijobSeriesMonths is how many months a new series is judged in: the one it
// starts in, often a partial one, and a quarter, which covers long months.
const minijobSeriesMonths = 4

// minijobLimitIn is the limit in the month, false before the first known one.
func minijobLimitIn(month time.Time) (int, bool) {
	day := month.Format(dayLayout)
	for _, limit := range slices.Backward(minijobLimits) {
		if limit.ValidFrom <= day {
			return limit.Cents, true
		}
	}
	return 0, false
}

// withoutWageAmounts cuts the earnings from Minijob warnings, for places whose
// readers may lack verguetung.lesen: the audit log and the assistant's tools.
func withoutWageAmounts(warnings []string) []string {
	out := make([]string, len(warnings))
	for i, warning := range warnings {
		out[i] = warning
		if before, _, found := strings.Cut(warning, minijobWarningText); found {
			out[i] = before + minijobWarningText
		}
	}
	return out
}

// minijobPlan is planned work about to be saved for an employee.
type minijobPlan struct {
	// Days are the days it adds, each with Hours, and Months the number of
	// months judged from the one of From on.
	Days   []time.Time
	Hours  float64
	From   time.Time
	Months int
	// VisitID is the visit being moved, SeriesID the series being replaced,
	// from From on when Splits is set and as a whole otherwise.
	VisitID, SeriesID string
	Splits            bool
}

// minijobVisitWarning judges the month of a visit landing on the employee.
func (e actionEnv) minijobVisitWarning(employeeID, visitID string, start, end time.Time) (string, error) {
	return e.minijobWarning(employeeID, minijobPlan{
		Days: []time.Time{localDay(start)}, Hours: end.Sub(start).Hours(), From: start, Months: 1, VisitID: visitID,
	})
}

// minijobSeriesWarning judges the first months of a new or changed series.
func (e actionEnv) minijobSeriesWarning(employeeID string, pattern seriesPattern, hours float64, seriesID string, splits bool) (string, error) {
	// Visits are created up to 14 days back (see ensureVisits).
	from := truncateDay(time.Now()).AddDate(0, 0, -14)
	if pattern.ValidFrom.After(from) {
		from = pattern.ValidFrom
	}
	last := monthStart(from).AddDate(0, minijobSeriesMonths, -1)
	if pattern.ValidTo != nil && pattern.ValidTo.Before(last) {
		last = *pattern.ValidTo
	}
	return e.minijobWarning(employeeID, minijobPlan{
		Days: seriesBindingDays(pattern, from, last), Hours: hours, From: from, Months: minijobSeriesMonths,
		SeriesID: seriesID, Splits: splits,
	})
}

// minijobWarning warns when an employee in a Minijob would earn more than the
// limit in a month the plan reaches. The amounts are only for callers who may
// see the wage. Without an hourly wage there is nothing to calculate.
func (e actionEnv) minijobWarning(employeeID string, plan minijobPlan) (string, error) {
	var employment, team string
	if err := e.Q.QueryRow(e.Ctx, `SELECT employment_type, team FROM employees WHERE tenant_id=$1 AND id=$2`,
		e.Claims.TenantID, employeeID).Scan(&employment, &team); err != nil {
		return "", err
	}
	if employment != "minijob" || len(plan.Days) == 0 {
		return "", nil
	}
	wageOn, err := e.hourlyWages(employeeID)
	if err != nil || wageOn == nil {
		return "", err
	}
	first := monthStart(plan.From)
	hours, err := e.workedAndPlannedHours(employeeID, first, first.AddDate(0, plan.Months, 0), plan)
	if err != nil {
		return "", err
	}
	touched := map[time.Time]bool{}
	for _, day := range plan.Days {
		touched[monthStart(day)] = true
	}
	for i := range plan.Months {
		month := first.AddDate(0, i, 0)
		limit, known := minijobLimitIn(month)
		if !known || !touched[month] {
			continue
		}
		earned := 0.0
		for day := month; day.Before(month.AddDate(0, 1, 0)); day = day.AddDate(0, 0, 1) {
			earned += hours[day.Format(dayLayout)] * float64(wageOn(day))
		}
		cents := int(earned + 0.5)
		if cents <= limit {
			continue
		}
		if !canReadWageOf(e.Claims, team) {
			return minijobWarningText, nil
		}
		return minijobWarningText + ": voraussichtlich " + euroFromCents(cents) + " im " + germanMonth(month) +
			", erlaubt sind " + euroFromCents(limit), nil
	}
	return "", nil
}

// hourlyWages returns the lookup of the employee's hourly wage with allowance
// in cents by day, nil when none was ever set.
func (e actionEnv) hourlyWages(employeeID string) (func(time.Time) int, error) {
	histories, err := e.wageHistories([]string{employeeID})
	wages := histories[employeeID]
	if err != nil || !slices.ContainsFunc(wages, func(w Wage) bool { return w.TotalHourlyCents != nil }) {
		return nil, err
	}
	return func(day time.Time) int {
		for _, w := range wages {
			if w.ValidFrom <= day.Format(dayLayout) {
				if w.TotalHourlyCents == nil {
					return 0
				}
				return *w.TotalHourlyCents
			}
		}
		return 0
	}, nil
}

// workedAndPlannedHours sums the hours of the employee per day from from to
// before until, as they will be once the plan is saved: visits with their
// actual times when completed, planned ones, and the days a series still gets
// a visit on.
func (e actionEnv) workedAndPlannedHours(employeeID string, from, until time.Time, plan minijobPlan) (map[string]float64, error) {
	hours, covered := map[string]float64{}, map[string]bool{}
	rows, err := e.Q.Query(e.Ctx, `
		SELECT v.id::text, COALESCE(v.assignment_id::text, ''), to_char(`+seriesDaySQL+`, 'YYYY-MM-DD'),
		       to_char(v.planned_start, 'YYYY-MM-DD'),
		       v.employee_id=$4::uuid AND v.status IN ('planned','in_progress','completed') AND `+boundVisitSQL+`,
		       (CASE WHEN v.status='completed' AND v.actual_end > v.actual_start
		             THEN EXTRACT(EPOCH FROM (v.actual_end-v.actual_start))
		             ELSE EXTRACT(EPOCH FROM (v.planned_end-v.planned_start)) END / 3600.0)::float8
		FROM visits v
		WHERE v.tenant_id=$1
		  AND (v.employee_id=$4::uuid OR v.assignment_id=$2::uuid
		       OR v.assignment_id = ANY(ARRAY(SELECT a.id FROM assignments a WHERE a.tenant_id=$1 AND a.employee_id=$4::uuid)))
		  AND ((v.planned_start >= $5::timestamptz AND v.planned_start < $6::timestamptz)
		       OR (v.rescheduled_from >= $5::timestamptz::date AND v.rescheduled_from < $6::timestamptz::date))
		  AND NOT ((NOT $7::bool OR v.planned_start >= $8::timestamptz)
		           AND v.id IN (SELECT id FROM visits WHERE `+regenerableVisitsSQL+`))`,
		e.Claims.TenantID, nilIfEmpty(plan.SeriesID), nil, employeeID, from, until, plan.Splits, plan.From)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id, series, seriesDay, day string
			counts                     bool
			h                          float64
		)
		if err := rows.Scan(&id, &series, &seriesDay, &day, &counts, &h); err != nil {
			return nil, err
		}
		covered[series+seriesDay] = true
		if counts && id != plan.VisitID {
			hours[day] += h
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, d := range plan.Days {
		if day := d.Format(dayLayout); plan.SeriesID == "" || !covered[plan.SeriesID+day] {
			hours[day] += plan.Hours
		}
	}
	return hours, e.addUpcomingSeriesHours(hours, covered, employeeID, from, until, plan)
}

// addUpcomingSeriesHours adds the days from today on that the employee's
// series run without a visit yet.
func (e actionEnv) addUpcomingSeriesHours(hours map[string]float64, covered map[string]bool, employeeID string, from, until time.Time, plan minijobPlan) error {
	if today := truncateDay(time.Now()); today.After(from) {
		from = today
	}
	last := until.AddDate(0, 0, -1)
	rows, err := e.Q.Query(e.Ctx, assignmentSelect+` WHERE a.tenant_id=$1 AND a.employee_id=$2 AND a.active AND `+
		seriesRunsBetweenSQL("a", "$3::date", "$4::date"), e.Claims.TenantID, employeeID, from.Format(dayLayout), last.Format(dayLayout))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		a, err := scanAssignment(rows)
		if err != nil {
			return err
		}
		if a.ID == plan.SeriesID && !plan.Splits {
			continue
		}
		pattern := patternOf(a)
		for _, d := range seriesBindingDays(pattern, from, last) {
			day := d.Format(dayLayout)
			if d.Before(pattern.ValidFrom) || (pattern.ValidTo != nil && d.After(*pattern.ValidTo)) ||
				(a.ID == plan.SeriesID && !d.Before(plan.From)) || covered[a.ID+day] {
				continue
			}
			hours[day] += clockHours(a.StartTime, a.EndTime)
		}
	}
	return rows.Err()
}
