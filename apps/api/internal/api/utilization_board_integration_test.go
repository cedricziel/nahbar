package api

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/config"
)

// The board stories use the pair KW 1 (Monday 4 January 2027) and KW 2 (11
// January 2027) like the two-weeks view.
const boardQuery = "/api/v1/utilization/board?week=2027-01-04"

// boardClient inserts a client with the given name.
func (e *itEnv) boardClient(t *testing.T, fx tenantFx, first, last string) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO clients (tenant_id, first_name, last_name, birth_date, payer_id, budget_cents, insurance_number, start_date)
		VALUES ($1,$2,$3,'1940-01-01',$4,100000,'A123456780','2020-01-01') RETURNING id::text`, fx.ID, first, last, fx.PayerID)
}

// boardSeries inserts a weekly series of the employee at the client on
// weekday (1 = Monday); interval 2 makes it run in the week of anchor and
// every second one after it.
func (e *itEnv) boardSeries(t *testing.T, fx tenantFx, employee, client string, weekday int, start, end string, interval int, anchor string) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, weekdays, start_time, end_time,
			valid_from, interval_weeks, anchor_week)
		VALUES ($1,$2,$3,$4,$5,ARRAY[$5::smallint],$6,$7,'2026-01-05',$8,NULLIF($9,'')::date) RETURNING id::text`,
		fx.ID, client, employee, fx.ServiceID, weekday, start, end, interval, anchor)
}

func boardRows(t *testing.T, out map[string]any) map[string]map[string]any {
	t.Helper()
	rows := map[string]map[string]any{}
	for _, raw := range out["rows"].([]any) {
		row := raw.(map[string]any)
		rows[row["name"].(string)] = row
	}
	return rows
}

// boardDay is the cell of week ("a" or "b") on weekday (1 = Monday).
func boardDay(t *testing.T, row map[string]any, week string, weekday int) map[string]any {
	t.Helper()
	days := row["days"].(map[string]any)[week].([]any)
	if len(days) != 7 {
		t.Fatalf("week %s has %d days, want seven", week, len(days))
	}
	return days[weekday-1].(map[string]any)
}

// tour renders the visits of a cell as "Kunde · Stunden · Zeit".
func tour(t *testing.T, day map[string]any) []string {
	t.Helper()
	var out []string
	for _, raw := range day["visits"].([]any) {
		v := raw.(map[string]any)
		out = append(out, fmt.Sprintf("%v · %v · %v–%v", v["clientName"], v["hours"], v["start"], v["end"]))
	}
	return out
}

func sameStrings(got, want []string) bool { return strings.Join(got, "|") == strings.Join(want, "|") }

// Story: auslastungsplanung: Tour eines Tages
func TestBoardShowsTheTourOfADay(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	meier := e.boardClient(t, fx.tenantFx, "Frau", "Meier")
	vogt := e.boardClient(t, fx.tenantFx, "Ilse", "Vogt")
	e.boardSeries(t, fx.tenantFx, fx.EmployeeID, meier, 1, "10:15", "12:15", 1, "")
	e.boardSeries(t, fx.tenantFx, fx.EmployeeID, vogt, 1, "08:00", "10:00", 2, "2027-01-04")

	out := fx.board(t, e, boardQuery)
	if a, b := out["weekA"].(map[string]any), out["weekB"].(map[string]any); a["start"] != "2027-01-04" || a["isoWeek"] != float64(1) || b["start"] != "2027-01-11" || b["isoWeek"] != float64(2) {
		t.Fatalf("weeks = %v and %v, want KW 1 and KW 2", a, b)
	}
	petra := boardRows(t, out)["Erika Muster"]
	if got, want := tour(t, boardDay(t, petra, "a", 1)), []string{"Ilse Vogt · 2 · 08:00–10:00", "Frau Meier · 2 · 10:15–12:15"}; !sameStrings(got, want) {
		t.Errorf("Monday of week A = %v, want %v", got, want)
	}
	if got, want := tour(t, boardDay(t, petra, "b", 1)), []string{"Frau Meier · 2 · 10:15–12:15"}; !sameStrings(got, want) {
		t.Errorf("Monday of week B = %v, want %v", got, want)
	}
	first := boardDay(t, petra, "a", 1)["visits"].([]any)[0].(map[string]any)
	if first["intervalWeeks"] != float64(2) {
		t.Errorf("the fortnightly visit has intervalWeeks %v, want 2", first["intervalWeeks"])
	}
}

// Story: auslastungsplanung: Abwesend und nicht verfügbar
// Story: auslastungsplanung: Verfügbarkeit erfassen
func TestBoardMarksAbsentAndUnavailableDays(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	office := fx.Tokens["office"]
	e.exec(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status)
		VALUES ($1,$2,'vacation','2027-01-11','2027-01-15',5,'approved')`, fx.ID, fx.EmployeeID)
	// Matthias saves the availability of Melanie (10 weekly hours), then the board shows it.
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.melanie, office, map[string]any{
		"weeklyHours": 10, "unavailableWeekdays": []int{5}, "planningNote": "ganzer Tag", "maxWeeklyHours": 12})

	out := fx.board(t, e, boardQuery)
	rows := boardRows(t, out)
	petra, melanie := rows["Erika Muster"], rows["Melanie Meyer"]
	for weekday := 1; weekday <= 5; weekday++ {
		if got := boardDay(t, petra, "b", weekday)["blocked"]; got != "absent" {
			t.Errorf("Petra, weekday %d of week B: blocked = %v, want absent", weekday, got)
		}
		if got := boardDay(t, petra, "a", weekday)["blocked"]; got != nil {
			t.Errorf("Petra, weekday %d of week A: blocked = %v, want free", weekday, got)
		}
	}
	for _, week := range []string{"a", "b"} {
		if got := boardDay(t, melanie, week, 5)["blocked"]; got != "unavailable" {
			t.Errorf("Melanie's Friday of week %s: blocked = %v, want unavailable", week, got)
		}
		if got := boardDay(t, melanie, week, 4)["blocked"]; got != nil {
			t.Errorf("Melanie's Thursday of week %s: blocked = %v, want free", week, got)
		}
	}
	if melanie["planningNote"] != "ganzer Tag" || melanie["maxWeeklyHours"] != float64(12) {
		t.Errorf("Melanie's row shows note %v and maximum %v, want „ganzer Tag“ and 12", melanie["planningNote"], melanie["maxWeeklyHours"])
	}
	// The board names no reason for an absence.
	if raw := fmt.Sprint(petra); strings.Contains(raw, "vacation") || strings.Contains(raw, "sick") || strings.Contains(raw, "Urlaub") {
		t.Errorf("Petra's row names the reason of the absence: %s", raw)
	}
}

// Story: auslastungsplanung: Plus- und Minusstunden über zwei Wochen
func TestBoardCountsPlusAndMinusHoursOverBothWeeks(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	e.exec(t, `UPDATE employees SET weekly_hours=10 WHERE id IN ($1,$2)`, fx.sandra, fx.melanie)
	plan := func(employee string, days ...string) {
		for i := 0; i < len(days); i += 2 {
			hours := 0
			fmt.Sscan(days[i+1], &hours)
			e.plan(t, fx, employee, days[i], hours)
		}
	}
	// Petra 18 and 16, Sandra 11 and 10, Melanie 12 and 10.
	plan(fx.EmployeeID, "2027-01-04", "4", "2027-01-05", "4", "2027-01-06", "4", "2027-01-07", "4", "2027-01-08", "2",
		"2027-01-11", "4", "2027-01-12", "4", "2027-01-13", "4", "2027-01-14", "4")
	plan(fx.sandra, "2027-01-04", "6", "2027-01-05", "5", "2027-01-11", "5", "2027-01-12", "5")
	plan(fx.melanie, "2027-01-04", "6", "2027-01-05", "6", "2027-01-11", "5", "2027-01-12", "5")

	rows := boardRows(t, fx.board(t, e, boardQuery))
	for _, want := range []struct {
		name                   string
		soll, istA, istB, plus float64
		level                  string
	}{
		{"Erika Muster", 20, 18, 16, -6, "under"},
		{"Sandra Sommer", 10, 11, 10, 1, "ok"},
		{"Melanie Meyer", 10, 12, 10, 2, "over"},
	} {
		row := rows[want.name]
		a, b := row["a"].(map[string]any), row["b"].(map[string]any)
		if row["weeklyHours"] != want.soll || a["istHours"] != want.istA || b["istHours"] != want.istB ||
			row["plusMinus"] != want.plus || row["plusMinusLevel"] != want.level {
			t.Errorf("%s: soll %v, ist %v and %v, plus/minus %v (%v); want %v, %v and %v, %v (%v)", want.name,
				row["weeklyHours"], a["istHours"], b["istHours"], row["plusMinus"], row["plusMinusLevel"],
				want.soll, want.istA, want.istB, want.plus, want.level)
		}
	}
}

func TestPlusMinusLevelBandsAreInclusive(t *testing.T) {
	for _, tc := range []struct {
		hours float64
		want  string
	}{
		{-1.25, "under"}, {-1.0, "ok"}, {-0.75, "ok"}, {0, "ok"}, {0.75, "ok"}, {1.0, "ok"}, {1.75, "over"},
	} {
		if got := plusMinusLevel(tc.hours); got != tc.want {
			t.Errorf("plusMinusLevel(%v) = %s, want %s", tc.hours, got, tc.want)
		}
	}
}

// Story: auslastungsplanung: Wochenendbesuche zählen mit
func TestBoardCountsWeekendVisitsAndReportsThem(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	e.exec(t, `UPDATE employees SET weekly_hours=10 WHERE id=$1`, fx.melanie)
	e.plan(t, fx, fx.melanie, "2027-01-04", 4)
	e.plan(t, fx, fx.melanie, "2027-01-05", 4)
	e.plan(t, fx, fx.melanie, "2027-01-11", 5)
	e.plan(t, fx, fx.melanie, "2027-01-12", 4)
	saturday := e.boardClient(t, fx.tenantFx, "Helga", "Schneider")
	e.boardSeries(t, fx.tenantFx, fx.melanie, saturday, 6, "09:00", "12:00", 2, "2027-01-04")

	out := fx.board(t, e, boardQuery)
	melanie := boardRows(t, out)["Melanie Meyer"]
	if a, b := melanie["a"].(map[string]any)["istHours"], melanie["b"].(map[string]any)["istHours"]; a != float64(11) || b != float64(9) {
		t.Errorf("ist = %v and %v, want 11 and 9 with the Saturday", a, b)
	}
	if melanie["plusMinus"] != float64(0) || melanie["plusMinusLevel"] != "ok" {
		t.Errorf("plus/minus = %v (%v), want 0 (ok)", melanie["plusMinus"], melanie["plusMinusLevel"])
	}
	if out["hiddenWeekendVisits"] != float64(1) {
		t.Errorf("hiddenWeekendVisits = %v, want 1", out["hiddenWeekendVisits"])
	}
	if got := tour(t, boardDay(t, melanie, "a", 6)); !sameStrings(got, []string{"Helga Schneider · 3 · 09:00–12:00"}) {
		t.Errorf("Saturday of week A = %v, want the visit", got)
	}
}

// Story: auslastungsplanung: Über Höchststunden
func TestBoardFlagsAWeekAboveTheMaximumHours(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	e.exec(t, `UPDATE employees SET weekly_hours=10, max_weekly_hours=12 WHERE id=$1`, fx.melanie)
	e.plan(t, fx, fx.melanie, "2027-01-04", 7)
	e.plan(t, fx, fx.melanie, "2027-01-05", 6)
	e.plan(t, fx, fx.melanie, "2027-01-11", 6)

	melanie := boardRows(t, fx.board(t, e, boardQuery))["Melanie Meyer"]
	if a, b := melanie["a"].(map[string]any), melanie["b"].(map[string]any); a["overMax"] != true || b["overMax"] != false {
		t.Errorf("overMax = %v in week A and %v in week B, want true and false", a["overMax"], b["overMax"])
	}
}

// A visit is what happens: it overrides its series on the day, a substitute
// takes the entry along, and a cancelled one removes it.
func TestBoardLetsVisitsOverrideTheirSeries(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	meier := e.boardClient(t, fx.tenantFx, "Frau", "Meier")
	series := e.boardSeries(t, fx.tenantFx, fx.EmployeeID, meier, 1, "08:00", "10:00", 1, "")
	visit := func(day, employee, status string) {
		e.exec(t, `INSERT INTO visits (tenant_id, assignment_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents)
			VALUES ($1,$2,$3,$4,$5,$6::date + time '08:00',$6::date + time '10:00',$7,3000)`,
			fx.ID, series, meier, employee, fx.ServiceID, day, status)
	}
	visit("2027-01-04", fx.sandra, "planned")       // substitute in week A
	visit("2027-01-11", fx.EmployeeID, "cancelled") // called off in week B

	rows := boardRows(t, fx.board(t, e, boardQuery))
	if got := tour(t, boardDay(t, rows["Sandra Sommer"], "a", 1)); !sameStrings(got, []string{"Frau Meier · 2 · 08:00–10:00"}) {
		t.Errorf("the substitute's Monday = %v, want the visit", got)
	}
	petra := rows["Erika Muster"]
	if got := tour(t, boardDay(t, petra, "a", 1)); len(got) != 0 {
		t.Errorf("Petra's Monday in week A = %v, want nothing: the visit moved to Sandra", got)
	}
	if got := tour(t, boardDay(t, petra, "b", 1)); len(got) != 0 {
		t.Errorf("Petra's Monday in week B = %v, want nothing: the visit is cancelled", got)
	}
	if a, b := petra["a"].(map[string]any)["istHours"], petra["b"].(map[string]any)["istHours"]; a != float64(0) || b != float64(0) {
		t.Errorf("Petra's ist = %v and %v, want 0 and 0", a, b)
	}
}

func TestBoardIsForWhoMayReadTheSchedule(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	e.expect(t, 403, "GET", boardQuery, fx.Tokens["field"], nil)
	e.expect(t, 403, "GET", boardQuery, fx.Tokens["client"], nil)

	// The team lead of team A sees both teams and may plan only team A.
	rows := boardRows(t, e.expect(t, 200, "GET", boardQuery, fx.Tokens["teamlead"], nil))
	if rows["Erika Muster"]["editable"] != true || rows["Melanie Meyer"]["editable"] != false {
		t.Errorf("editable = %v for team A and %v for team B, want true and false",
			rows["Erika Muster"]["editable"], rows["Melanie Meyer"]["editable"])
	}
	for _, name := range []string{"Erika Muster", "Melanie Meyer"} {
		if boardRows(t, fx.board(t, e, boardQuery))[name]["editable"] != true {
			t.Errorf("the office may plan %s", name)
		}
	}
	e.expect(t, 400, "GET", "/api/v1/utilization/board?week=morgen", fx.Tokens["office"], nil)
	e.expect(t, 400, "GET", boardQuery+"&employmentType=freelance", fx.Tokens["office"], nil)
	if _, ok := boardRows(t, e.expect(t, 200, "GET", boardQuery+"&team=Team+B", fx.Tokens["office"], nil))["Erika Muster"]; ok {
		t.Error("the team filter keeps a carer of another team")
	}
}

func (fx twoWeeksFx) board(t *testing.T, e *itEnv, query string) map[string]any {
	t.Helper()
	return e.expect(t, 200, "GET", query, fx.Tokens["office"], nil)
}

// queryCounter counts the statements a pool sends.
type queryCounter struct {
	mu   sync.Mutex
	sqls []string
}

func (c *queryCounter) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sqls = append(c.sqls, strings.TrimSpace(data.SQL))
	return ctx
}

func (c *queryCounter) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

// selects counts the reads of the carers' data: every SELECT except the
// session and permission lookups around the request.
func (c *queryCounter) selects() (n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, sql := range c.sqls {
		if strings.HasPrefix(sql, "SELECT") && !strings.Contains(sql, "set_config") && !strings.Contains(sql, "FROM users") &&
			!strings.Contains(sql, "FROM tenants") && !strings.Contains(sql, "role_grants") && !strings.Contains(sql, "FROM roles") {
			n++
		}
	}
	return n
}

// countedEnv is a second server on the same database whose pool counts statements.
func (e *itEnv) countedEnv(t *testing.T) (*itEnv, *queryCounter) {
	t.Helper()
	u, err := url.Parse(os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword("matthias_app", "matthias_app_dev")
	cfg, err := pgxpool.ParseConfig(u.String())
	if err != nil {
		t.Fatal(err)
	}
	counter := &queryCounter{}
	cfg.ConnConfig.Tracer = counter
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	srv := New(config.Config{JWTSecret: testSecret, TokenTTLHours: 1}, pool)
	t.Cleanup(func() { _ = srv.Close(context.Background()); pool.Close() })
	return &itEnv{owner: e.owner, app: pool, srv: srv, handler: srv.Handler(), hash: e.hash}, counter
}

// The board reads with a fixed number of queries, however many carers and
// visits it shows.
func TestBoardQueryCountDoesNotGrowWithTheCarers(t *testing.T) {
	e := newEnv(t)
	fx := e.newTwoWeeksTenant(t)
	counted, counter := e.countedEnv(t)
	client := e.boardClient(t, fx.tenantFx, "Frau", "Meier")
	office := fx.Tokens["office"]
	selectsOfABoard := func() int {
		counter.mu.Lock()
		counter.sqls = nil
		counter.mu.Unlock()
		counted.expect(t, 200, "GET", boardQuery, office, nil)
		return counter.selects()
	}

	e.boardSeries(t, fx.tenantFx, fx.EmployeeID, client, 1, "08:00", "10:00", 1, "")
	few := selectsOfABoard()
	for i := 0; i < 30; i++ {
		carer := e.addEmployee(t, fx.ID, "Team A")
		for day := 1; day <= 5; day++ {
			e.boardSeries(t, fx.tenantFx, carer, client, day, "08:00", "09:00", 1, "")
			e.plan(t, fx, carer, fmt.Sprintf("2027-01-%02d", 3+day), 1)
		}
	}
	many := selectsOfABoard()
	if few < 3 {
		t.Fatalf("the board used %d queries, the counter misses them", few)
	}
	if few != many || many > 5 {
		t.Errorf("the board used %d queries for 3 carers and %d for 33, want the same and at most 5", few, many)
	}
}
