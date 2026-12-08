package api

import (
	"strings"
	"testing"
	"time"
)

func assignmentBody(fx tenantFx, employeeID string, weekday int, start, end string, extra map[string]any) map[string]any {
	body := map[string]any{
		"clientId": fx.ClientID, "employeeId": employeeID, "serviceTypeId": fx.ServiceID, "weekday": weekday,
		"startTime": start, "endTime": end, "validFrom": time.Now().Format("2006-01-02"), "active": true,
	}
	for k, v := range extra {
		body[k] = v
	}
	return body
}

func stringsOf(t *testing.T, out map[string]any, key string) []string {
	t.Helper()
	raw, _ := out[key].([]any)
	got := make([]string, 0, len(raw))
	for _, r := range raw {
		got = append(got, r.(string))
	}
	return got
}

func anyContains(items []string, sub string) bool {
	for _, it := range items {
		if strings.Contains(it, sub) {
			return true
		}
	}
	return false
}

func TestAssignmentWeeklyHoursWarnings(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	// 20 h contract: two 10 h series fill the week exactly and stay silent.
	mon := e.expect(t, 201, "POST", "/api/v1/assignments", office, assignmentBody(fx, fx.EmployeeID, 1, "08:00", "18:00", nil))
	e.expect(t, 201, "POST", "/api/v1/assignments", office, assignmentBody(fx, fx.EmployeeID, 2, "08:00", "18:00", nil))
	if w := stringsOf(t, mon, "warnings"); len(w) != 0 {
		t.Fatalf("first series warns: %v", w)
	}

	t.Run("update does not count the edited series twice", func(t *testing.T) {
		out := e.expect(t, 200, "PUT", "/api/v1/assignments/"+mon["id"].(string), office,
			assignmentBody(fx, fx.EmployeeID, 1, "08:00", "18:00", nil))
		if w := stringsOf(t, out, "warnings"); len(w) != 0 {
			t.Fatalf("unchanged update warns: %v", w)
		}
	})

	// Story: dienstplanung: Wochenstunden überschritten
	t.Run("slightly above contract is a plain warning", func(t *testing.T) {
		out := e.expect(t, 201, "POST", "/api/v1/assignments", office, assignmentBody(fx, fx.EmployeeID, 3, "08:00", "09:00", nil))
		w := stringsOf(t, out, "warnings")
		if len(w) != 1 || !strings.Contains(w[0], "Wochenstunden überschritten") || !strings.Contains(w[0], "21 h") || !strings.Contains(w[0], "20 h") {
			t.Fatalf("warnings: %v", w)
		}
		if strings.Contains(w[0], "deutlich") {
			t.Fatalf("105 %% must not use the strong wording: %v", w)
		}
	})

	// Story: dienstplanung: Wochenstunden deutlich überschritten
	t.Run("above 120 percent gets a distinct warning but still saves", func(t *testing.T) {
		out := e.expect(t, 201, "POST", "/api/v1/assignments", office, assignmentBody(fx, fx.EmployeeID, 4, "08:00", "12:00", nil))
		w := stringsOf(t, out, "warnings")
		if len(w) != 1 || !strings.Contains(w[0], "deutlich") || !strings.Contains(w[0], "125 %") {
			t.Fatalf("warnings: %v", w)
		}
	})

	t.Run("inactive series ignore the contract", func(t *testing.T) {
		out := e.expect(t, 201, "POST", "/api/v1/assignments", office,
			assignmentBody(fx, fx.EmployeeID, 5, "08:00", "18:00", map[string]any{"active": false}))
		if w := stringsOf(t, out, "warnings"); len(w) != 0 {
			t.Fatalf("inactive series warns: %v", w)
		}
	})
}

func TestAssignmentClientConflicts(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	body := func(extra map[string]any) map[string]any {
		return assignmentBody(fx, fx.EmployeeID, 1, "09:00", "10:00", extra)
	}
	conflict := func(t *testing.T, payload map[string]any, want string) {
		t.Helper()
		out := e.expect(t, 409, "POST", "/api/v1/assignments", office, payload)
		if c := stringsOf(t, out, "conflicts"); !anyContains(c, want) || out["error"] != c[0] {
			t.Fatalf("conflicts %v, want %q (error %v)", c, want, out["error"])
		}
	}

	// Story: dienstplanung: Inaktiver Kunde
	t.Run("inactive client blocks", func(t *testing.T) {
		for _, status := range []string{"paused", "ended"} {
			e.exec(t, `UPDATE clients SET status=$2 WHERE id=$1`, fx.ClientID, status)
			conflict(t, body(nil), "Kunde ist nicht aktiv")
		}
		e.exec(t, `UPDATE clients SET status='active' WHERE id=$1`, fx.ClientID)
	})

	// Story: dienstplanung: Einsatz außerhalb des Kundenzeitraums
	t.Run("series before the client start blocks", func(t *testing.T) {
		e.exec(t, `UPDATE clients SET start_date=CURRENT_DATE + 7 WHERE id=$1`, fx.ClientID)
		conflict(t, body(nil), "vor dem Kundenstart am "+time.Now().AddDate(0, 0, 7).Format("02.01.2006"))
		later := time.Now().AddDate(0, 0, 7).Format("2006-01-02")
		e.expect(t, 201, "POST", "/api/v1/assignments", office, body(map[string]any{"validFrom": later}))
	})

	t.Run("series beyond the client end blocks", func(t *testing.T) {
		e.exec(t, `UPDATE clients SET start_date=CURRENT_DATE - 30, end_date=CURRENT_DATE + 10 WHERE id=$1`, fx.ClientID)
		conflict(t, body(nil), "nach dem Kundenende am "+time.Now().AddDate(0, 0, 10).Format("02.01.2006"))
		inside := time.Now().AddDate(0, 0, 9).Format("2006-01-02")
		conflict(t, body(map[string]any{"validTo": time.Now().AddDate(0, 0, 11).Format("2006-01-02")}), "nach dem Kundenende")
		e.expect(t, 201, "POST", "/api/v1/assignments", office, body(map[string]any{"validTo": inside, "weekday": 3}))
	})

	t.Run("update is checked too", func(t *testing.T) {
		e.exec(t, `UPDATE clients SET end_date=NULL WHERE id=$1`, fx.ClientID)
		id := e.expect(t, 201, "POST", "/api/v1/assignments", office, assignmentBody(fx, fx.EmployeeID, 2, "09:00", "10:00", nil))["id"].(string)
		e.exec(t, `UPDATE clients SET status='paused' WHERE id=$1`, fx.ClientID)
		out := e.expect(t, 409, "PUT", "/api/v1/assignments/"+id, office, assignmentBody(fx, fx.EmployeeID, 2, "09:00", "10:00", nil))
		if !anyContains(stringsOf(t, out, "conflicts"), "Kunde ist nicht aktiv") {
			t.Fatalf("conflicts: %v", out)
		}
	})
}

func TestSubstituteWeeklyHoursWarning(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	// Monday three weeks out keeps the visits clear of "now" and of other tests.
	now := time.Now()
	monday := time.Date(now.Year(), now.Month(), now.Day(), 8, 0, 0, 0, time.Local).AddDate(0, 0, 21)
	for monday.Weekday() != time.Monday {
		monday = monday.AddDate(0, 0, 1)
	}
	addVisit := func(employeeID string, day int, hours int) string {
		start := monday.AddDate(0, 0, day)
		return e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, price_cents)
			VALUES ($1,$2,$3,$4,$5,$5::timestamptz + make_interval(hours => $6),'planned',3000) RETURNING id::text`,
			fx.ID, fx.ClientID, employeeID, fx.ServiceID, start, hours)
	}

	// The substitute (fx.EmployeeID, 20 h contract) already has 20 h that week.
	addVisit(fx.EmployeeID, 0, 10)
	addVisit(fx.EmployeeID, 1, 10)
	other := e.addEmployee(t, fx.ID, "Team A")

	t.Run("substitute above contract is warned", func(t *testing.T) {
		visit := addVisit(other, 2, 1)
		out := e.expect(t, 200, "POST", "/api/v1/visits/"+visit+"/substitute", office, map[string]string{"employeeId": fx.EmployeeID})
		w := stringsOf(t, out, "warnings")
		if len(w) != 1 || !strings.Contains(w[0], "Wochenstunden überschritten") || !strings.Contains(w[0], "21 h") {
			t.Fatalf("warnings: %v", w)
		}
	})

	t.Run("substitute well above contract gets the strong wording", func(t *testing.T) {
		visit := addVisit(other, 3, 5)
		out := e.expect(t, 200, "POST", "/api/v1/visits/"+visit+"/substitute", office, map[string]string{"employeeId": fx.EmployeeID})
		w := stringsOf(t, out, "warnings")
		if len(w) != 1 || !strings.Contains(w[0], "deutlich") {
			t.Fatalf("warnings: %v", w)
		}
	})

	// Story: dienstplanung: Vertretung mit weichem Konflikt
	t.Run("substitute with an open absence request is warned", func(t *testing.T) {
		requested := e.addEmployee(t, fx.ID, "Team A")
		day := monday.AddDate(0, 0, 5)
		e.exec(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status)
			VALUES ($1,$2,'vacation',$3,$3,1,'requested')`, fx.ID, requested, day)
		visit := addVisit(other, 5, 1)
		out := e.expect(t, 200, "POST", "/api/v1/visits/"+visit+"/substitute", office, map[string]string{"employeeId": requested})
		w := stringsOf(t, out, "warnings")
		if len(w) != 1 || !strings.Contains(w[0], "offener Antrag") || !strings.Contains(w[0], day.Format("02.01.2006")) {
			t.Fatalf("warnings: %v", w)
		}
		if got := e.scalar(t, `SELECT employee_id::text FROM visits WHERE id=$1`, visit); got != requested {
			t.Errorf("visit with %s, want the substitute %s", got, requested)
		}
	})

	t.Run("substitute within contract stays silent", func(t *testing.T) {
		fresh := e.addEmployee(t, fx.ID, "Team A")
		visit := addVisit(other, 4, 2)
		out := e.expect(t, 200, "POST", "/api/v1/visits/"+visit+"/substitute", office, map[string]string{"employeeId": fresh})
		if w := stringsOf(t, out, "warnings"); len(w) != 0 {
			t.Fatalf("warnings: %v", w)
		}
	})
}

func TestWeeklyHoursWarning(t *testing.T) {
	week := time.Date(2026, 12, 7, 0, 0, 0, 0, time.Local) // ISO week 50
	cases := []struct {
		name              string
		planned, contract float64
		want              string
	}{
		{"within contract", 20, 20, ""},
		{"no contract hours", 30, 0, ""},
		{"slightly above", 21.5, 20, "Wochenstunden überschritten: 21,5 h geplant bei 20 h Vertrag (KW 50)"},
		{"exactly 120 percent is still plain", 24, 20, "Wochenstunden überschritten: 24 h geplant bei 20 h Vertrag (KW 50)"},
		{"well above", 25, 20, "Wochenstunden deutlich überschritten (125 %): 25 h geplant bei 20 h Vertrag (KW 50)"},
	}
	for _, c := range cases {
		if got := weeklyHoursWarning(c.planned, c.contract, week); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestAssignmentOverlapBlocksCreate(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]

	e.expect(t, 201, "POST", "/api/v1/assignments", office, assignmentBody(fx, fx.EmployeeID, 1, "09:00", "11:00", nil))
	out := e.expect(t, 409, "POST", "/api/v1/assignments", office, assignmentBody(fx, fx.EmployeeID, 1, "10:00", "12:00", nil))
	if !anyContains(stringsOf(t, out, "conflicts"), "überschneidenden Einsatz") {
		t.Fatalf("conflicts: %v", out)
	}
	e.expect(t, 201, "POST", "/api/v1/assignments", office, assignmentBody(fx, fx.EmployeeID, 1, "11:00", "12:00", nil))
}

func TestAssignmentSeriesValidityDecidesWhichVisitsExist(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	today := truncateDay(time.Now())
	weekday := int(today.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	day := func(offset int) string { return today.AddDate(0, 0, offset).Format("2006-01-02") }
	visitDays := func(out map[string]any) []string {
		id := out["id"].(string)
		rows, err := e.owner.Query(t.Context(),
			`SELECT to_char(planned_start,'YYYY-MM-DD') FROM visits WHERE assignment_id=$1 ORDER BY planned_start`, id)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var days []string
		for rows.Next() {
			var d string
			if err := rows.Scan(&d); err != nil {
				t.Fatal(err)
			}
			days = append(days, d)
		}
		return days
	}
	create := func(start, end string, extra map[string]any) []string {
		out := e.expect(t, 201, "POST", "/api/v1/assignments", office, assignmentBody(fx, fx.EmployeeID, weekday, start, end, extra))
		return visitDays(out)
	}

	if got := create("08:00", "09:00", map[string]any{"validFrom": day(0), "validTo": day(14)}); strings.Join(got, ",") != strings.Join([]string{day(0), day(7), day(14)}, ",") {
		t.Errorf("series must end with its validity: %v", got)
	}
	if got := create("10:00", "11:00", map[string]any{"validFrom": day(7), "validTo": day(7)}); strings.Join(got, ",") != day(7) {
		t.Errorf("a single-day validity is a one-off appointment: %v", got)
	}
	if got := create("12:00", "13:00", map[string]any{"validFrom": day(10)}); len(got) == 0 || got[0] != day(14) {
		t.Errorf("no visit may precede validFrom: %v", got)
	}
}
