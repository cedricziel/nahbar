package api

import (
	"context"
	"time"

	"matthias/api/internal/budget"
	"matthias/api/internal/zone"
)

// visitCents is the amount of minutes at an hourly price, rounded to the cent.
func visitCents(priceCents, minutes int) int { return (priceCents*minutes + 30) / 60 }

// startedQuarters rounds minutes up to started quarter hours, as billing does.
func startedQuarters(minutes int) int { return (minutes + 14) / 15 * 15 }

// localDate is the calendar day of a database date as a local midnight.
func localDate(d time.Time) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.Local)
}

// forecastDayExpr is the day of visit v in the service's time zone.
var forecastDayExpr = `(v.planned_start AT TIME ZONE '` + zone.Name() + `')::date`

// forecastShare is what the forecast loads for one client.
type forecastShare struct {
	delivered, planned []budget.Dated
}

// budgetForecasts forecasts the year of today for the clients of inputs that
// bill their Entlastungsbetrag to a payer. Others, such as private clients,
// get none. Delivered visits not yet on an issued invoice and visits planned
// from today on count at the price they bill at; series count beyond the
// weeks the plan holds visits for.
func budgetForecasts(ctx context.Context, q Querier, tenantID string, inputs map[string]*budget.Input, today time.Time) (map[string]*budget.Forecast, error) {
	year := today.Year()
	from := localDate(today)
	last := time.Date(year, 12, 31, 0, 0, 0, 0, time.Local)
	ids := make([]string, 0, len(inputs))
	for id := range inputs {
		ids = append(ids, id)
	}
	rows, err := q.Query(ctx, `SELECT id::text FROM clients
		WHERE tenant_id=$1 AND id::text = ANY($2) AND billing_mode='assignment' AND payer_id IS NOT NULL`, tenantID, ids)
	if err != nil {
		return nil, err
	}
	shares := map[string]*forecastShare{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		shares[id] = &forecastShare{}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	eligible := make([]string, 0, len(shares))
	for id := range shares {
		eligible = append(eligible, id)
	}
	args := []any{tenantID, eligible, from.Format(dayLayout), last.Format(dayLayout)}

	if err := loadForecastVisits(ctx, q, `
		SELECT v.client_id::text, `+forecastDayExpr+`, v.price_cents, COALESCE(v.billed_minutes, `+billedMinutes+`)::int,
		       `+addonCents()+`::int
		FROM visits v JOIN service_types s ON s.id=v.service_type_id LEFT JOIN invoices i ON i.id=v.invoice_id
		WHERE v.tenant_id=$1 AND v.client_id::text = ANY($2) AND v.status='completed'
		  AND (v.invoice_id IS NULL OR i.status='draft') AND v.actual_end > v.actual_start
		  AND s.category <> 'verhinderungspflege'
		  AND `+forecastDayExpr+` BETWEEN date_trunc('year', $3::date) AND $4::date`,
		args, func(client string, day time.Time, cents int) {
			shares[client].delivered = append(shares[client].delivered, budget.Dated{Day: day, Cents: cents})
		}); err != nil {
		return nil, err
	}
	if err := loadForecastVisits(ctx, q, `
		SELECT v.client_id::text, `+forecastDayExpr+`, v.price_cents,
		       (CEIL(GREATEST(1, FLOOR(EXTRACT(EPOCH FROM (v.planned_end - v.planned_start)) / 60)) / 15.0) * 15)::int,
		       `+addonCentsWhen("TRUE")+`::int
		FROM visits v JOIN service_types s ON s.id=v.service_type_id
		WHERE v.tenant_id=$1 AND v.client_id::text = ANY($2) AND v.status IN ('planned','in_progress')
		  AND `+boundVisitSQL+` AND v.invoice_id IS NULL AND s.category <> 'verhinderungspflege'
		  AND `+forecastDayExpr+` BETWEEN $3::date AND $4::date`,
		args, func(client string, day time.Time, cents int) {
			shares[client].planned = append(shares[client].planned, budget.Dated{Day: day, Cents: cents})
		}); err != nil {
		return nil, err
	}
	if err := addForecastSeries(ctx, q, args, from.AddDate(0, 0, 1), last, shares); err != nil {
		return nil, err
	}

	out := make(map[string]*budget.Forecast, len(shares))
	for id, share := range shares {
		f := budget.Predict(*inputs[id], year, share.delivered, share.planned)
		out[id] = &f
	}
	return out, nil
}

// loadForecastVisits reads visits as client, day, price, minutes and add-on
// and adds each with its amount.
func loadForecastVisits(ctx context.Context, q Querier, sql string, args []any, add func(client string, day time.Time, cents int)) error {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			client         string
			day            time.Time
			price, minutes int
			addon          int
		)
		if err := rows.Scan(&client, &day, &price, &minutes, &addon); err != nil {
			return err
		}
		add(client, localDate(day), visitCents(price, minutes)+addon)
	}
	return rows.Err()
}

// addForecastSeries adds a visit for each day the active series of the
// clients (args: tenant, client IDs) would still get visits on, from from to last.
func addForecastSeries(ctx context.Context, q Querier, args []any, from, last time.Time, shares map[string]*forecastShare) error {
	created := map[string]forecastCovered{}
	rows, err := q.Query(ctx, `
		SELECT DISTINCT v.assignment_id::text, date_trunc('week', COALESCE(v.rescheduled_from, `+forecastDayExpr+`))::date,
		       COALESCE(v.rescheduled_from, `+forecastDayExpr+`)
		FROM visits v
		WHERE v.tenant_id=$1 AND v.client_id::text = ANY($2) AND v.assignment_id IS NOT NULL
		  AND COALESCE(v.rescheduled_from, `+forecastDayExpr+`) >= $3::date - 6`, args[:3]...)
	if err != nil {
		return err
	}
	for rows.Next() {
		var (
			id        string
			week, day time.Time
		)
		if err := rows.Scan(&id, &week, &day); err != nil {
			rows.Close()
			return err
		}
		covered, ok := created[id]
		if !ok {
			covered = forecastCovered{weeks: map[string]bool{}, days: map[string]bool{}}
			created[id] = covered
		}
		covered.weeks[week.Format(dayLayout)] = true
		covered.days[localDate(day).Format(dayLayout)] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	away := map[string][]absenceSpan{}
	rows, err = q.Query(ctx, `SELECT client_id::text, start_date, end_date FROM client_absences
		WHERE tenant_id=$1 AND client_id::text = ANY($2) AND start_date <= $4::date AND end_date >= $3::date`, args[:4]...)
	if err != nil {
		return err
	}
	for rows.Next() {
		var (
			client     string
			start, end time.Time
		)
		if err := rows.Scan(&client, &start, &end); err != nil {
			rows.Close()
			return err
		}
		away[client] = append(away[client], absenceSpan{serviceDayStart(start), serviceDayStart(end).AddDate(0, 0, 1)})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	rows, err = q.Query(ctx, `
		SELECT a.id::text, a.client_id::text, a.service_type_id::text, a.weekday, to_char(a.start_time,'HH24:MI'),
		       (EXTRACT(EPOCH FROM (a.end_time - a.start_time)) / 60)::int, a.valid_from, a.valid_to, a.interval_weeks, a.anchor_week,
		       `+patternColumnsSQL+`
		FROM assignments a JOIN service_types s ON s.id=a.service_type_id
		WHERE a.tenant_id=$1 AND a.client_id::text = ANY($2) AND a.active AND s.category <> 'verhinderungspflege'
		  AND a.valid_from <= $4::date AND (a.valid_to IS NULL OR a.valid_to >= $3::date)`, args[:4]...)
	if err != nil {
		return err
	}
	type visit struct {
		client, serviceType string
		day                 time.Time
		minutes             int
	}
	var pending []visit
	for rows.Next() {
		var (
			id, client, serviceType string
			s                       forecastSeries
			minutes                 int
			validFrom               time.Time
			validTo, anchor         *time.Time
			fields                  PatternFields
		)
		p := &s.Pattern
		if err := rows.Scan(append([]any{&id, &client, &serviceType, &p.Weekday, &s.StartClock, &minutes, &validFrom, &validTo, &p.IntervalWeeks, &anchor}, fields.targets()...)...); err != nil {
			rows.Close()
			return err
		}
		p.Kind, p.Weekdays, p.DailyKind, p.IntervalDays = fields.Pattern, fields.Weekdays, fields.DailyKind, fields.IntervalDays
		p.MonthOrdinal, p.SkipHolidays = fields.MonthOrdinal, fields.SkipHolidays
		p.ValidFrom = localDate(validFrom)
		if validTo != nil {
			end := localDate(*validTo)
			p.ValidTo = &end
		}
		if anchor != nil {
			p.Anchor = localDate(*anchor)
		}
		for _, day := range s.days(from, last, created[id], away[client]) {
			pending = append(pending, visit{client, serviceType, day, startedQuarters(minutes)})
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if len(pending) == 0 {
		return nil
	}

	clients, types, days := make([]string, len(pending)), make([]string, len(pending)), make([]string, len(pending))
	for i, v := range pending {
		clients[i], types[i], days[i] = v.client, v.serviceType, v.day.Format(dayLayout)
	}
	rows, err = q.Query(ctx, `
		SELECT service_price_at(s.id, u.d::date), COALESCE(`+addonPriceOn("u.c::uuid", "u.d::date")+`, 0)
		FROM unnest($1::text[], $2::text[], $3::text[]) WITH ORDINALITY AS u(t, d, c, n)
		JOIN service_types s ON s.id = u.t::uuid
		ORDER BY u.n`, types, days, clients)
	if err != nil {
		return err
	}
	defer rows.Close()
	for i := 0; rows.Next(); i++ {
		var price, addon int
		if err := rows.Scan(&price, &addon); err != nil {
			return err
		}
		v := pending[i]
		shares[v.client].planned = append(shares[v.client].planned, budget.Dated{Day: v.day, Cents: visitCents(price, v.minutes) + addon})
	}
	return rows.Err()
}
