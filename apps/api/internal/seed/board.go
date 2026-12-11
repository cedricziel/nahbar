package seed

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/db"
)

// The planning demo (openspec changes auslastungsplanung, bedarf-einsaetze,
// anfahrtspauschale-abweichend, einsatz-besonderheit): tours that fill the Soll
// of every carer, open demand to drag onto the board, a household with a
// deviating Anfahrtspauschale, and the particulars of a client and a visit.
// Every tenant gets the same picture, relative to today.

// Demo clients by their index in the tenant (see clientName). The last six
// have open demand and take no series from the tours; the household shares an
// address.
const (
	demandFirstClient = 34
	householdFirst    = 12
	householdSecond   = 13
	particularsClient = 0
)

// Carers by their index in the tenant whose pair of weeks is not green:
// yellowCarer plans 2 hours over the Soll, redCarer 6 hours under it.
const (
	yellowCarer = 9
	redCarer    = 7
)

// Time of a tour, in minutes since midnight: visits start at the full or half
// hour between dayStart and dayEnd, with travelGap between two of a carer and a
// free midday break, so a carer can still be given a short visit at noon.
const (
	dayStart  = 8 * 60
	dayEnd    = 19 * 60
	travelGap = 30
	longest   = 120
	// Nobody has a planned visit across the midday break from lunchFrom to lunchTo.
	lunchFrom = 12*60 + 30
	lunchTo   = 14 * 60
)

// roster is the seeded part of a tenant the planning demo builds on, in the
// order the seed created it.
type roster struct {
	tenantID   string
	employees  []employee
	clients    []client
	serviceIDs []string
	officeID   string
}

// loadRoster finds the seeded employees, clients and services of a tenant by
// their generated names. ok is false when one is missing, say after it was
// deleted; the demo then leaves the tenant alone.
func loadRoster(ctx context.Context, c querier, spec tenantSpec, index int) (r roster, ok bool, err error) {
	if err = c.QueryRow(ctx, `SELECT id::text FROM tenants WHERE slug=$1`, spec.Slug).Scan(&r.tenantID); errors.Is(err, pgx.ErrNoRows) {
		return r, false, nil
	} else if err != nil {
		return r, false, err
	}
	employees, err := namedIDs(ctx, c, `SELECT id::text, first_name, last_name, weekly_hours::float8 FROM employees
		WHERE tenant_id=$1 ORDER BY created_at, id`, r.tenantID)
	if err != nil {
		return r, false, err
	}
	for i := range 12 {
		first, last := employeeName(index, i)
		found, has := employees[first+" "+last]
		if !has {
			return r, false, nil
		}
		r.employees = append(r.employees, employee{ID: found.id, First: first, Last: last, Weekly: found.weekly})
	}
	clients, err := namedIDs(ctx, c, `SELECT id::text, first_name, last_name, 0::float8 FROM clients
		WHERE tenant_id=$1 ORDER BY created_at, id`, r.tenantID)
	if err != nil {
		return r, false, err
	}
	for i := range 40 {
		first, last := clientName(i)
		found, has := clients[first+" "+last]
		if !has {
			return r, false, nil
		}
		r.clients = append(r.clients, client{ID: found.id, First: first, Last: last})
	}
	for _, sv := range services {
		var id string
		err := c.QueryRow(ctx, `SELECT id::text FROM service_types WHERE tenant_id=$1 AND code=$2`, r.tenantID, sv.Code).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return r, false, nil
		} else if err != nil {
			return r, false, err
		}
		r.serviceIDs = append(r.serviceIDs, id)
	}
	if r.officeID, err = officeUser(ctx, c, r.tenantID); err != nil {
		return r, false, err
	}
	return r, r.officeID != "", nil
}

type namedRow struct {
	id     string
	weekly float64
}

// namedIDs maps "First Last" to the oldest row of that name.
func namedIDs(ctx context.Context, c querier, query, tenantID string) (map[string]namedRow, error) {
	rows, err := c.Query(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]namedRow{}
	for rows.Next() {
		var id, first, last string
		var weekly float64
		if err := rows.Scan(&id, &first, &last, &weekly); err != nil {
			return nil, err
		}
		if _, seen := out[first+" "+last]; !seen {
			out[first+" "+last] = namedRow{id, weekly}
		}
	}
	return out, rows.Err()
}

// officeUser is the oldest office user of the tenant, or "".
func officeUser(ctx context.Context, c querier, tenantID string) (string, error) {
	var id string
	err := c.QueryRow(ctx, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office' ORDER BY created_at, id LIMIT 1`,
		tenantID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return id, err
}

// backfillPlanningDemo gives demo tenants seeded before the planning board
// existed its tours, open demand, household agreement and particulars. A tenant
// whose first client with open demand has a slot already has them; so a
// planner who changed the tours is not overruled at the next deploy.
func backfillPlanningDemo(ctx context.Context, c querier) error {
	today := truncateDay(time.Now())
	for index, spec := range specs {
		r, ok, err := loadRoster(ctx, c, spec, index)
		if err != nil {
			return fmt.Errorf("planning demo %s: %w", spec.Slug, err)
		}
		if !ok {
			slog.Warn("planning demo skipped: a seeded employee, client or service of the tenant is missing", "tenant", spec.Slug)
			continue
		}
		var done bool
		if err := c.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM client_care_slots WHERE client_id=$1)`,
			r.clients[demandFirstClient].ID).Scan(&done); err != nil {
			return fmt.Errorf("planning demo %s: %w", spec.Slug, err)
		}
		if done {
			continue
		}
		added, err := planTours(ctx, c, r, today)
		if err != nil {
			return fmt.Errorf("planning demo %s: %w", spec.Slug, err)
		}
		// The month before may be invoiced already; leave its days alone.
		from := today.AddDate(0, 0, -42)
		if first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.Local); from.Before(first) {
			from = first
		}
		if err := insertSeriesVisits(ctx, c, r.tenantID, added, from, today); err != nil {
			return fmt.Errorf("planning demo %s: %w", spec.Slug, err)
		}
		if err := seedPlanningExtras(ctx, c, r, today); err != nil {
			return fmt.Errorf("planning demo %s: %w", spec.Slug, err)
		}
	}
	return nil
}

// seedPlanningExtras adds what does not need new series: the open demand, the
// household agreement and the particulars.
func seedPlanningExtras(ctx context.Context, c querier, r roster, today time.Time) error {
	if err := seedOpenDemand(ctx, c, r); err != nil {
		return err
	}
	if err := seedHousehold(ctx, c, r, today); err != nil {
		return err
	}
	return seedParticulars(ctx, c, r, today)
}

// weeklyGoal is the weekly hours the demo plans for the carer with the index.
// Most are within half an hour of the Soll, so the pair of weeks lands within
// the green band of ±1 hour; the yellow and the red carer are off on purpose.
func weeklyGoal(index int, soll float64) float64 {
	switch index {
	case yellowCarer:
		return soll + 1
	case redCarer:
		return soll - 3
	}
	return soll + [...]float64{0, 0, 0.5, 0, -0.5}[index%5]
}

// span is a stretch of a day in minutes since midnight.
type span struct{ from, to int }

// spans collects the stretches already taken, by carer or client and weekday.
type spans map[string][]span

func spanKey(id string, weekday int) string { return fmt.Sprintf("%s/%d", id, weekday) }

// free says whether from to to, widened by gap on both sides, touches nothing taken.
func (s spans) free(id string, weekday, from, to, gap int) bool {
	for _, taken := range s[spanKey(id, weekday)] {
		if from < taken.to+gap && taken.from < to+gap {
			return false
		}
	}
	return true
}

func (s spans) take(id string, weekday, from, to int) {
	s[spanKey(id, weekday)] = append(s[spanKey(id, weekday)], span{from, to})
}

func minutesOf(clock string) int {
	var h, m int
	fmt.Sscanf(clock, "%d:%d", &h, &m)
	return h*60 + m
}

func clockOf(minutes int) string { return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60) }

// weekAOf is the Monday of week A of the pair that holds day, as the planning
// board counts it: an odd ISO week, with the even one after it as week B.
func weekAOf(day time.Time) time.Time {
	monday := truncateDay(day).AddDate(0, 0, -(isoWeekday(day) - 1))
	if _, week := monday.ISOWeek(); week%2 == 0 {
		monday = monday.AddDate(0, 0, -7)
	}
	return monday
}

func isoWeekday(day time.Time) int {
	if wd := int(day.Weekday()); wd != 0 {
		return wd
	}
	return 7
}

// planTours adds series so that every carer's plan comes to weeklyGoal hours:
// two-hour visits from Monday to Friday in the gaps of the existing tours, with
// a travel gap between two and no client in two places at once. A goal that is
// half an hour off a whole hour takes one visit of an hour every second week.
// The clients with open demand take none, so their demand stays open.
func planTours(ctx context.Context, c querier, r roster, today time.Time) ([]assignment, error) {
	rows, err := c.Query(ctx, `
		SELECT employee_id::text, client_id::text, weekday, to_char(start_time,'HH24:MI'), to_char(end_time,'HH24:MI'), interval_weeks
		FROM assignments WHERE tenant_id=$1 AND active AND (valid_to IS NULL OR valid_to >= $2)`, r.tenantID, today)
	if err != nil {
		return nil, err
	}
	carerBusy, clientBusy, planned := spans{}, spans{}, map[string]float64{}
	for rows.Next() {
		var carer, clientID, start, end string
		var weekday, every int
		if err := rows.Scan(&carer, &clientID, &weekday, &start, &end, &every); err != nil {
			rows.Close()
			return nil, err
		}
		from, to := minutesOf(start), minutesOf(end)
		carerBusy.take(carer, weekday, from, to)
		clientBusy.take(clientID, weekday, from, to)
		planned[carer] += float64(to-from) / 60 / float64(every)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	anchor := weekAOf(today)
	candidates := r.clients[:demandFirstClient]
	var added []assignment
	for ci, carer := range r.employees {
		need := int(math.Round((weeklyGoal(ci, carer.Weekly) - planned[carer.ID]) * 60))
		place := func(minutes, every int) error {
			for k := range 6 {
				// Spread the days over the week, with Saturday as the last resort.
				weekday := (ci+len(added)+k)%5 + 1
				if k == 5 {
					weekday = 6
				}
				for start := dayStart; start+minutes <= dayEnd; start += 30 {
					if start < lunchTo && start+minutes > lunchFrom ||
						!carerBusy.free(carer.ID, weekday, start, start+minutes, travelGap) {
						continue
					}
					for off := range candidates {
						cl := candidates[(ci*5+len(added)*7+off)%len(candidates)]
						if !clientBusy.free(cl.ID, weekday, start, start+minutes, 0) {
							continue
						}
						svc := (ci + len(added)) % len(services)
						a := assignment{
							ClientID: cl.ID, EmployeeID: carer.ID, ServiceID: r.serviceIDs[svc],
							StartTime: clockOf(start), EndTime: clockOf(start + minutes), Weekday: weekday,
							Price: services[svc].Price, IntervalWeeks: every, Anchor: anchor,
						}
						var anchorWeek any
						if every > 1 {
							anchorWeek = anchor.Format("2006-01-02")
						}
						if err := c.QueryRow(ctx, `
							INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday,
								start_time, end_time, valid_from, valid_to, active, notes, interval_weeks, anchor_week)
							VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NULL,true,'',$9,$10) RETURNING id::text`,
							r.tenantID, a.ClientID, a.EmployeeID, a.ServiceID, a.Weekday, a.StartTime, a.EndTime,
							today.AddDate(0, 0, -56), every, anchorWeek).Scan(&a.ID); err != nil {
							return err
						}
						carerBusy.take(carer.ID, weekday, start, start+minutes)
						clientBusy.take(cl.ID, weekday, start, start+minutes)
						added = append(added, a)
						return nil
					}
				}
			}
			return fmt.Errorf("no room in the tour of %s %s for %d minutes", carer.First, carer.Last, minutes)
		}
		if need%60 != 0 {
			if err := place(60, 2); err != nil {
				return nil, err
			}
			need -= 30
		}
		for need > 0 {
			minutes := min(longest, need)
			if err := place(minutes, 1); err != nil {
				return nil, err
			}
			need -= minutes
		}
	}
	return added, nil
}

// demandDef is the care demand of one demo client: a slot of the rhythm
// "visits every intervalWeeks weeks", within a time window or without one.
type demandDef struct {
	label                          string
	visits, intervalWeeks, minutes int
	from, to                       string
	service                        int
	// regularCarer is the index of the Stammkraft, 0 for none.
	regularCarer int
}

// demandDefs spreads six clients over the morning and the afternoon, weekly and
// every second week. The first two have a series already and lack the second
// visit; the others have none.
var demandDefs = []demandDef{
	{label: "vormittags", visits: 2, intervalWeeks: 1, minutes: 120, from: "09:00", to: "12:00", service: 0},
	{label: "nachmittags", visits: 2, intervalWeeks: 1, minutes: 90, from: "13:30", to: "17:00", service: 3},
	{label: "morgens", visits: 1, intervalWeeks: 1, minutes: 120, from: "08:00", to: "11:00", service: 0, regularCarer: 2},
	{label: "nachmittags", visits: 1, intervalWeeks: 2, minutes: 180, from: "14:00", to: "16:00", service: 2},
	{label: "vormittags", visits: 1, intervalWeeks: 1, minutes: 90, from: "10:00", to: "12:00", service: 4},
	{label: "Einsatz 1", visits: 1, intervalWeeks: 2, minutes: 120, service: 0},
}

func seedOpenDemand(ctx context.Context, c querier, r roster) error {
	for i, d := range demandDefs {
		var from, to, carer any
		if d.from != "" {
			from, to = d.from, d.to
		}
		if d.regularCarer > 0 {
			carer = r.employees[d.regularCarer].ID
		}
		if _, err := c.Exec(ctx, `
			INSERT INTO client_care_slots (tenant_id, client_id, position, label, care_pattern, care_visits,
				care_interval_weeks, care_minutes, care_staff, care_service_type_id, time_from, time_to, employee_id)
			VALUES ($1,$2,1,$3,'weekly',$4,$5,$6,1,$7,$8,$9,$10)
			ON CONFLICT (client_id, position) DO NOTHING`,
			r.tenantID, r.clients[demandFirstClient+i].ID, d.label, d.visits, d.intervalWeeks, d.minutes,
			r.serviceIDs[d.service], from, to, carer); err != nil {
			return fmt.Errorf("care slot of client %d: %w", demandFirstClient+i, err)
		}
	}
	return nil
}

// seedHousehold lets two clients live at one address. The first pays the
// Anfahrtspauschale of the catalogue; the second has agreed on half of it, as
// the second person of a household visited in a row.
func seedHousehold(ctx context.Context, c querier, r roster, today time.Time) error {
	first, second := r.clients[householdFirst], r.clients[householdSecond]
	if _, err := c.Exec(ctx, `
		UPDATE clients t SET street=h.street, zip=h.zip, city=h.city, lat=h.lat, lng=h.lng
		FROM clients h WHERE t.id=$2 AND h.id=$1 AND t.tenant_id=$3 AND h.tenant_id=$3`,
		first.ID, second.ID, r.tenantID); err != nil {
		return fmt.Errorf("household address: %w", err)
	}
	flat, err := db.EnsureDefaultTravelFlat(ctx, c, r.tenantID)
	if err != nil {
		return err
	}
	since := monthStart(today).AddDate(0, -1, 0)
	_, err = c.Exec(ctx, `
		INSERT INTO client_addon_prices (tenant_id, client_id, service_type_id, amount_cents, valid_from, note, created_by)
		SELECT $1,$2,$3,250,$4,$5,$6
		WHERE NOT EXISTS (SELECT 1 FROM client_addon_prices WHERE client_id=$2 AND service_type_id=$3)`,
		r.tenantID, second.ID, flat, since,
		fmt.Sprintf("Gleicher Haushalt wie %s %s: Anfahrt nur zum halben Preis vereinbart.", first.First, first.Last), r.officeID)
	return err
}

// seedParticulars gives one client Besonderheiten and one visit today a
// Besonderheit of the office, unless they have one already.
func seedParticulars(ctx context.Context, c querier, r roster, today time.Time) error {
	if _, err := c.Exec(ctx, `
		UPDATE clients SET care_hints=$3 WHERE tenant_id=$1 AND id=$2 AND care_hints=''`,
		r.tenantID, r.clients[particularsClient].ID,
		"Hört schlecht, bitte laut und deutlich sprechen. Der Rollator steht im Flur. Ersatzschlüssel liegt bei den Nachbarn."); err != nil {
		return err
	}
	_, err := c.Exec(ctx, `
		UPDATE visits SET team_hint=$3, team_hint_by=$4, team_hint_at=now()
		WHERE id = (
			SELECT id FROM visits
			WHERE tenant_id=$1 AND employee_id=$2 AND planned_start >= $5 AND planned_start < $6 AND team_hint=''
			ORDER BY planned_end > now() DESC, planned_start DESC LIMIT 1)`,
		r.tenantID, r.employees[0].ID, "Heute Arztfahrt: Termin beim Hausarzt, bitte Versichertenkarte und Medikamentenplan mitnehmen.",
		r.officeID, today, today.AddDate(0, 0, 1))
	return err
}
