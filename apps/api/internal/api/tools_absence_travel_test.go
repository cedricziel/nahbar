package api

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// trail lists the audit entries of one entity kind in the tenant without the
// IDs, so a REST action in one tenant and a tool call in another compare equal.
func (e *itEnv) trail(t *testing.T, tenantID, entity string) string {
	t.Helper()
	rows, err := e.owner.Query(t.Context(), `SELECT action || ' ' || COALESCE(before::text,'') || ' ' || COALESCE(after::text,'')
		FROM audit_log WHERE tenant_id=$1 AND entity=$2 ORDER BY created_at, id`, tenantID, entity)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		out = append(out, regexp.MustCompile(`"employeeId": "[0-9a-f-]+",? ?`).ReplaceAllString(line, ""))
	}
	return strings.Join(out, "\n")
}

func (e *itEnv) absenceRow(t *testing.T, id string) string {
	t.Helper()
	return e.scalar(t, `SELECT status || '|' || note || '|' || (decided_by IS NOT NULL)::text || '|' || (cancelled_at IS NOT NULL)::text
		FROM absences WHERE id=$1`, id)
}

func (e *itEnv) statementRow(t *testing.T, id string) string {
	t.Helper()
	return e.scalar(t, `SELECT status || '|' || note || '|' || total_km::text || '|' || total_cents::text || '|' || (submitted_at IS NOT NULL)::text
		FROM travel_statements WHERE id=$1`, id)
}

func (e *itEnv) addAbsence(t *testing.T, tenantID, employeeID, status string, from, to string, days int) string {
	t.Helper()
	return e.scalar(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status)
		VALUES ($1,$2,'vacation',$3,$4,$5,$6) RETURNING id::text`, tenantID, employeeID, from, to, days, status)
}

func (e *itEnv) addStatement(t *testing.T, tenantID, employeeID, status string) string {
	t.Helper()
	id := e.scalar(t, `INSERT INTO travel_statements (tenant_id, employee_id, period_start, period_end, total_cents, status)
		VALUES ($1,$2,'2030-04-01','2030-04-30',1,$3) RETURNING id::text`, tenantID, employeeID, status)
	e.exec(t, `INSERT INTO trips (tenant_id, employee_id, trip_date, distance_km, amount_cents, status, statement_id)
		VALUES ($1,$2,'2030-04-10',12,360,'complete',$3)`, tenantID, employeeID, id)
	return id
}

// Story: mcp-schnittstelle: Antrag über MCP ablehnen
func TestRejectAbsenceToolMatchesTheRESTAction(t *testing.T) {
	e := newEnv(t)
	rest, tool := e.newTeamScopeTenant(t), e.newTeamScopeTenant(t)

	e.expect(t, 200, "POST", "/api/v1/absences/"+rest.absenceA+"/reject", rest.Tokens["office"], map[string]string{"reason": "Urlaubssperre"})
	got := e.mcpJSON(t, tool.Tokens["office"], "reject_absence", map[string]any{"absenceId": tool.absenceA, "reason": "Urlaubssperre"})

	if got["rejected"] != true || got["status"] != "rejected" || got["id"] != tool.absenceA {
		t.Fatalf("result: %v", got)
	}
	if a, b := e.absenceRow(t, rest.absenceA), e.absenceRow(t, tool.absenceA); a != b || !strings.HasPrefix(b, "rejected|Urlaubssperre|true") {
		t.Fatalf("REST %q, tool %q", a, b)
	}
	if a, b := e.trail(t, rest.ID, "absence"), e.trail(t, tool.ID, "absence"); a != b || !strings.Contains(b, "reject") {
		t.Fatalf("audit differs:\nREST %s\ntool %s", a, b)
	}

	t.Run("by name without a reason uses the default text", func(t *testing.T) {
		fx := e.newTeamScopeTenant(t)
		e.mcpJSON(t, fx.Tokens["pdl"], "reject_absence", map[string]any{"employeeName": teamBName})
		if row := e.absenceRow(t, fx.absenceB); row != "rejected|Antrag abgelehnt|true|false" {
			t.Fatalf("absence: %s", row)
		}
		if e.absenceRow(t, fx.absenceA) != "requested||false|false" {
			t.Fatal("another absence changed")
		}
	})
}

// Story: mcp-schnittstelle: Ablehnen im falschen Status
func TestRejectAbsenceToolRefusesWrongStateAndTarget(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	office := fx.Tokens["office"]

	approved := e.addAbsence(t, fx.ID, fx.EmployeeID, "approved", "2030-08-05", "2030-08-05", 1)
	text, isErr := e.mcpTool(t, office, "reject_absence", map[string]any{"absenceId": approved})
	if !isErr || !strings.Contains(text, "Nur beantragte Abwesenheiten") {
		t.Fatalf("rejecting an approved absence: err=%v %s", isErr, text)
	}
	if status := e.scalar(t, `SELECT status FROM absences WHERE id=$1`, approved); status != "approved" {
		t.Fatalf("approved absence is now %s", status)
	}
	if _, isErr := e.mcpTool(t, office, "reject_absence", map[string]any{"absenceId": "00000000-0000-0000-0000-000000000000"}); !isErr {
		t.Fatal("unknown absence ID was accepted")
	}
	if text, isErr := e.mcpTool(t, office, "reject_absence", map[string]any{}); !isErr || !strings.Contains(text, "erforderlich") {
		t.Fatalf("no target: err=%v %s", isErr, text)
	}
	// A repeated call changes nothing.
	e.mcpJSON(t, office, "reject_absence", map[string]any{"absenceId": fx.absenceA})
	before := e.absenceRow(t, fx.absenceA)
	if _, isErr := e.mcpTool(t, office, "reject_absence", map[string]any{"absenceId": fx.absenceA, "reason": "anders"}); !isErr {
		t.Fatal("rejecting twice succeeded")
	}
	if e.absenceRow(t, fx.absenceA) != before {
		t.Fatal("the second rejection changed the absence")
	}
}

func TestAbsenceTravelToolsAreReachableByTheRightRolesOnly(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	for tool, allowed := range map[string][]string{
		"reject_absence":          {"office", "pdl", "teamlead"},
		"reject_travel_statement": {"office", "pdl", "teamlead"},
		"cancel_absence":          {"office", "pdl", "teamlead", "field"},
		"request_absence":         {"office", "pdl", "teamlead", "field"},
		"submit_travel_statement": {"office", "pdl", "teamlead", "field"},
	} {
		for _, role := range []string{"office", "pdl", "teamlead", "field", "client"} {
			want := false
			for _, r := range allowed {
				want = want || r == role
			}
			text, isErr := e.mcpTool(t, fx.Tokens[role], tool, map[string]any{})
			// A tool the role may not use is refused as such; an allowed one fails on its arguments.
			if refused := isErr && strings.Contains(text, "not available with your permissions"); refused == want {
				t.Errorf("%s as %s: allowed=%v but got err=%v %s", tool, role, want, isErr, text)
			}
		}
	}
}

// Story: mcp-schnittstelle: Teamleitung und fremdes Team
func TestRejectToolsStayInsideTheTeamLeadsTeam(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	lead := fx.Tokens["teamlead"]

	for name, args := range map[string]map[string]any{"by id": {"absenceId": fx.absenceB}, "by name": {"employeeName": teamBName}} {
		if text, isErr := e.mcpTool(t, lead, "reject_absence", args); !isErr {
			t.Fatalf("team lead rejected another team's absence %s: %s", name, text)
		}
	}
	for name, args := range map[string]map[string]any{
		"by id": {"statementId": fx.statementB, "reason": "x"}, "by name": {"employeeName": teamBName, "reason": "x"}} {
		if text, isErr := e.mcpTool(t, lead, "reject_travel_statement", args); !isErr {
			t.Fatalf("team lead rejected another team's statement %s: %s", name, text)
		}
	}
	if e.absenceRow(t, fx.absenceB) != "requested||false|false" || e.statementRow(t, fx.statementB) != "submitted||0.0|1500|false" {
		t.Fatalf("Team B changed: %s / %s", e.absenceRow(t, fx.absenceB), e.statementRow(t, fx.statementB))
	}
	e.mcpJSON(t, lead, "reject_absence", map[string]any{"absenceId": fx.absenceA})
	e.mcpJSON(t, lead, "reject_travel_statement", map[string]any{"statementId": fx.statementA, "reason": "Km prüfen"})
	if !strings.HasPrefix(e.absenceRow(t, fx.absenceA), "rejected|") || !strings.HasPrefix(e.statementRow(t, fx.statementA), "rejected|Km prüfen|") {
		t.Fatal("team lead could not reject work of the own team")
	}
}

// Story: mcp-schnittstelle: Ablehnen im falschen Status
func TestRejectTravelStatementToolMatchesTheRESTAction(t *testing.T) {
	e := newEnv(t)
	rest, tool := e.newTeamScopeTenant(t), e.newTeamScopeTenant(t)

	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+rest.statementA+"/reject", rest.Tokens["office"], map[string]string{"reason": "Belege fehlen"})
	got := e.mcpJSON(t, tool.Tokens["office"], "reject_travel_statement", map[string]any{"statementId": tool.statementA, "reason": "Belege fehlen"})

	if got["rejected"] != true || got["status"] != "rejected" || got["note"] != "Belege fehlen" {
		t.Fatalf("result: %v", got)
	}
	if a, b := e.statementRow(t, rest.statementA), e.statementRow(t, tool.statementA); a != b {
		t.Fatalf("REST %q, tool %q", a, b)
	}
	if a, b := e.trail(t, rest.ID, "travel_statement"), e.trail(t, tool.ID, "travel_statement"); a != b || !strings.Contains(b, "reject") {
		t.Fatalf("audit differs:\nREST %s\ntool %s", a, b)
	}

	fx := e.newTeamScopeTenant(t)
	if text, isErr := e.mcpTool(t, fx.Tokens["office"], "reject_travel_statement", map[string]any{"statementId": fx.statementA}); !isErr || !strings.Contains(text, "Grund") {
		t.Fatalf("without a reason: err=%v %s", isErr, text)
	}
	draft := e.addStatement(t, fx.ID, fx.EmployeeID, "draft")
	if text, isErr := e.mcpTool(t, fx.Tokens["office"], "reject_travel_statement", map[string]any{"statementId": draft, "reason": "x"}); !isErr || !strings.Contains(text, "Nur eingereichte") {
		t.Fatalf("rejecting a draft: err=%v %s", isErr, text)
	}
	if status := e.scalar(t, `SELECT status FROM travel_statements WHERE id=$1`, draft); status != "draft" {
		t.Fatalf("draft is now %s", status)
	}
}

func TestSubmitTravelStatementToolMatchesTheRESTAction(t *testing.T) {
	e := newEnv(t)
	rest, tool := e.newTeamScopeTenant(t), e.newTeamScopeTenant(t)
	restStatement := e.addStatement(t, rest.ID, rest.EmployeeID, "draft")
	toolStatement := e.addStatement(t, tool.ID, tool.EmployeeID, "draft")

	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+restStatement+"/submit", rest.Tokens["field"], nil)
	got := e.mcpJSON(t, tool.Tokens["field"], "submit_travel_statement", map[string]any{"month": "2030-04"})

	if got["submitted"] != true || got["id"] != toolStatement || got["status"] != "submitted" || got["totalKm"].(float64) != 12 {
		t.Fatalf("result: %v", got)
	}
	if a, b := e.statementRow(t, restStatement), e.statementRow(t, toolStatement); a != b || !strings.HasPrefix(b, "submitted||12.0|360|true") {
		t.Fatalf("REST %q, tool %q", a, b)
	}
	if a, b := e.trail(t, rest.ID, "travel_statement"), e.trail(t, tool.ID, "travel_statement"); a != b || !strings.Contains(b, "submit") {
		t.Fatalf("audit differs:\nREST %s\ntool %s", a, b)
	}
	// Once submitted, the statement is no longer open for submission.
	if _, isErr := e.mcpTool(t, tool.Tokens["field"], "submit_travel_statement", map[string]any{"statementId": toolStatement}); !isErr {
		t.Fatal("a submitted statement was submitted again")
	}
}

// Story: mcp-schnittstelle: Feldkraft und fremde Datensätze
// Story: mcp-schnittstelle: Teamleitung und fremdes Team
func TestSubmitTravelStatementToolScopes(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	ownDraft := e.addStatement(t, fx.ID, fx.EmployeeID, "draft")
	otherDraft := e.addStatement(t, fx.ID, fx.teamBEmployee, "draft")
	approved := e.addStatement(t, fx.ID, fx.EmployeeID, "approved")

	t.Run("field staff cannot submit another employee's statement", func(t *testing.T) {
		for name, args := range map[string]map[string]any{
			"by id": {"statementId": otherDraft}, "by name": {"employeeName": teamBName}, "by employee id": {"employeeId": fx.teamBEmployee}} {
			if text, isErr := e.mcpTool(t, fx.Tokens["field"], "submit_travel_statement", args); !isErr {
				t.Fatalf("field submitted a foreign statement %s: %s", name, text)
			}
		}
		if status := e.scalar(t, `SELECT status FROM travel_statements WHERE id=$1`, otherDraft); status != "draft" {
			t.Fatalf("foreign statement is %s", status)
		}
	})
	t.Run("a team lead cannot submit for another team", func(t *testing.T) {
		if text, isErr := e.mcpTool(t, fx.Tokens["teamlead"], "submit_travel_statement", map[string]any{"statementId": otherDraft}); !isErr {
			t.Fatalf("team lead submitted for Team B: %s", text)
		}
		e.expect(t, 403, "POST", "/api/v1/travel-statements/"+otherDraft+"/submit", fx.Tokens["teamlead"], nil)
		if status := e.scalar(t, `SELECT status FROM travel_statements WHERE id=$1`, otherDraft); status != "draft" {
			t.Fatalf("foreign statement is %s", status)
		}
	})
	t.Run("an approved statement cannot be submitted", func(t *testing.T) {
		text, isErr := e.mcpTool(t, fx.Tokens["office"], "submit_travel_statement", map[string]any{"statementId": approved})
		if !isErr || !strings.Contains(text, "Nur Entwürfe") {
			t.Fatalf("err=%v %s", isErr, text)
		}
	})
	t.Run("office submits for anyone, field for themselves", func(t *testing.T) {
		e.mcpJSON(t, fx.Tokens["office"], "submit_travel_statement", map[string]any{"statementId": otherDraft})
		e.mcpJSON(t, fx.Tokens["field"], "submit_travel_statement", map[string]any{"statementId": ownDraft})
		for _, id := range []string{otherDraft, ownDraft} {
			if status := e.scalar(t, `SELECT status FROM travel_statements WHERE id=$1`, id); status != "submitted" {
				t.Fatalf("statement %s is %s", id, status)
			}
		}
	})
	t.Run("a target is required", func(t *testing.T) {
		if text, isErr := e.mcpTool(t, fx.Tokens["field"], "submit_travel_statement", map[string]any{}); !isErr || !strings.Contains(text, "erforderlich") {
			t.Fatalf("err=%v %s", isErr, text)
		}
	})
}

func TestCancelAbsenceToolMatchesTheRESTAction(t *testing.T) {
	e := newEnv(t)
	rest, tool := e.newTeamScopeTenant(t), e.newTeamScopeTenant(t)

	e.expect(t, 200, "POST", "/api/v1/absences/"+rest.absenceA+"/cancel", rest.Tokens["field"], nil)
	got := e.mcpJSON(t, tool.Tokens["field"], "cancel_absence", map[string]any{"absenceId": tool.absenceA})

	if got["cancelled"] != true || got["status"] != "cancelled" {
		t.Fatalf("result: %v", got)
	}
	if a, b := e.absenceRow(t, rest.absenceA), e.absenceRow(t, tool.absenceA); a != b || !strings.HasSuffix(b, "|true") {
		t.Fatalf("REST %q, tool %q", a, b)
	}
	if a, b := e.trail(t, rest.ID, "absence"), e.trail(t, tool.ID, "absence"); a != b || !strings.Contains(b, "cancel") {
		t.Fatalf("audit differs:\nREST %s\ntool %s", a, b)
	}
	// Cancelled days count towards the balance again.
	balance := e.expect(t, 200, "GET", "/api/v1/absences/balance", tool.Tokens["field"], nil)
	if balance["pending"].(float64) != 0 {
		t.Fatalf("balance still reserves the cancelled days: %v", balance)
	}
}

// Story: mcp-schnittstelle: Feldkraft und fremde Datensätze
// Story: mcp-schnittstelle: Teamleitung und fremdes Team
func TestCancelAbsenceToolScopesAndStates(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	ownApproved := e.addAbsence(t, fx.ID, fx.EmployeeID, "approved", "2030-09-02", "2030-09-03", 2)
	past := e.addAbsence(t, fx.ID, fx.EmployeeID, "approved", "2020-01-06", "2020-01-07", 2)
	rejected := e.addAbsence(t, fx.ID, fx.EmployeeID, "rejected", "2030-10-07", "2030-10-07", 1)
	cancelled := func(id string) bool { return strings.HasPrefix(e.absenceRow(t, id), "cancelled|") }

	t.Run("field staff reach only their own absences", func(t *testing.T) {
		for name, args := range map[string]map[string]any{
			"by id": {"absenceId": fx.absenceB}, "by name": {"employeeName": teamBName}, "by employee id": {"employeeId": fx.teamBEmployee}} {
			if text, isErr := e.mcpTool(t, fx.Tokens["field"], "cancel_absence", args); !isErr {
				t.Fatalf("field cancelled a foreign absence %s: %s", name, text)
			}
		}
		if cancelled(fx.absenceB) {
			t.Fatal("foreign absence was cancelled")
		}
	})
	t.Run("a team lead cannot cancel another team's absence", func(t *testing.T) {
		if text, isErr := e.mcpTool(t, fx.Tokens["teamlead"], "cancel_absence", map[string]any{"absenceId": fx.absenceB}); !isErr {
			t.Fatalf("team lead cancelled Team B's absence: %s", text)
		}
		if cancelled(fx.absenceB) {
			t.Fatal("foreign absence was cancelled")
		}
	})
	t.Run("rejected and past absences cannot be cancelled", func(t *testing.T) {
		for name, id := range map[string]string{"rejected": rejected, "past": past} {
			if text, isErr := e.mcpTool(t, fx.Tokens["field"], "cancel_absence", map[string]any{"absenceId": id}); !isErr {
				t.Fatalf("%s absence was cancelled: %s", name, text)
			}
			if cancelled(id) {
				t.Fatalf("%s absence changed", name)
			}
		}
	})
	t.Run("a start date picks among several", func(t *testing.T) {
		e.mcpJSON(t, fx.Tokens["field"], "cancel_absence", map[string]any{"startDate": "2030-09-02"})
		if !cancelled(ownApproved) {
			t.Fatal("approved absence was not cancelled")
		}
		if text, isErr := e.mcpTool(t, fx.Tokens["field"], "cancel_absence", map[string]any{"startDate": "02.09.2030"}); !isErr || !strings.Contains(text, "YYYY-MM-DD") {
			t.Fatalf("bad date: err=%v %s", isErr, text)
		}
	})
	t.Run("a target is required", func(t *testing.T) {
		if text, isErr := e.mcpTool(t, fx.Tokens["field"], "cancel_absence", map[string]any{}); !isErr || !strings.Contains(text, "erforderlich") {
			t.Fatalf("err=%v %s", isErr, text)
		}
	})
	t.Run("office cancels any absence and a repeat changes nothing", func(t *testing.T) {
		e.mcpJSON(t, fx.Tokens["office"], "cancel_absence", map[string]any{"absenceId": fx.absenceB})
		if !cancelled(fx.absenceB) {
			t.Fatal("office could not cancel")
		}
		if _, isErr := e.mcpTool(t, fx.Tokens["office"], "cancel_absence", map[string]any{"absenceId": fx.absenceB}); !isErr {
			t.Fatal("cancelling twice succeeded")
		}
	})
}

func TestRequestAbsenceToolMatchesTheRESTAction(t *testing.T) {
	e := newEnv(t)
	rest, tool := e.newTeamScopeTenant(t), e.newTeamScopeTenant(t)
	body := map[string]any{"type": "vacation", "startDate": "2030-07-01", "endDate": "2030-07-03", "note": "Sommer"}

	created := e.expect(t, 201, "POST", "/api/v1/absences", rest.Tokens["field"], body)
	got := e.mcpJSON(t, tool.Tokens["field"], "request_absence", map[string]any{"type": "vacation", "from": "2030-07-01", "to": "2030-07-03", "note": "Sommer"})

	if got["created"] != true || got["status"] != "requested" || got["days"].(float64) != 3 || got["employeeId"] != tool.EmployeeID {
		t.Fatalf("result: %v", got)
	}
	row := func(fx teamScopeFx) string {
		return e.scalar(t, `SELECT type || '|' || status || '|' || note || '|' || days::text || '|' || start_date::text || '|' || end_date::text
			FROM absences WHERE tenant_id=$1 AND employee_id=$2 AND start_date='2030-07-01'`, fx.ID, fx.EmployeeID)
	}
	if a, b := row(rest), row(tool); a != b || created["status"] != "requested" {
		t.Fatalf("REST %q, tool %q", a, b)
	}
	if a, b := e.trail(t, rest.ID, "absence"), e.trail(t, tool.ID, "absence"); a != b || !strings.Contains(b, "create") {
		t.Fatalf("audit differs:\nREST %s\ntool %s", a, b)
	}
}

// Story: mcp-schnittstelle: Feldkraft beantragt Urlaub
func TestRequestAbsenceToolAppliesTheRESTRules(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	field, office, lead := fx.Tokens["field"], fx.Tokens["office"], fx.Tokens["teamlead"]
	request := func(token string, args map[string]any) (string, bool) {
		return e.mcpTool(t, token, "request_absence", merge(map[string]any{"type": "vacation", "from": "2030-11-04", "to": "2030-11-05"}, args))
	}
	count := func(employee string) string {
		return e.scalar(t, `SELECT count(*)::text FROM absences WHERE employee_id=$1 AND start_date >= '2030-11-01'`, employee)
	}

	t.Run("field staff file for themselves, whatever employee they name", func(t *testing.T) {
		got := e.mcpJSON(t, field, "request_absence", map[string]any{"type": "vacation", "from": "2030-11-04", "to": "2030-11-05", "employeeId": fx.teamBEmployee, "employeeName": teamBName})
		if got["employeeId"] != fx.EmployeeID || count(fx.teamBEmployee) != "0" {
			t.Fatalf("field filed for someone else: %v", got)
		}
	})
	t.Run("an overlap is refused", func(t *testing.T) {
		if text, isErr := request(field, nil); !isErr || !strings.Contains(text, "bereits eine Abwesenheit") {
			t.Fatalf("overlap: err=%v %s", isErr, text)
		}
		if count(fx.EmployeeID) != "1" {
			t.Fatalf("%s absences", count(fx.EmployeeID))
		}
	})
	t.Run("not enough vacation days left", func(t *testing.T) {
		e.exec(t, `UPDATE employees SET vacation_days=1, vacation_carryover=0 WHERE id=$1`, fx.teamBEmployee)
		text, isErr := request(office, map[string]any{"employeeName": teamBName, "to": "2030-11-08"})
		if !isErr || !strings.Contains(text, "Nicht genug Resturlaub") || count(fx.teamBEmployee) != "0" {
			t.Fatalf("err=%v %s", isErr, text)
		}
	})
	t.Run("invalid input is refused", func(t *testing.T) {
		for name, args := range map[string]map[string]any{
			"type":             {"type": "holiday"},
			"date format":      {"from": "04.11.2030"},
			"end before start": {"from": "2030-12-05", "to": "2030-12-02"},
			"over new year":    {"from": "2030-12-30", "to": "2031-01-03"},
			"weekend only":     {"from": "2030-12-07", "to": "2030-12-08"},
			"unknown employee": {"employeeName": "Niemand Unbekannt"},
		} {
			if text, isErr := request(office, args); !isErr {
				t.Errorf("%s accepted: %s", name, text)
			}
		}
	})
	t.Run("sick notes and office entries count at once", func(t *testing.T) {
		got := e.mcpJSON(t, field, "request_absence", map[string]any{"type": "sick", "from": "2030-12-09", "to": "2030-12-09"})
		if got["status"] != "approved" {
			t.Fatalf("sick note: %v", got)
		}
		got = e.mcpJSON(t, office, "request_absence", map[string]any{"type": "other", "from": "2030-12-10", "to": "2030-12-10", "employeeId": fx.EmployeeID})
		if got["status"] != "approved" {
			t.Fatalf("other by office: %v", got)
		}
	})
	t.Run("a team lead files only for the own team", func(t *testing.T) {
		if text, isErr := request(lead, map[string]any{"employeeName": teamBName, "from": "2031-02-03", "to": "2031-02-03"}); !isErr {
			t.Fatalf("team lead filed for Team B: %s", text)
		}
		got := e.mcpJSON(t, lead, "request_absence", map[string]any{"type": "other", "from": "2031-02-03", "to": "2031-02-03", "employeeId": fx.EmployeeID})
		if got["employeeId"] != fx.EmployeeID {
			t.Fatalf("result: %v", got)
		}
	})
	t.Run("an ambiguous name lists the candidates", func(t *testing.T) {
		other := e.addEmployee(t, fx.ID, "Team A")
		text, isErr := request(office, map[string]any{"employeeName": "Erika", "from": "2031-03-03", "to": "2031-03-03"})
		if !isErr || !strings.Contains(text, other) || !strings.Contains(text, fx.EmployeeID) {
			t.Fatalf("err=%v %s", isErr, text)
		}
	})
}

func TestAbsenceTravelToolsNeedConfirmationInLLMMode(t *testing.T) {
	e := newEnv(t)
	fx := e.newTeamScopeTenant(t)
	draft := e.addStatement(t, fx.ID, fx.EmployeeID, "draft")
	cases := []struct {
		name, role, tool, args string
		changed                func() bool
	}{
		{"reject_absence", "office", "reject_absence", fmt.Sprintf(`{"absenceId":%q,"reason":"Sperre"}`, fx.absenceA),
			func() bool { return strings.HasPrefix(e.absenceRow(t, fx.absenceA), "rejected|Sperre") }},
		{"cancel_absence", "office", "cancel_absence", fmt.Sprintf(`{"absenceId":%q}`, fx.absenceB),
			func() bool { return strings.HasPrefix(e.absenceRow(t, fx.absenceB), "cancelled") }},
		{"request_absence", "field", "request_absence", `{"type":"vacation","from":"2031-05-05","to":"2031-05-06"}`,
			func() bool {
				return e.scalar(t, `SELECT count(*)::text FROM absences WHERE employee_id=$1 AND start_date='2031-05-05'`, fx.EmployeeID) == "1"
			}},
		{"reject_travel_statement", "office", "reject_travel_statement", fmt.Sprintf(`{"statementId":%q,"reason":"Belege"}`, fx.statementA),
			func() bool { return strings.HasPrefix(e.statementRow(t, fx.statementA), "rejected|Belege") }},
		{"submit_travel_statement", "field", "submit_travel_statement", fmt.Sprintf(`{"statementId":%q}`, draft),
			func() bool { return strings.HasPrefix(e.statementRow(t, draft), "submitted") }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			token := fx.Tokens[c.role]
			fake := newFakeLLM(t, toolCallReply([2]string{c.tool, c.args}), textReply("Bitte bestätigen."))
			call := e.withLLM(fake)
			code, out := call(t, "POST", "/api/v1/assistant/chat", token, map[string]string{"message": "Mach das"})
			pending, _ := out["pendingActions"].([]any)
			if code != 200 || len(pending) != 1 || pending[0].(map[string]any)["tool"] != c.tool {
				t.Fatalf("chat: %d %v", code, out)
			}
			if c.changed() {
				t.Fatal("the write ran before the user confirmed")
			}
			code, res := call(t, "POST", "/api/v1/assistant/confirm", token, map[string]string{"id": pending[0].(map[string]any)["id"].(string)})
			if code != 200 || res["toolCall"].(map[string]any)["error"] != nil {
				t.Fatalf("confirm: %d %v", code, res)
			}
			if !c.changed() {
				t.Fatalf("confirming did not run the action: %v", res)
			}
		})
	}
}

func TestAbsenceTravelToolsAreMarkedForClients(t *testing.T) {
	want := map[string]bool{"reject_absence": true, "cancel_absence": true, "request_absence": false, "reject_travel_statement": true, "submit_travel_statement": true}
	found := 0
	for _, tool := range allTools() {
		idempotent, ok := want[tool.Name]
		if !ok {
			continue
		}
		found++
		if !tool.Write || tool.Idempotent != idempotent {
			t.Errorf("%s: Write=%v Idempotent=%v, want write and idempotent=%v", tool.Name, tool.Write, tool.Idempotent, idempotent)
		}
	}
	if found != len(want) {
		t.Fatalf("found %d of %d tools", found, len(want))
	}
}

func TestSummarizeNamesTheResultOfTheAbsenceAndTravelTools(t *testing.T) {
	absence := absenceResult("rejected", Absence{EmployeeName: "Erika Muster", StartDate: "2030-06-10", EndDate: "2030-06-10", Days: 1, Status: "rejected"})
	statement := statementResult("rejected", TravelStatement{EmployeeName: "Erika Muster", PeriodStart: "2030-04-01", PeriodEnd: "2030-04-30", TotalCents: 360})
	for tool, result := range map[string]map[string]any{
		"reject_absence": absence, "cancel_absence": absence, "request_absence": absence,
		"reject_travel_statement": statement, "submit_travel_statement": statement,
	} {
		if got := summarize(tool, result); !strings.Contains(got, "Erika Muster") {
			t.Errorf("%s: %q does not name the employee", tool, got)
		}
	}
}
