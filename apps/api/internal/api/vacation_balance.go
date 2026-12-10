package api

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

// vacationBalance holds one employee's vacation figures for a calendar year.
//
// Carried-over days are used first. They can be taken, or reserved by an open
// request, up to the tenant's cutoff day; whatever is left then lapses and no
// longer counts. Days of absences are assigned to the cutoff by their start
// date, like to the year.
type vacationBalance struct {
	// Entitlement is the annual vacation, prorated for an entry or exit during the year.
	Entitlement float64 `json:"entitlement"`
	Carryover   float64 `json:"carryover"`
	// CarryoverExpires is the cutoff day of the year as YYYY-MM-DD.
	CarryoverExpires string `json:"carryoverExpires"`
	// CarryoverLapsing are the carried days neither taken nor reserved by the cutoff.
	CarryoverLapsing float64 `json:"carryoverLapsing"`
	// CarryoverLapsed is set once the cutoff has passed.
	CarryoverLapsed bool    `json:"carryoverLapsed"`
	Approved        float64 `json:"approved"`
	Pending         float64 `json:"pending"`

	cutoff                        time.Time
	approvedBefore, pendingBefore float64 // starting on or before the cutoff
}

// Remaining is entitlement plus carry-over minus approved days, without the
// carried days that lapsed.
func (b vacationBalance) Remaining() float64 {
	remaining := b.Entitlement + b.Carryover - b.Approved
	if b.CarryoverLapsed {
		remaining -= b.CarryoverLapsing
	}
	return remaining
}

// Available additionally reserves the days of open requests.
func (b vacationBalance) Available() float64 { return b.Remaining() - b.Pending }

// availableFor is how many days a new request starting on start may have:
// carried days only count for a start up to the cutoff, and days booked
// before it use them first. Open requests are reserved when withPending is
// set; an approval leaves them out because the request being approved is one.
func (b vacationBalance) availableFor(start time.Time, withPending bool) float64 {
	before, after := b.approvedBefore, b.Approved-b.approvedBefore
	if withPending {
		before += b.pendingBefore
		after += b.Pending - b.pendingBefore
	}
	free := b.Entitlement - after - max(0, before-b.Carryover)
	if !start.After(b.cutoff) {
		free += max(0, b.Carryover-before)
	}
	return free
}

func (s *Server) vacationBalance(r *http.Request, tenantID, employeeID string, year int) (vacationBalance, error) {
	return loadVacationBalance(r.Context(), s.q(r), tenantID, employeeID, year, s.now(r))
}

// loadVacationBalance reads one employee's balance for year, judged at asOf.
func loadVacationBalance(ctx context.Context, q Querier, tenantID, employeeID string, year int, asOf time.Time) (vacationBalance, error) {
	balances, err := loadVacationBalances(ctx, q, tenantID, employeeID, year, asOf)
	if err != nil {
		return vacationBalance{}, err
	}
	b, ok := balances[employeeID]
	if !ok {
		return b, pgx.ErrNoRows
	}
	return b, nil
}

// loadVacationBalances reads the balances of the tenant's employees for year,
// or only employeeID's when it is not empty, keyed by employee id. Every
// place that shows or checks vacation days goes through here.
func loadVacationBalances(ctx context.Context, q Querier, tenantID, employeeID string, year int, asOf time.Time) (map[string]vacationBalance, error) {
	rows, err := q.Query(ctx, `
		SELECT e.id::text, e.vacation_days, e.vacation_carryover, e.start_date, e.exit_date,
		       t.vacation_carryover_cutoff_month, t.vacation_carryover_cutoff_day,
		       COALESCE(SUM(a.days) FILTER (WHERE a.status='approved'),0),
		       COALESCE(SUM(a.days) FILTER (WHERE a.status='approved' AND a.start_date <= cutoff.day),0),
		       COALESCE(SUM(a.days) FILTER (WHERE a.status='requested'),0),
		       COALESCE(SUM(a.days) FILTER (WHERE a.status='requested' AND a.start_date <= cutoff.day),0)
		FROM employees e
		JOIN tenants t ON t.id=e.tenant_id
		CROSS JOIN LATERAL (SELECT make_date($3::int, t.vacation_carryover_cutoff_month::int, t.vacation_carryover_cutoff_day::int) AS day) cutoff
		LEFT JOIN absences a ON a.tenant_id=e.tenant_id AND a.employee_id=e.id AND a.type='vacation'
		     AND a.start_date >= make_date($3::int,1,1) AND a.start_date < make_date($3::int+1,1,1)
		WHERE e.tenant_id=$1 AND ($2::text='' OR e.id::text=$2)
		GROUP BY e.id, t.vacation_carryover_cutoff_month, t.vacation_carryover_cutoff_day, cutoff.day`,
		tenantID, employeeID, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	today := time.Date(asOf.In(time.Local).Year(), asOf.In(time.Local).Month(), asOf.In(time.Local).Day(), 0, 0, 0, 0, time.UTC)
	balances := map[string]vacationBalance{}
	for rows.Next() {
		var (
			id, annual = "", 0.0
			start      time.Time
			exit       *time.Time
			month, day int
			b          vacationBalance
		)
		if err := rows.Scan(&id, &annual, &b.Carryover, &start, &exit, &month, &day,
			&b.Approved, &b.approvedBefore, &b.Pending, &b.pendingBefore); err != nil {
			return nil, err
		}
		b.Entitlement = proratedVacation(annual, year, start, exit)
		b.cutoff = time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
		b.CarryoverExpires = b.cutoff.Format(dayLayout)
		b.CarryoverLapsing = b.Carryover - min(b.Carryover, b.approvedBefore+b.pendingBefore)
		b.CarryoverLapsed = today.After(b.cutoff)
		balances[id] = b
	}
	return balances, rows.Err()
}

// setVacationFigures sets the vacation account of items for the year of the
// request's time, with the same rules as the balance of one employee.
func (s *Server) setVacationFigures(r *http.Request, items []Employee) error {
	now := s.now(r)
	balances, err := loadVacationBalances(r.Context(), s.q(r), claimsFrom(r.Context()).TenantID, "", now.In(time.Local).Year(), now)
	if err != nil {
		return err
	}
	for i := range items {
		b, ok := balances[items[i].ID]
		if !ok {
			continue
		}
		items[i].VacationEntitlement = b.Entitlement
		items[i].VacationUsed = b.Approved
		items[i].VacationRemaining = b.Remaining()
		items[i].VacationCarryoverLapsing = b.CarryoverLapsing
		items[i].VacationCarryoverLapsed = b.CarryoverLapsed
		items[i].VacationCarryoverExpires = b.CarryoverExpires
	}
	return nil
}
