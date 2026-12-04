package api

import (
	"net/http"
	"sort"
	"time"
)

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	month := parseMonth(r.URL.Query().Get("month"))
	monthEnd := month.AddDate(0, 1, 0)
	scoped, team := c.Role == "teamlead", c.Team
	employeeID := ""
	if c.Role == "field" {
		employeeID = c.EmployeeID
	}

	resp := Dashboard{Month: month.Format("2006-01"), BudgetWarnings: []BudgetWarning{}}

	// Active clients and employees. Field staff only see their own clients.
	if employeeID != "" {
		_ = s.q(r).QueryRow(r.Context(), `
			SELECT count(DISTINCT v.client_id) FROM visits v
			WHERE v.tenant_id=$1 AND v.employee_id::text=$2
			  AND v.planned_start >= $3 AND v.planned_start < $4`,
			c.TenantID, employeeID, month, monthEnd).Scan(&resp.ActiveClients)
	} else {
		_ = s.q(r).QueryRow(r.Context(), `
			SELECT count(*) FROM clients WHERE tenant_id=$1 AND status='active'`, c.TenantID).
			Scan(&resp.ActiveClients)
	}
	_ = s.q(r).QueryRow(r.Context(), `
		SELECT count(*) FROM employees
		WHERE tenant_id=$1 AND active=true
		  AND `+teamScopeCond("team", 2)+`
		  AND ($4 = '' OR id::text=$4)`, c.TenantID, scoped, team, employeeID).
		Scan(&resp.ActiveEmployees)

	// Planned and actual hours in the month.
	_ = s.q(r).QueryRow(r.Context(), `
		SELECT
		  COALESCE(SUM(CASE WHEN v.status IN ('planned','in_progress','completed')
		               THEN EXTRACT(EPOCH FROM (v.planned_end-v.planned_start))/3600.0 END),0),
		  COALESCE(SUM(CASE WHEN v.status='completed' AND v.actual_end IS NOT NULL
		               THEN EXTRACT(EPOCH FROM (v.actual_end-v.actual_start))/3600.0 END),0)
		FROM visits v JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND v.planned_start >= $2 AND v.planned_start < $3
		  AND `+teamScopeCond("e.team", 4)+`
		  AND ($6 = '' OR v.employee_id::text=$6)`,
		c.TenantID, month, monthEnd, scoped, team, employeeID).
		Scan(&resp.PlannedHours, &resp.ActualHours)
	resp.PlannedHours = round1(resp.PlannedHours)
	resp.ActualHours = round1(resp.ActualHours)

	// Average utilization against contracted target hours.
	var target float64
	_ = s.q(r).QueryRow(r.Context(), `
		SELECT COALESCE(SUM(weekly_hours),0) * 4.33 FROM employees
		WHERE tenant_id=$1 AND active=true
		  AND `+teamScopeCond("team", 2)+`
		  AND ($4 = '' OR id::text=$4)`, c.TenantID, scoped, team, employeeID).Scan(&target)
	if target > 0 {
		resp.AverageUtilization = round1(resp.ActualHours / target * 100)
	}

	// Open invoices and revenue are business-wide billing figures, only for
	// the roles that may read invoices.
	billing := isBillingRole(c.Role)
	if billing {
		_ = s.q(r).QueryRow(r.Context(), `
			SELECT count(*), COALESCE(SUM(total_cents),0) FROM invoices
			WHERE tenant_id=$1 AND status='issued'`, c.TenantID).
			Scan(&resp.OpenInvoices, &resp.OpenInvoiceCents)
	}

	// Pending absence requests.
	_ = s.q(r).QueryRow(r.Context(), `
		SELECT count(*) FROM absences a JOIN employees e ON e.id=a.employee_id
		WHERE a.tenant_id=$1 AND a.status='requested'
		  AND `+teamScopeCond("e.team", 2)+`
		  AND ($4 = '' OR a.employee_id::text=$4)`, c.TenantID, scoped, team, employeeID).
		Scan(&resp.PendingAbsences)

	// Clients at or above 80 percent of their monthly budget.
	if employeeID == "" {
		rows, err := s.q(r).Query(r.Context(), `
		SELECT c.id::text, c.first_name || ' ' || c.last_name, c.budget_cents,
		       COALESCE((SELECT ROUND(SUM(v.price_cents * EXTRACT(EPOCH FROM (v.actual_end-v.actual_start))/3600.0))::int
		                 FROM visits v
		                 WHERE v.client_id=c.id AND v.tenant_id=c.tenant_id AND v.status='completed'
		                   AND v.actual_end IS NOT NULL AND v.actual_start IS NOT NULL
		                   AND v.planned_start >= $2 AND v.planned_start < $3),0)
		FROM clients c
		WHERE c.tenant_id=$1 AND c.status='active' AND c.budget_cents > 0`, c.TenantID, month, monthEnd)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var (
					id, name string
					budget   int
					used     int
				)
				if rows.Scan(&id, &name, &budget, &used) != nil {
					continue
				}
				if budget <= 0 {
					continue
				}
				percent := float64(used) / float64(budget) * 100
				if percent >= 80 {
					resp.BudgetWarnings = append(resp.BudgetWarnings, BudgetWarning{
						ClientID: id, ClientName: name, BudgetCents: budget, UsedCents: used, Percent: round1(percent),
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
		  AND v.status <> 'cancelled'
		  AND `+teamScopeCond("e.team", 4)+`
		  AND ($6 = '' OR v.employee_id::text=$6)`, c.TenantID, today, tomorrow, scoped, team, employeeID).
		Scan(&resp.TodayVisits)
	_ = s.q(r).QueryRow(r.Context(), `
		SELECT count(*) FROM visits v JOIN employees e ON e.id=v.employee_id
		WHERE v.tenant_id=$1 AND v.status='in_progress'
		  AND `+teamScopeCond("e.team", 2)+`
		  AND ($4 = '' OR v.employee_id::text=$4)`, c.TenantID, scoped, team, employeeID).
		Scan(&resp.RunningVisits)
	_ = s.q(r).QueryRow(r.Context(), `
		SELECT count(DISTINCT a.employee_id) FROM absences a JOIN employees e ON e.id=a.employee_id
		WHERE a.tenant_id=$1 AND a.status='approved' AND a.start_date <= $2 AND a.end_date >= $2
		  AND `+teamScopeCond("e.team", 3)+`
		  AND ($5 = '' OR a.employee_id::text=$5)`, c.TenantID, today, scoped, team, employeeID).
		Scan(&resp.AbsentToday)

	// Revenue: paid invoices whose payment was booked in the month.
	if billing {
		_ = s.q(r).QueryRow(r.Context(), `
			SELECT COALESCE(SUM(total_cents),0) FROM invoices
			WHERE tenant_id=$1 AND status='paid' AND paid_at >= $2 AND paid_at < $3`,
			c.TenantID, month, monthEnd).Scan(&resp.RevenueCents)
	}

	writeJSON(w, http.StatusOK, resp)
}
