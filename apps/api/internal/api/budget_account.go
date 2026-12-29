package api

import (
	"context"
	"maps"
	"math"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"matthias/api/internal/budget"
	"matthias/api/internal/zone"
)

// visitAmount is the unrounded amount of one visit in cents, in a query that
// joins its service type as s. An invoice's visits count with the minutes
// frozen at generation; those of invoices from before the quarter-hour clock
// (no snapshot) keep their exact minutes so they still match their invoice,
// and visits not yet invoiced count as they will bill. A visit of a flat
// service counts its price once per visit (a double staffing once), and the
// add-on of its service is added for every visit, so per carer: the amount
// frozen at invoicing, or for a visit not yet invoiced the price it will bill.
func visitAmount() string {
	return `(CASE WHEN s.billing_unit='per_visit' THEN (CASE WHEN ` + firstOfPair + ` THEN v.price_cents ELSE 0 END)
		ELSE v.price_cents / 60.0 * COALESCE(v.billed_minutes,
			CASE WHEN v.invoice_id IS NULL THEN ` + billedMinutes + ` ELSE ` + visitSeconds + ` / 60.0 END) END
		+ ` + addonCents() + `)`
}

// addonCents is the add-on amount of visit v in cents, in a query that joins
// its service type as s: the amount frozen at invoicing, or for a visit not
// yet invoiced the price it will bill. Each carer of a double staffing
// triggers it.
func addonCents() string {
	return addonCentsWhen(addonVisit)
}

// addonCentsWhen is addonCents for a visit not yet invoiced that triggers the
// add-on when the SQL condition triggers holds. The forecast passes TRUE for a
// planned visit, which will trigger it once it is completed.
func addonCentsWhen(triggers string) string {
	return `COALESCE(v.addon_cents, CASE WHEN v.invoice_id IS NULL AND ` + triggers + `
			AND s.addon_service_type_id IS NOT NULL THEN ` + addonPrice() + ` ELSE 0 END)`
}

// serviceMonth is the calendar month of a visit in the tenant's time zone.
func serviceMonth() string {
	return `date_trunc('month', v.planned_start AT TIME ZONE '` + zone.Name() + `')::date`
}

// budgetSchedules loads the dated amounts per kind: legal defaults merged
// with the tenant's own, the tenant winning on the same date.
func budgetSchedules(ctx context.Context, q Querier, tenantID string) (map[string]budget.LevelRates, error) {
	rows, err := q.Query(ctx, `
		SELECT kind, valid_from, amount_cents, care_level FROM (
			SELECT kind, valid_from, amount_cents, care_level, 0 AS prio FROM budget_rate_defaults
			UNION ALL
			SELECT kind, valid_from, amount_cents, NULL, 1 FROM budget_rates WHERE tenant_id=$1) r
		ORDER BY valid_from, prio, care_level NULLS FIRST`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]budget.LevelRates{}
	for rows.Next() {
		var (
			kind string
			r    budget.LevelRate
		)
		if err := rows.Scan(&kind, &r.ValidFrom, &r.Cents, &r.CareLevel); err != nil {
			return nil, err
		}
		out[kind] = append(out[kind], r)
	}
	return out, rows.Err()
}

// budgetAccruals loads how the Entlastungsbetrag accrues, by date.
func budgetAccruals(ctx context.Context, q Querier) ([]budget.Accrual, error) {
	rows, err := q.Query(ctx, `SELECT valid_from, period, care_level_1_until FROM budget_accrual_defaults ORDER BY valid_from`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[budget.Accrual])
}

// budgetInputs loads the account inputs of the given clients, or of all
// clients when clientIDs is nil, as of day, with the visits on issued or paid payer invoices.
func budgetInputs(ctx context.Context, q Querier, tenantID string, clientIDs []string, day time.Time) (map[string]*budget.Input, error) {
	schedules, err := budgetSchedules(ctx, q, tenantID)
	if err != nil {
		return nil, err
	}
	accruals, err := budgetAccruals(ctx, q)
	if err != nil {
		return nil, err
	}
	rows, err := q.Query(ctx, `
		SELECT c.id::text, c.start_date, c.end_date, COALESCE(l.care_level, 0), l.valid_from, c.budget_cents, c.verhinderung_budget_cents
		FROM clients c LEFT JOIN LATERAL client_care_level_on(c.id, $3) l ON true
		WHERE c.tenant_id=$1 AND ($2::text[] IS NULL OR c.id::text = ANY($2))`, tenantID, clientIDs, day)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	inputs := map[string]*budget.Input{}
	for rows.Next() {
		var id string
		in := budget.Input{
			Accruals:       accruals,
			EntlastungUsed: map[budget.YM]int{}, VerhinderungUsed: map[budget.YM]int{},
		}
		if err := rows.Scan(&id, &in.Start, &in.End, &in.CareLevel, &in.CareLevelSince, &in.MonthlyOverride, &in.YearlyOverride); err != nil {
			return nil, err
		}
		in.Entlastung, in.Verhinderung = schedules["entlastung"].For(in.CareLevel), schedules["verhinderung"].For(in.CareLevel)
		inputs[id] = &in
	}
	rows.Close()
	if err := loadAdjustments(ctx, q, tenantID, clientIDs, inputs); err != nil {
		return nil, err
	}
	err = billedUsage(ctx, q, `i.status IN ('issued','paid') AND i.payer_id IS NOT NULL
		AND ($2::text[] IS NULL OR v.client_id::text = ANY($2))`, []any{tenantID, clientIDs},
		func(clientID string, m budget.YM, respite bool, cents int) {
			if in := inputs[clientID]; in != nil {
				in.Used(respite)[m] += cents
			}
		})
	return inputs, err
}

// usageShare is the part of an invoice's visits in one client, service month and kind.
type usageShare struct {
	clientID string
	month    budget.YM
	respite  bool
	weight   float64
}

// billedUsage spreads the total less cuts of each of the tenant's invoices matching
// where over its visits' clients, service months and kinds, in proportion to
// the visits' amounts; $1 is the tenant. Invoices without visits, such as
// credit notes, use no budget.
func billedUsage(ctx context.Context, q Querier, where string, args []any, add func(clientID string, m budget.YM, respite bool, cents int)) error {
	return usageShares(ctx, q, where, args, func(total int, shares []usageShare) {
		for i, cents := range apportion(total, shareWeights(shares)) {
			add(shares[i].clientID, shares[i].month, shares[i].respite, cents)
		}
	})
}

// usageShares calls visit with the total less cuts and the shares of each invoice matching where.
func usageShares(ctx context.Context, q Querier, where string, args []any, visit func(total int, shares []usageShare)) error {
	rows, err := q.Query(ctx, `
		SELECT i.id::text, i.total_cents - pay.cut - `+carryoverSum+`, v.client_id::text, `+serviceMonth()+`, s.category = 'verhinderungspflege',
		       SUM(`+visitAmount()+`)::float8
		FROM visits v
		JOIN invoices i ON i.id = v.invoice_id
		JOIN service_types s ON s.id = v.service_type_id
		`+invoicePaymentSums+`
		WHERE i.tenant_id=$1 AND `+where+`
		GROUP BY 1, 2, 3, 4, 5
		ORDER BY 1, 4, 5`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	var (
		invoice string
		total   int
		shares  []usageShare
	)
	flush := func() {
		if len(shares) > 0 {
			visit(total, shares)
		}
		shares = shares[:0]
	}
	for rows.Next() {
		var (
			id           string
			invoiceTotal int
			month        time.Time
			sh           usageShare
		)
		if err := rows.Scan(&id, &invoiceTotal, &sh.clientID, &month, &sh.respite, &sh.weight); err != nil {
			return err
		}
		if id != invoice {
			flush()
			invoice, total = id, invoiceTotal
		}
		sh.month = budget.Of(month)
		shares = append(shares, sh)
	}
	flush()
	return rows.Err()
}

func shareWeights(shares []usageShare) []float64 {
	weights := make([]float64, len(shares))
	for i, sh := range shares {
		weights[i] = sh.weight
	}
	return weights
}

// apportion splits total in proportion to weights so the parts add up to
// total exactly, giving rounding remainders to the largest fractions.
func apportion(total int, weights []float64) []int {
	parts := make([]int, len(weights))
	sum := 0.0
	for _, w := range weights {
		sum += w
	}
	if sum <= 0 {
		if len(parts) > 0 {
			parts[0] = total
		}
		return parts
	}
	fractions := make([]float64, len(weights))
	left := total
	for i, w := range weights {
		exact := float64(total) * w / sum
		parts[i] = int(math.Floor(exact))
		fractions[i] = exact - float64(parts[i])
		left -= parts[i]
	}
	order := make([]int, len(weights))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return fractions[order[a]] > fractions[order[b]] })
	for i := 0; i < left; i++ {
		parts[order[i%len(order)]]++
	}
	return parts
}

// budgetCoverage returns the total of a draft payer invoice and how much of
// it the client's account covers in the invoice's service months.
func budgetCoverage(ctx context.Context, q Querier, tenantID, clientID, invoiceID string) (covered, total int, err error) {
	inputs, err := budgetInputs(ctx, q, tenantID, []string{clientID}, budgetToday())
	if err != nil || inputs[clientID] == nil {
		return 0, 0, err
	}
	var shares []usageShare
	err = usageShares(ctx, q, `i.id::text = $2`, []any{tenantID, invoiceID}, func(t int, s []usageShare) { total, shares = t, slices.Clone(s) })
	if err != nil {
		return 0, 0, err
	}
	return coverable(*inputs[clientID], shares, total), total, nil
}

// coverable is the largest part of total that, spread over the shares like
// billed use, leaves nothing uncovered that before did not leave uncovered.
func coverable(before budget.Input, shares []usageShare, total int) int {
	weights := shareWeights(shares)
	base := budget.Uncovered(before)
	fits := func(amount int) bool {
		after := before
		after.EntlastungUsed = maps.Clone(before.EntlastungUsed)
		after.VerhinderungUsed = maps.Clone(before.VerhinderungUsed)
		for i, cents := range apportion(amount, weights) {
			after.Used(shares[i].respite)[shares[i].month] += cents
		}
		return budget.Uncovered(after) <= base
	}
	if fits(total) {
		return total
	}
	// Uncovered grows with the amount, so the largest amount that fits is found by bisection.
	lo, hi := 0, total-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if fits(mid) {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo
}

// budgetToday is the calendar day in the tenant's time zone, as UTC midnight
// like parsed dates.
func budgetToday() time.Time { return budgetDay(time.Now()) }

// budgetDay is the calendar day of now, as UTC midnight like parsed dates.
func budgetDay(now time.Time) time.Time {
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

type BudgetAccount struct {
	ClientID    string             `json:"clientId"`
	AsOf        string             `json:"asOf"`
	Adjustments []BudgetAdjustment `json:"adjustments"`
	budget.Account
	// Forecast is the outlook to year end; only for the current year and
	// only for those who may read other clients' accounts.
	Forecast *budget.Forecast `json:"forecast,omitempty"`
}

func (s *Server) getBudgetAccount(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusBadRequest, "invalid client id")
		return
	}
	if ownOnly(c, "klienten.lesen") && c.ClientID != id {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	today := budgetDay(s.now(r))
	year := today.Year()
	if v := r.URL.Query().Get("year"); v != "" {
		y, err := strconv.Atoi(v)
		if err != nil || y < 2000 || y > 2100 {
			fail(w, http.StatusBadRequest, "year must be YYYY")
			return
		}
		year = y
	}
	s.writeBudgetAccount(w, r, id, year, http.StatusOK)
}

// writeBudgetAccount answers with the client's account and adjustments of year.
func (s *Server) writeBudgetAccount(w http.ResponseWriter, r *http.Request, clientID string, year, status int) {
	inputs, err := budgetInputs(r.Context(), s.q(r), claimsFrom(r.Context()).TenantID, []string{clientID}, budgetDay(s.now(r)))
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load budget account")
		return
	}
	in := inputs[clientID]
	if in == nil {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	adjustments, err := s.budgetAdjustments(r, clientID, year)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load budget account")
		return
	}
	today := budgetDay(s.now(r))
	account := BudgetAccount{ClientID: clientID, AsOf: today.Format(dayLayout), Adjustments: adjustments,
		Account: budget.Compute(*in, year, today)}
	if year == today.Year() && !ownOnly(claimsFrom(r.Context()), "klienten.lesen") {
		forecasts, err := budgetForecasts(r.Context(), s.q(r), claimsFrom(r.Context()).TenantID, inputs, today)
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not load budget account")
			return
		}
		account.Forecast = forecasts[clientID]
	}
	writeJSON(w, status, account)
}

type BudgetRate struct {
	ID          string `json:"id,omitempty"`
	Kind        string `json:"kind"`
	ValidFrom   string `json:"validFrom"`
	AmountCents int    `json:"amountCents"`
	// CareLevel limits a legal amount to one Pflegegrad; nil is every one.
	CareLevel *int   `json:"careLevel,omitempty"`
	Source    string `json:"source,omitempty"`
}

func (s *Server) listBudgetRates(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	load := func(sql string, args ...any) ([]BudgetRate, error) {
		rows, err := s.q(r).Query(r.Context(), sql, args...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		out := []BudgetRate{}
		for rows.Next() {
			var item BudgetRate
			if err := rows.Scan(&item.ID, &item.Kind, &item.ValidFrom, &item.AmountCents, &item.CareLevel, &item.Source); err != nil {
				return nil, err
			}
			out = append(out, item)
		}
		return out, rows.Err()
	}
	items, err := load(`SELECT id::text, kind, to_char(valid_from,'YYYY-MM-DD'), amount_cents, NULL::int, ''
		FROM budget_rates WHERE tenant_id=$1 ORDER BY kind, valid_from DESC`, c.TenantID)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load budget rates")
		return
	}
	defaults, err := load(`SELECT '', kind, to_char(valid_from,'YYYY-MM-DD'), amount_cents, care_level, source
		FROM budget_rate_defaults ORDER BY kind, valid_from DESC, care_level`)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load budget rates")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "defaults": defaults})
}

// setBudgetRate stores the tenant's own amount from a date on.
func (s *Server) setBudgetRate(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req BudgetRate
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if req.Kind != "entlastung" && req.Kind != "verhinderung" {
		fail(w, http.StatusBadRequest, "kind must be entlastung or verhinderung")
		return
	}
	from, err := parseDate(strings.TrimSpace(req.ValidFrom))
	if err != nil {
		fail(w, http.StatusBadRequest, "validFrom must be YYYY-MM-DD")
		return
	}
	if req.AmountCents < 0 || req.AmountCents > 1_000_000 {
		fail(w, http.StatusBadRequest, "amountCents must be between 0 and 10000 EUR")
		return
	}
	var item BudgetRate
	if err := s.q(r).QueryRow(r.Context(), `
		INSERT INTO budget_rates (tenant_id, kind, valid_from, amount_cents, created_by)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (tenant_id, kind, valid_from) DO UPDATE SET amount_cents=EXCLUDED.amount_cents, created_by=EXCLUDED.created_by
		RETURNING id::text, kind, to_char(valid_from,'YYYY-MM-DD'), amount_cents`,
		c.TenantID, req.Kind, from, req.AmountCents, nilIfEmpty(c.UserID)).
		Scan(&item.ID, &item.Kind, &item.ValidFrom, &item.AmountCents); err != nil {
		fail(w, http.StatusInternalServerError, "could not store budget rate")
		return
	}
	s.audit(r, "set", "budget_rate", item.ID, nil, item)
	writeJSON(w, http.StatusCreated, item)
}

// ClientBudget is the current year's account of a client as of today, plus
// completed visits that are not billed yet (see budget.OpenUse).
type ClientBudget struct {
	Year                    int    `json:"year"`
	MonthlyRateCents        int    `json:"monthlyRateCents"`
	AccruedCents            int    `json:"accruedCents"`
	BilledCents             int    `json:"billedCents"`
	CarryOverRemainingCents int    `json:"carryOverRemainingCents"`
	CarryOverExpiresOn      string `json:"carryOverExpiresOn"`
	AvailableCents          int    `json:"availableCents"`
	PendingCents            int    `json:"pendingCents"`
	// OverdrawnCents is the part of the unbilled visits that was not yet
	// released in their service month (see budget.Overdrawn).
	OverdrawnCents             int     `json:"overdrawnCents"`
	Percent                    float64 `json:"percent"`
	VerhinderungYearlyCents    int     `json:"verhinderungYearlyCents"`
	VerhinderungAvailableCents int     `json:"verhinderungAvailableCents"`
	// Quarter is set in years the Entlastungsbetrag lapses at each quarter's end.
	Quarter *budget.Quarter `json:"quarter,omitempty"`
	// Forecast is set where the caller may see it; see BudgetAccount.
	Forecast *budget.Forecast `json:"forecast,omitempty"`
}

// budgetWarnPercent is the share of the available amount that completed,
// unbilled visits may reach before the client is flagged.
const budgetWarnPercent = 80

func (b ClientBudget) warns() bool { return b.Percent >= budgetWarnPercent }

// unbilledUse is a client's delivered but unbilled amount and its unrounded
// parts per service month.
type unbilledUse struct {
	total   int
	months  []budget.YM
	weights []float64
}

// byMonth splits the total over the months.
func (u *unbilledUse) byMonth() map[budget.YM]int {
	if u == nil {
		return nil
	}
	out := make(map[budget.YM]int, len(u.months))
	for i, cents := range apportion(u.total, u.weights) {
		out[u.months[i]] = cents
	}
	return out
}

// clientBudgets computes the current account of the given clients, or of all
// clients of the tenant when clientIDs is nil.
func clientBudgets(ctx context.Context, q Querier, tenantID string, clientIDs []string, today time.Time, withForecast bool) (map[string]ClientBudget, error) {
	inputs, err := budgetInputs(ctx, q, tenantID, clientIDs, today)
	if err != nil {
		return nil, err
	}
	rows, err := q.Query(ctx, `
		SELECT v.client_id::text, `+serviceMonth()+`, SUM(`+visitAmount()+`)::float8,
		       ROUND(SUM(SUM(`+visitAmount()+`)) OVER (PARTITION BY v.client_id))::int
		FROM visits v JOIN service_types s ON s.id = v.service_type_id
		LEFT JOIN invoices i ON i.id = v.invoice_id
		WHERE v.tenant_id=$1 AND v.status='completed' AND (v.invoice_id IS NULL OR i.status = 'draft')
		  AND v.actual_start IS NOT NULL AND v.actual_end IS NOT NULL
		  AND s.category <> 'verhinderungspflege' AND ($2::text[] IS NULL OR v.client_id::text = ANY($2))
		GROUP BY v.client_id, 2 ORDER BY 1, 2`, tenantID, clientIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	unbilled := map[string]*unbilledUse{}
	for rows.Next() {
		var (
			id     string
			month  time.Time
			weight float64
			total  int
		)
		if err := rows.Scan(&id, &month, &weight, &total); err != nil {
			return nil, err
		}
		u := unbilled[id]
		if u == nil {
			u = &unbilledUse{total: total}
			unbilled[id] = u
		}
		u.months, u.weights = append(u.months, budget.Of(month)), append(u.weights, weight)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var forecasts map[string]*budget.Forecast
	if withForecast {
		if forecasts, err = budgetForecasts(ctx, q, tenantID, inputs, today); err != nil {
			return nil, err
		}
	}
	out := make(map[string]ClientBudget, len(inputs))
	for id, in := range inputs {
		a, open := budget.Compute(*in, today.Year(), today), unbilled[id].byMonth()
		b := ClientBudget{
			Year: a.Year, MonthlyRateCents: a.MonthlyRateCents, AccruedCents: a.AccruedCents, BilledCents: a.BilledCents,
			CarryOverRemainingCents: a.CarryOverRemainingCents, CarryOverExpiresOn: a.CarryOverExpiresOn,
			AvailableCents: a.AvailableCents, Quarter: a.Quarter,
			PendingCents: budget.OpenUse(*in, open, today), OverdrawnCents: budget.Overdrawn(*in, open, today),
			VerhinderungYearlyCents: a.Verhinderung.YearlyCents, VerhinderungAvailableCents: a.Verhinderung.AvailableCents,
			Forecast: forecasts[id],
		}
		switch {
		case b.AvailableCents > 0:
			b.Percent = round1(float64(b.PendingCents) / float64(b.AvailableCents) * 100)
		case b.PendingCents > 0:
			b.Percent = 100
		}
		if b.OverdrawnCents > 0 {
			b.Percent = max(b.Percent, 100)
		}
		out[id] = b
	}
	return out, nil
}

// attachBudgets fills the budget figures of the clients.
func (s *Server) attachBudgets(r *http.Request, items []Client) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]string, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}
	c := claimsFrom(r.Context())
	budgets, err := clientBudgets(r.Context(), s.q(r), c.TenantID, ids, budgetDay(s.now(r)), !ownOnly(c, "klienten.lesen"))
	if err != nil {
		return err
	}
	for i := range items {
		b, ok := budgets[items[i].ID]
		if !ok {
			continue
		}
		items[i].Budget = &b
		items[i].BudgetUsedCents = b.PendingCents
		items[i].BudgetRemainingCents = b.AvailableCents - b.PendingCents
		items[i].BudgetPercent = b.Percent
		if items[i].CareLevel > 0 {
			items[i].ReliefEntitlementCents = b.MonthlyRateCents
		}
	}
	return nil
}
