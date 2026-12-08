package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/config"
)

type pubClient struct {
	t       *testing.T
	handler http.Handler
}

func (c pubClient) do(method, path, token, body string, wantStatus int) map[string]any {
	c.t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	c.handler.ServeHTTP(rec, req)
	if rec.Code != wantStatus {
		c.t.Fatalf("%s %s: status %d, want %d: %s", method, path, rec.Code, wantStatus, rec.Body.String())
	}
	out := map[string]any{}
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			c.t.Fatalf("%s %s: %v", method, path, err)
		}
	}
	return out
}

func (c pubClient) login(email string) string {
	c.t.Helper()
	return c.do("POST", "/api/v1/auth/login", "", `{"email":"`+email+`","password":"demo1234"}`, 200)["token"].(string)
}

func (c pubClient) visitsOf(token, query string) []map[string]any {
	c.t.Helper()
	items := c.do("GET", "/api/v1/visits?"+query, token, "", 200)["items"].([]any)
	out := make([]map[string]any, 0, len(items))
	for _, it := range items {
		out = append(out, it.(map[string]any))
	}
	return out
}

func pubFind(items []map[string]any, id string) map[string]any {
	for _, it := range items {
		if it["id"] == id {
			return it
		}
	}
	return nil
}

func TestPublishAndSubstituteIntegration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	api := pubClient{t, New(config.Config{JWTSecret: "test-secret-32-bytes-long-enough", TokenTTLHours: 1}, pool).Handler()}

	office := api.login("demo@matthias.de")
	field := api.login("feld@matthias.de")
	fieldEmp := api.do("GET", "/api/v1/me", field, "", 200)["employeeId"].(string)
	tenantID := api.do("GET", "/api/v1/me", office, "", 200)["tenantId"].(string)

	inTenant := func(fn func(tx pgx.Tx)) {
		tx, err := pool.Begin(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		_, _ = tx.Exec(context.Background(), `SELECT set_config('app.tenant_id', $1, true)`, tenantID)
		fn(tx)
		if err := tx.Commit(context.Background()); err != nil {
			t.Fatal(err)
		}
	}

	// The slots sit on tomorrow so that moving one is never into the past,
	// whatever time of day the test runs. They sit at midday so that the API's
	// business-day filter and the machine's local day agree in every time zone. list_today_visits only reports the
	// database's current date, and the generator never plans a slot that has
	// already started, so the draft/publish checks on that tool plant a visit
	// for today directly instead of going through an assignment.
	now := time.Now()
	day := now.AddDate(0, 0, 1)
	dayStr := day.Format("2006-01-02")
	weekStart := mondayOf(day).Format("2006-01-02")
	weekdayOf := func(t time.Time) int {
		if t.Weekday() == 0 {
			return 7
		}
		return int(t.Weekday())
	}
	weekday := weekdayOf(day)
	weekStarts := []string{weekStart}
	var dbToday time.Time
	inTenant(func(tx pgx.Tx) {
		if err := tx.QueryRow(context.Background(), `SELECT CURRENT_DATE`).Scan(&dbToday); err != nil {
			t.Fatal(err)
		}
	})
	if todayWeek := mondayOf(dbToday).Format("2006-01-02"); todayWeek != weekStart {
		weekStarts = append(weekStarts, todayWeek)
	}
	publishWeeks := func() (published, republished float64) {
		for _, w := range weekStarts {
			out := api.do("POST", "/api/v1/schedule/publish", office, `{"weekStart":"`+w+`"}`, 200)
			published += out["published"].(float64)
			republished += out["republished"].(float64)
		}
		return published, republished
	}

	clientID := api.do("GET", "/api/v1/clients", office, "", 200)["items"].([]any)[0].(map[string]any)["id"].(string)
	serviceID := api.do("GET", "/api/v1/service-types", office, "", 200)["items"].([]any)[0].(map[string]any)["id"].(string)
	createAssignmentOn := func(on time.Time, employeeID, start, end string) string {
		body, _ := json.Marshal(map[string]any{
			"clientId": clientID, "employeeId": employeeID, "serviceTypeId": serviceID, "weekday": weekdayOf(on),
			"startTime": start, "endTime": end, "validFrom": on.Format("2006-01-02"), "active": true,
		})
		id := api.do("POST", "/api/v1/assignments", office, string(body), 201)["id"].(string)
		t.Cleanup(func() { api.do("DELETE", "/api/v1/assignments/"+id, office, "", 204) })
		return id
	}
	createAssignment := func(employeeID, start, end string) string {
		return createAssignmentOn(day, employeeID, start, end)
	}
	assignmentID := createAssignment(fieldEmp, "13:10", "13:50")
	inTenant(func(tx pgx.Tx) {
		var todayVisitID string
		if err := tx.QueryRow(context.Background(), `
			INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end)
			VALUES ($1,$2,$3,$4, CURRENT_DATE + time '00:05', CURRENT_DATE + time '00:10') RETURNING id::text`,
			tenantID, clientID, fieldEmp, serviceID).Scan(&todayVisitID); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			inTenant(func(tx pgx.Tx) {
				_, _ = tx.Exec(context.Background(), `DELETE FROM visits WHERE id=$1`, todayVisitID)
			})
		})
	})

	findVisit := func(token string) map[string]any {
		for _, v := range api.visitsOf(token, "date="+dayStr+"&limit=2000") {
			if v["clientId"] == clientID && pubStartsAt(v, "13:10") {
				return v
			}
		}
		return nil
	}
	visit := findVisit(office)
	if visit == nil {
		t.Fatal("office does not see the new visit")
	}
	visitID := visit["id"].(string)
	if visit["publishState"] != "draft" {
		t.Fatalf("new visit state: %v", visit["publishState"])
	}

	todayTools := func() string {
		out := api.do("POST", "/mcp", field, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_today_visits"}}`, 200)
		return out["result"].(map[string]any)["content"].([]any)[0].(map[string]any)["text"].(string)
	}

	t.Run("field sees no drafts", func(t *testing.T) {
		if pubFind(api.visitsOf(field, "date="+dayStr), visitID) != nil {
			t.Fatal("field sees draft in list")
		}
		api.do("GET", "/api/v1/visits/"+visitID, field, "", 404)
		api.do("POST", "/api/v1/visits/"+visitID+"/checkin", field, "{}", 404)
		if strings.Contains(todayTools(), `"00:05"`) {
			t.Fatal("list_today_visits exposes draft")
		}
	})

	t.Run("publish needs a planning role", func(t *testing.T) {
		api.do("POST", "/api/v1/schedule/publish", field, `{"weekStart":"`+weekStart+`"}`, 403)
		api.do("POST", "/api/v1/schedule/publish", office, `{"weekStart":"nope"}`, 400)
	})

	t.Run("publish makes the visit visible", func(t *testing.T) {
		if published, republished := publishWeeks(); published < 1 || republished != 0 {
			t.Fatalf("counts: published %v, republished %v", published, republished)
		}
		if got := pubFind(api.visitsOf(field, "date="+dayStr), visitID); got == nil || got["publishState"] != "published" {
			t.Fatalf("field list after publish: %v", got)
		}
		api.do("GET", "/api/v1/visits/"+visitID, field, "", 200)
		if !strings.Contains(todayTools(), `"00:05"`) {
			t.Fatal("list_today_visits hides published visit")
		}
		if published, republished := publishWeeks(); published != 0 || republished != 0 {
			t.Fatalf("second publish must be a no-op: published %v, republished %v", published, republished)
		}
	})

	// Story: feldapp: Geänderter Einsatz
	t.Run("editing a published assignment marks the visit changed", func(t *testing.T) {
		body := `{"clientId":"` + clientID + `","employeeId":"` + fieldEmp + `","serviceTypeId":"` + serviceID + `","weekday":` +
			itoa(weekday) + `,"startTime":"13:15","endTime":"13:50","validFrom":"` + dayStr + `","active":true}`
		api.do("PUT", "/api/v1/assignments/"+assignmentID, office, body, 200)
		var moved map[string]any
		for _, v := range api.visitsOf(field, "date="+dayStr) {
			if v["clientId"] == clientID && pubStartsAt(v, "13:15") {
				moved = v
			}
		}
		if moved == nil || moved["publishState"] != "changed" {
			t.Fatalf("field view of moved visit: %v", moved)
		}
		visitID = moved["id"].(string)
		if _, republished := publishWeeks(); republished != 1 {
			t.Fatalf("republish count: %v", republished)
		}
	})

	employees := api.do("GET", "/api/v1/employees", office, "", 200)["items"].([]any)
	hasAbsence := map[string]bool{}
	for _, a := range api.do("GET", "/api/v1/absences", office, "", 200)["items"].([]any) {
		if m := a.(map[string]any); m["status"] != "rejected" {
			hasAbsence[m["employeeId"].(string)] = true
		}
	}
	var free []string
	for _, e := range employees {
		m := e.(map[string]any)
		id := m["id"].(string)
		if id != fieldEmp && m["active"] == true && !hasAbsence[id] {
			free = append(free, id)
		}
	}
	if len(free) < 4 {
		t.Fatalf("seed has too few free employees (%d)", len(free))
	}
	// The seed only covers its own day with absences, so the test brings its
	// own for the slot day, inserted directly because a weekend has no working
	// days for the absence API.
	teamlead := api.login("team@matthias.de")
	leadTeam := api.do("GET", "/api/v1/me", teamlead, "", 200)["team"].(string)
	teamOf := map[string]string{}
	for _, e := range employees {
		m := e.(map[string]any)
		teamOf[m["id"].(string)], _ = m["team"].(string)
	}
	absentOnDay := map[string]bool{}
	for _, id := range free[3:] {
		if teamOf[id] != leadTeam {
			absentOnDay[id] = true
			hasAbsence[id] = true
		}
	}
	if len(absentOnDay) == 0 {
		t.Fatal("seed has no free employee outside the team lead's team to mark absent")
	}
	var absenceIDs []string
	inTenant(func(tx pgx.Tx) {
		for id := range absentOnDay {
			var absenceID string
			if err := tx.QueryRow(context.Background(), `
				INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status, note, decided_at)
				VALUES ($1,$2,'sick',$3,$3,1,'approved','publish test',now()) RETURNING id::text`,
				tenantID, id, dayStr).Scan(&absenceID); err != nil {
				t.Fatal(err)
			}
			absenceIDs = append(absenceIDs, absenceID)
		}
	})
	t.Cleanup(func() {
		tx, _ := pool.Begin(context.Background())
		_, _ = tx.Exec(context.Background(), `SELECT set_config('app.tenant_id', $1, true)`, tenantID)
		_, _ = tx.Exec(context.Background(), `DELETE FROM absences WHERE id = ANY($1::uuid[])`, absenceIDs)
		_ = tx.Commit(context.Background())
	})
	substitute := func(token, employeeID string, status int) map[string]any {
		return api.do("POST", "/api/v1/visits/"+visitID+"/substitute", token, `{"employeeId":"`+employeeID+`"}`, status)
	}

	// Story: dienstplanung: Vertretung mit hartem Konflikt
	t.Run("substitution refuses hard conflicts", func(t *testing.T) {
		substitute(field, free[0], 403)
		substitute(office, "00000000-0000-0000-0000-000000000000", 404)
		substitute(office, fieldEmp, 400)
		for id := range absentOnDay {
			out := substitute(office, id, 409)
			if !strings.Contains(out["error"].(string), "abwesend") {
				t.Fatalf("absence conflict: %v", out)
			}
			break
		}
		createAssignment(free[0], "13:00", "13:30")
		out := substitute(office, free[0], 409)
		if !strings.Contains(out["error"].(string), "überschneidet") {
			t.Fatalf("overlap conflict: %v", out)
		}
	})

	t.Run("team leads cannot substitute with employees of other teams", func(t *testing.T) {
		var own, foreignAbsent string
		for _, e := range employees {
			m := e.(map[string]any)
			id := m["id"].(string)
			switch {
			case m["team"] == leadTeam && own == "" && !hasAbsence[id] && id != fieldEmp && id != free[0]:
				own = id
			case m["team"] != leadTeam && absentOnDay[id] && foreignAbsent == "":
				foreignAbsent = id
			}
		}
		if own == "" || foreignAbsent == "" {
			t.Fatalf("seed has no own-team employee (%q) or absent foreign employee (%q)", own, foreignAbsent)
		}
		ownAssignment := createAssignment(own, "13:20", "13:40")
		_ = ownAssignment
		var ownVisit string
		for _, v := range api.visitsOf(office, "date="+dayStr+"&limit=2000") {
			if v["employeeId"] == own && pubStartsAt(v, "13:20") {
				ownVisit = v["id"].(string)
			}
		}
		out := api.do("POST", "/api/v1/visits/"+ownVisit+"/substitute", teamlead, `{"employeeId":"`+foreignAbsent+`"}`, 403)
		for _, word := range []string{"Krankheit", "Urlaub", "Abwesenheit", "abwesend"} {
			if strings.Contains(out["error"].(string), word) {
				t.Fatalf("absence detail leaked to team lead: %v", out)
			}
		}
	})

	// Story: dienstplanung: Vertretung übernehmen
	// Story: feldapp: Geänderter Einsatz
	t.Run("substitution reassigns and keeps history", func(t *testing.T) {
		out := substitute(office, free[1], 200)
		got := out["visit"].(map[string]any)
		if got["employeeId"] != free[1] || got["originalEmployeeId"] != fieldEmp || got["publishState"] != "changed" {
			t.Fatalf("substituted visit: %v", got)
		}
		if w := out["warnings"].([]any); len(w) != 0 {
			t.Fatalf("unexpected warnings: %v", w)
		}
		if pubFind(api.visitsOf(field, "date="+dayStr), visitID) != nil {
			t.Fatal("original employee still sees the visit")
		}
		week := api.do("GET", "/api/v1/schedule?weekStart="+weekStart, office, "", 200)["assignments"].([]any)
		var slot map[string]any
		for _, a := range week {
			if a.(map[string]any)["id"] == assignmentID {
				slot = a.(map[string]any)
			}
		}
		if slot == nil || slot["employeeId"] != free[1] || slot["visitId"] != visitID || slot["publishState"] != "changed" || slot["originalEmployeeId"] != fieldEmp {
			t.Fatalf("schedule slot after substitution: %v", slot)
		}
	})

	// Story: dienstplanung: Vertretung mit weichem Konflikt
	t.Run("soft conflicts return warnings", func(t *testing.T) {
		tx, err := pool.Begin(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		_, _ = tx.Exec(context.Background(), `SELECT set_config('app.tenant_id', $1, true)`, tenantID)
		var before string
		if err := tx.QueryRow(context.Background(), `SELECT qualifications::text FROM employees WHERE id=$1`, free[2]).Scan(&before); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(context.Background(), `UPDATE employees SET qualifications='[]' WHERE id=$1`, free[2]); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(context.Background()); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			tx, _ := pool.Begin(context.Background())
			_, _ = tx.Exec(context.Background(), `SELECT set_config('app.tenant_id', $1, true)`, tenantID)
			_, _ = tx.Exec(context.Background(), `UPDATE employees SET qualifications=$2::jsonb WHERE id=$1`, free[2], before)
			_ = tx.Commit(context.Background())
		})
		out := substitute(office, free[2], 200)
		warnings := out["warnings"].([]any)
		if len(warnings) == 0 || !strings.Contains(warnings[0].(string), "Qualifikation") {
			t.Fatalf("warnings: %v", warnings)
		}
		if got := out["visit"].(map[string]any); got["employeeId"] != free[2] || got["originalEmployeeId"] != fieldEmp {
			t.Fatalf("visit after soft conflict: %v", got)
		}
	})

	t.Run("substituting back clears the history", func(t *testing.T) {
		got := substitute(office, fieldEmp, 200)["visit"].(map[string]any)
		if got["employeeId"] != fieldEmp || got["originalEmployeeId"] != nil {
			t.Fatalf("visit after revert: %v", got)
		}
	})
}

func pubStartsAt(v map[string]any, hhmm string) bool {
	ts, err := time.Parse(time.RFC3339, v["plannedStart"].(string))
	return err == nil && ts.In(time.Local).Format("15:04") == hhmm
}
