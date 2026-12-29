package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/seed"
)

// perfBudget is the ceiling for one request against the demo data (task 7.3).
const perfBudget = 100 * time.Millisecond

type perfCase struct{ name, path string }

// perfCases are the list, utilization and dashboard endpoints with the
// filters the app sends: the current week, the current month, a single day.
func perfCases(now time.Time) []perfCase {
	month := now.Format("2006-01")
	monday := mondayOf(now)
	week := monday.Format("2006-01-02")
	weekEnd := monday.AddDate(0, 0, 6).Format("2006-01-02")
	today := now.Format("2006-01-02")
	return []perfCase{
		{"clients", "/api/v1/clients"},
		{"clients search", "/api/v1/clients?query=an&status=active"},
		{"employees", "/api/v1/employees"},
		{"schedule week", "/api/v1/schedule?weekStart=" + week},
		{"assignments", "/api/v1/assignments"},
		{"visits week", "/api/v1/visits?from=" + week + "&to=" + weekEnd},
		{"visits day", "/api/v1/visits?date=" + today},
		{"visits in progress", "/api/v1/visits?status=in_progress"},
		{"invoices", "/api/v1/invoices"},
		{"invoices month", "/api/v1/invoices?month=" + month},
		{"invoices issued", "/api/v1/invoices?status=issued"},
		{"trips month", "/api/v1/trips?month=" + month},
		{"travel statements", "/api/v1/travel-statements"},
		{"absences", "/api/v1/absences"},
		{"absences month", "/api/v1/absences?month=" + month},
		{"absences requested", "/api/v1/absences?status=requested"},
		{"utilization", "/api/v1/utilization?month=" + month},
		{"utilization filtered", "/api/v1/utilization?month=" + month + "&employmentType=part_time"},
		{"dashboard", "/api/v1/dashboard?month=" + month},
		{"dashboard team A", "/api/v1/dashboard?month=" + month + "&team=Team+A"},
		{"dashboard team 1", "/api/v1/dashboard?month=" + month + "&team=Team+1"},
		{"invoices team", "/api/v1/invoices?status=issued&team=Team+A"},
		{"chat counters", "/api/v1/chat/counters"},
		{"chat rooms", "/api/v1/chat/rooms"},
	}
}

// measure runs the request a few times and returns the median duration. The
// first call warms caches and plan state and is not counted.
func (e *itEnv) measure(t *testing.T, path, token string) time.Duration {
	t.Helper()
	const runs = 5
	durations := make([]time.Duration, 0, runs)
	for i := 0; i <= runs; i++ {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		start := time.Now()
		e.handler.ServeHTTP(rec, req)
		elapsed := time.Since(start)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: status %d: %s", path, rec.Code, rec.Body.String())
		}
		if i > 0 {
			durations = append(durations, elapsed)
		}
	}
	sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })
	return durations[len(durations)/2]
}

// assertWithinBudget skips the invoice endpoints unless the role may read invoices.
func (e *itEnv) assertWithinBudget(t *testing.T, label, token string, billing bool) {
	t.Helper()
	cases := perfCases(time.Now())
	for _, room := range items(t, e.expect(t, 200, "GET", chatRoomsPath, token, nil)) {
		if room["general"] == true {
			cases = append(cases, perfCase{"chat history", messagesPath(room["id"].(string))})
		}
	}
	for _, c := range cases {
		if !billing && strings.HasPrefix(c.path, "/api/v1/invoices") {
			continue
		}
		got := e.measure(t, c.path, token)
		t.Logf("PERF %-12s %-20s %6.1f ms", label, c.name, float64(got.Microseconds())/1000)
		if got >= perfBudget {
			t.Errorf("%s %s (%s) took %v, budget %v", label, c.name, c.path, got, perfBudget)
		}
	}
}

func TestEndpointLatencyOnSeedData(t *testing.T) {
	e := newEnv(t)
	if _, err := seed.Run(context.Background(), e.owner); err != nil {
		t.Fatal(err)
	}
	for _, login := range []struct {
		label, email string
		billing      bool
	}{
		{"seed-office", "demo@matthias.de", true},
		{"seed-teamlead", "team@matthias.de", false},
	} {
		out := e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": login.email, "password": "demo1234"})
		e.assertWithinBudget(t, login.label, out["token"].(string), login.billing)
	}
}

// TestEndpointLatencyAtScale repeats the check against a tenant roughly a
// hundred times the size of one demo tenant, where a missing index shows.
// It is heavy, so `make perf` opts in with PERF_SCALE=1.
func TestEndpointLatencyAtScale(t *testing.T) {
	if os.Getenv("PERF_SCALE") == "" {
		t.Skip("PERF_SCALE is unset")
	}
	e := newEnv(t)
	fx := e.newTenant(t)
	e.bulkLoad(t, fx)
	e.assertWithinBudget(t, "scale-office", fx.Tokens["office"], true)
	e.assertWithinBudget(t, "scale-teamlead", fx.Tokens["teamlead"], false)
}

// bulkLoad adds 60 employees in five teams, 400 clients, 1500 weekly
// assignments, 80k visits over the last year, 50k trips, 6k invoices and 3k
// absences, spread deterministically.
func (e *itEnv) bulkLoad(t *testing.T, fx tenantFx) {
	t.Helper()
	t.Cleanup(func() {
		for _, table := range []string{"chat_messages", "trips", "visits", "invoice_lines", "invoices", "absences", "assignments", "travel_statements"} {
			_, _ = e.owner.Exec(context.Background(), fmt.Sprintf(`DELETE FROM %s WHERE tenant_id=$1`, table), fx.ID)
		}
	})
	statements := []string{
		`INSERT INTO employees (tenant_id, first_name, last_name, employment_type, weekly_hours, team)
		 SELECT $1, 'E'||g, 'Perf'||lpad(g::text,3,'0'), 'part_time', 20+(g%3)*10, 'Team '||(g%5) FROM generate_series(1,60) g`,
		`INSERT INTO clients (tenant_id, first_name, last_name, birth_date, care_level, city, payer_id, budget_cents)
		 SELECT $1, 'C'||g, 'Kunde'||lpad(g::text,4,'0'), '1940-01-01', 1+g%5, 'Stadt'||(g%20), $2, 13100 FROM generate_series(1,400) g`,
		`INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time, valid_from)
		 SELECT $1, c.id, e.id, $3, 1+x.g%5, '09:00', '10:00', CURRENT_DATE - 400
		 FROM generate_series(1,1500) x(g)
		 JOIN (SELECT id, row_number() OVER (ORDER BY id) rn FROM clients WHERE tenant_id=$1) c ON c.rn=1+(x.g::bigint*7)%400
		 JOIN (SELECT id, row_number() OVER (ORDER BY id) rn FROM employees WHERE tenant_id=$1) e ON e.rn=1+(x.g::bigint*13)%61`,
		`INSERT INTO visits (tenant_id, assignment_id, client_id, employee_id, service_type_id, planned_start, planned_end,
		                     actual_start, actual_end, status, price_cents, published_at)
		 SELECT $1, NULL, c.id, e.id, $3, x.ts, x.ts + interval '1 hour',
		        CASE WHEN x.ts < now() THEN x.ts END, CASE WHEN x.ts < now() THEN x.ts + interval '1 hour' END,
		        CASE WHEN x.ts < now() THEN 'completed' ELSE 'planned' END, 3000, x.ts
		 FROM (SELECT g, date_trunc('day', now()) - (g%400 - 30) * interval '1 day' + (8 + g%10) * interval '1 hour' AS ts
		       FROM generate_series(1,80000) g) x
		 JOIN (SELECT id, row_number() OVER (ORDER BY id) rn FROM clients WHERE tenant_id=$1) c ON c.rn=1+(x.g::bigint*7919)%400
		 JOIN (SELECT id, row_number() OVER (ORDER BY id) rn FROM employees WHERE tenant_id=$1) e ON e.rn=1+(x.g::bigint*104729)%61`,
		`INSERT INTO trips (tenant_id, employee_id, trip_date, from_label, to_label, distance_km, amount_cents)
		 SELECT $1, e.id, (CURRENT_DATE - (x.g%400 - 30)), 'Büro', 'Kunde', 4.2, 126
		 FROM generate_series(1,50000) x(g)
		 JOIN (SELECT id, row_number() OVER (ORDER BY id) rn FROM employees WHERE tenant_id=$1) e ON e.rn=1+(x.g::bigint*31)%61`,
		`INSERT INTO invoices (tenant_id, number, client_id, payer_id, period_start, period_end, status, subtotal_cents, total_cents, issued_at)
		 SELECT $1, 'PERF-'||x.g, c.id, $2, (date_trunc('month', now()) - (x.g%24) * interval '1 month')::date,
		        (date_trunc('month', now()) - (x.g%24) * interval '1 month' + interval '1 month - 1 day')::date,
		        (ARRAY['draft','issued','issued','paid'])[1+x.g%4], 30000, 30000, now()
		 FROM generate_series(1,6000) x(g)
		 JOIN (SELECT id, row_number() OVER (ORDER BY id) rn FROM clients WHERE tenant_id=$1) c ON c.rn=1+(x.g::bigint*17)%400`,
		`INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status)
		 SELECT $1, e.id, (ARRAY['vacation','sick','other'])[1+x.g%3], CURRENT_DATE - (x.g%400 - 30), CURRENT_DATE - (x.g%400 - 30) + 2, 3,
		        (ARRAY['requested','approved','approved','rejected'])[1+x.g%4]
		 FROM generate_series(1,3000) x(g)
		 JOIN (SELECT id, row_number() OVER (ORDER BY id) rn FROM employees WHERE tenant_id=$1) e ON e.rn=1+(x.g::bigint*37)%61`,
	}
	statements = append(statements,
		`INSERT INTO chat_rooms (tenant_id, name, kind) SELECT $1, 'Perf '||g, 'alle' FROM generate_series(1,19) g`,
		// 60k messages, a fifth of them replies, some naming the office login.
		`INSERT INTO chat_messages (id, tenant_id, room_id, author_id, body)
		 SELECT md5('perf'||$1||x.g)::uuid, $1, r.id, u.id, 'Perf '||x.g
		 FROM generate_series(1,48000) x(g)
		 JOIN (SELECT id, row_number() OVER (ORDER BY id) - 1 AS rn FROM chat_rooms WHERE tenant_id=$1) r ON r.rn=x.g%20
		 JOIN (SELECT id, row_number() OVER (ORDER BY id) - 1 AS rn FROM users WHERE tenant_id=$1 AND client_id IS NULL) u
		   ON u.rn=(x.g/7)%4
		 ORDER BY x.g`,
		`UPDATE chat_messages SET mentions=ARRAY[(SELECT id FROM users WHERE tenant_id=$1 AND email LIKE 'office@%')], mention_at='{0}'
		 WHERE tenant_id=$1 AND seq%40=0`,
		`INSERT INTO chat_messages (tenant_id, room_id, author_id, parent_id, body)
		 SELECT $1, m.room_id, (SELECT id FROM users WHERE tenant_id=$1 AND email LIKE 'pdl@%'), m.id, 'Antwort'
		 FROM chat_messages m WHERE m.tenant_id=$1 AND m.seq%4=0`)
	// The simple protocol rejects unused arguments, so the fixture ids are
	// substituted into the statements.
	ids := strings.NewReplacer("$1", "'"+fx.ID+"'", "$2", "'"+fx.PayerID+"'", "$3", "'"+fx.ServiceID+"'")
	for _, q := range statements {
		e.exec(t, ids.Replace(q))
	}
	for _, table := range []string{"employees", "clients", "assignments", "visits", "trips", "invoices", "absences", "chat_messages"} {
		e.exec(t, "ANALYZE "+table)
	}
}
