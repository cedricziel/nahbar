package api

import (
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
)

// employeeFilterArgs are the six parameters employeeFilterCond refers to: the
// team scope, the optional team and location filters, and the employee an
// own-scope caller is confined to.
func employeeFilterArgs(c *Caller, team, location, employeeID string) []any {
	return append(teamScopeParams(c, "uebersicht.lesen"), team, location, employeeID)
}

// employeeFilterCond restricts rows to the employees the caller may see and
// the selected team and location. alias is "e." for a joined employees table
// or empty; idColumn is the column holding the employee id; first is the
// position of the first employeeFilterArgs value.
func employeeFilterCond(alias, idColumn string, first int) string {
	return teamScopeCond(alias+"team", idColumn, first) + fmt.Sprintf(
		" AND ($%[1]d = '' OR %[2]steam=$%[1]d) AND ($%[3]d = '' OR %[2]slocation=$%[3]d) AND ($%[4]d = '' OR %[5]s::text=$%[4]d)",
		first+3, alias, first+4, first+5, idColumn)
}

// invoiceEmployeeCond keeps invoices that contain visits of the selected team
// and location; without either filter every invoice passes. i is the invoices
// alias, first the position of the team and the next one of the location.
func invoiceEmployeeCond(first int) string {
	return fmt.Sprintf(`(($%[1]d = '' AND $%[2]d = '') OR EXISTS (
		SELECT 1 FROM visits fv JOIN employees fe ON fe.id=fv.employee_id
		WHERE fv.invoice_id=i.id AND ($%[1]d = '' OR fe.team=$%[1]d) AND ($%[2]d = '' OR fe.location=$%[2]d)))`, first, first+1)
}

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	q := r.URL.Query()
	month := parseMonth(q.Get("month"))
	monthEnd := month.AddDate(0, 1, 0)
	filterTeam, filterLocation := q.Get("team"), q.Get("location")
	filtered := filterTeam != "" || filterLocation != ""
	employeeID := ""
	if ownOnly(c, "uebersicht.lesen") {
		employeeID = ownEmployeeID(c)
	}
	scope := employeeFilterArgs(c, filterTeam, filterLocation, employeeID)
	withScope := func(lead ...any) []any { return append(lead, scope...) }

	resp := Dashboard{Month: month.Format("2006-01"), BudgetWarnings: []BudgetWarning{}, Teams: []string{}, Locations: []string{}, CalculatedAt: time.Now()}

	// Active clients: all of them for office roles, the clients served in the
	// month when a filter or the field role narrows the view.
	if employeeID != "" || filtered {
		_ = s.q(r).QueryRow(r.Context(), `
			SELECT count(DISTINCT v.client_id) FROM visits v JOIN employees e ON e.id=v.employee_id
			WHERE v.tenant_id=$1 AND v.planned_start >= $2 AND v.planned_start < $3 AND v.status <> 'cancelled'
			  AND `+employeeFilterCond("e.", "v.employee_id", 4), withScope(c.TenantID, month, monthEnd)...).
			Scan(&resp.ActiveClients)
	} else {
		_ = s.q(r).QueryRow(r.Context(), `
			SELECT count(*) FROM clients WHERE tenant_id=$1 AND status='active'`, c.TenantID).
			Scan(&resp.ActiveClients)
	}
	// Planned and actual hours in the month.
	_ = s.q(r).QueryRow(r.Context(), `
		SELECT
		  COALESCE(SUM(CASE WHEN v.status IN ('planned','in_progress','completed')
		               THEN EXTRACT(EPOCH FROM (v.planned_end-v.planned_start))/3600.0 END),0),
		  COALESCE(SUM(CASE WHEN v.status='completed' AND v.actual_end IS NOT NULL
		               THEN EXTRACT(EPOCH FROM (v.actual_end-v.actual_start))/3600.0 END),0)
		FROM visits v JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND v.planned_start >= $2 AND v.planned_start < $3 AND `+boundVisitSQL+`
		  AND `+employeeFilterCond("e.", "v.employee_id", 4), withScope(c.TenantID, month, monthEnd)...).
		Scan(&resp.PlannedHours, &resp.ActualHours)
	resp.PlannedHours = round1(resp.PlannedHours)
	resp.ActualHours = round1(resp.ActualHours)

	// Active employees who have not left before the month, and the average
	// utilization against their target hours of the month, pro-rated for
	// start, exit and approved vacation and sick leave.
	var target float64
	absences, _ := s.approvedAbsences(r, month)
	if rows, err := s.q(r).Query(r.Context(), `
		SELECT e.id::text, e.weekly_hours, e.start_date, e.exit_date FROM employees e
		WHERE e.tenant_id=$1 AND e.active=true AND (e.exit_date IS NULL OR e.exit_date >= $2)
		  AND `+employeeFilterCond("e.", "e.id", 3), withScope(c.TenantID, month)...); err == nil {
		for rows.Next() {
			var id string
			var weekly float64
			var start time.Time
			var exit *time.Time
			if rows.Scan(&id, &weekly, &start, &exit) == nil {
				resp.ActiveEmployees++
				target += monthlyTarget(weekly, s.targetFactor(), start, exit, absences[id], month)
			}
		}
		rows.Close()
	}
	resp.AverageUtilization, _ = utilizationStatus(resp.ActualHours, target)

	// Open invoices and revenue are business-wide billing figures, only for
	// callers who may read every invoice.
	billing := scopeOf(c, "rechnungen.lesen") == ScopeAll
	if billing {
		_ = s.q(r).QueryRow(r.Context(), `
			SELECT count(*), COALESCE(SUM(i.total_cents),0) FROM invoices i
			WHERE i.tenant_id=$1 AND i.status='issued' AND `+invoiceEmployeeCond(2),
			c.TenantID, filterTeam, filterLocation).
			Scan(&resp.OpenInvoices, &resp.OpenInvoiceCents)
	}

	// Pending absence requests.
	_ = s.q(r).QueryRow(r.Context(), `
		SELECT count(*) FROM absences a JOIN employees e ON e.id=a.employee_id
		WHERE a.tenant_id=$1 AND a.status='requested'
		  AND `+employeeFilterCond("e.", "a.employee_id", 2), withScope(c.TenantID)...).
		Scan(&resp.PendingAbsences)

	// Clients whose completed, unbilled visits reach 80 percent of the
	// Entlastungsbetrag available today.
	if employeeID == "" {
		budgets, err := clientBudgets(r.Context(), s.q(r), c.TenantID, nil, budgetDay(s.now(r)), false)
		var rows pgx.Rows
		if err == nil {
			rows, err = s.q(r).Query(r.Context(), `
		SELECT c.id::text, c.first_name || ' ' || c.last_name
		FROM clients c
		WHERE c.tenant_id=$1 AND c.status='active' AND c.billing_mode='assignment'
		  AND (($4 = '' AND $5 = '') OR EXISTS (
		        SELECT 1 FROM visits fv JOIN employees fe ON fe.id=fv.employee_id
		        WHERE fv.client_id=c.id AND fv.tenant_id=c.tenant_id AND fv.status <> 'cancelled'
		          AND fv.planned_start >= $2 AND fv.planned_start < $3
		          AND ($4 = '' OR fe.team=$4) AND ($5 = '' OR fe.location=$5)
		          AND `+teamScopeCond("fe.team", "fe.id", 6)+`))`,
				append([]any{c.TenantID, month, monthEnd, filterTeam, filterLocation}, teamScopeParams(c, "uebersicht.lesen")...)...)
		}
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var id, name string
				if rows.Scan(&id, &name) != nil {
					continue
				}
				if b := budgets[id]; b.warns() {
					resp.BudgetWarnings = append(resp.BudgetWarnings, BudgetWarning{
						ClientID: id, ClientName: name, BudgetCents: b.AvailableCents, UsedCents: b.PendingCents, Percent: b.Percent,
					})
				}
			}
		}
		sort.Slice(resp.BudgetWarnings, func(i, j int) bool {
			return resp.BudgetWarnings[i].Percent > resp.BudgetWarnings[j].Percent
		})
	}

	// Today's operational numbers.
	today := truncateDay(time.Now())
	tomorrow := today.AddDate(0, 0, 1)
	_ = s.q(r).QueryRow(r.Context(), `
		SELECT count(*) FROM visits v JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND v.planned_start >= $2 AND v.planned_start < $3
		  AND v.status <> 'cancelled' AND `+boundVisitSQL+`
		  AND `+employeeFilterCond("e.", "v.employee_id", 4), withScope(c.TenantID, today, tomorrow)...).
		Scan(&resp.TodayVisits)
	_ = s.q(r).QueryRow(r.Context(), `
		SELECT count(*) FROM visits v JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND v.status='in_progress'
		  AND `+employeeFilterCond("e.", "v.employee_id", 2), withScope(c.TenantID)...).
		Scan(&resp.RunningVisits)
	resp.AbsentEmployees = []AbsentEmployee{}
	if rows, err := s.q(r).Query(r.Context(), `
		SELECT DISTINCT ON (e.id) e.id::text, e.first_name || ' ' || e.last_name, a.type
		FROM absences a JOIN employees e ON e.id=a.employee_id
		WHERE a.tenant_id=$1 AND a.status='approved' AND a.start_date <= $2::timestamptz::date AND a.end_date >= $2::timestamptz::date
		  AND `+employeeFilterCond("e.", "a.employee_id", 3)+`
		ORDER BY e.id, a.type`, withScope(c.TenantID, today)...); err == nil {
		for rows.Next() {
			var absent AbsentEmployee
			if rows.Scan(&absent.ID, &absent.Name, &absent.Type) == nil {
				resp.AbsentEmployees = append(resp.AbsentEmployees, absent)
			}
		}
		rows.Close()
		sort.Slice(resp.AbsentEmployees, func(i, j int) bool { return resp.AbsentEmployees[i].Name < resp.AbsentEmployees[j].Name })
	}
	resp.AbsentToday = len(resp.AbsentEmployees)

	// Revenue: paid invoices whose payment was booked in the month.
	if billing {
		_ = s.q(r).QueryRow(r.Context(), `
			SELECT COALESCE(SUM(i.total_cents),0) FROM invoices i
			WHERE i.tenant_id=$1 AND i.status='paid' AND i.paid_at >= $2 AND i.paid_at < $3 AND `+invoiceEmployeeCond(4),
			c.TenantID, month, monthEnd, filterTeam, filterLocation).Scan(&resp.RevenueCents)
	}
	if employeeID == "" {
		resp.Teams, resp.Locations, _ = s.employeeFilterOptions(r, month)
	}

	writeJSON(w, http.StatusOK, resp)
}
