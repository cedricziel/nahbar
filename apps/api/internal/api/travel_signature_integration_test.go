package api

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/pdf/pdftest"
)

const confirmationSentence = "Ich bestätige, dass ich die aufgeführten Fahrten dienstlich durchgeführt habe."

// signatureFixture is a tenant whose employee has a May 2030 statement in the
// given state; further statements join it through addStatement.
type signatureFixture struct {
	e  *itEnv
	fx tenantFx
}

func newSignatureFixture(t *testing.T) signatureFixture {
	e := newEnv(t)
	return signatureFixture{e: e, fx: e.newTenant(t)}
}

// statement generates the May 2030 statement of the employee and takes it to
// the given status: draft, submitted or approved.
func (s signatureFixture) statement(t *testing.T, employeeID, through string) string {
	t.Helper()
	e, fx := s.e, s.fx
	e.exec(t, `INSERT INTO trips (tenant_id, employee_id, trip_date, from_label, to_label, distance_km,
			distance_source, rate_cents, amount_cents, status)
		VALUES ($1,$2,'2030-05-06','Büro','Karl Kunde',10,'routing',30,300,'complete')`, fx.ID, employeeID)
	id := e.expect(t, 201, "POST", "/api/v1/travel-statements/generate", fx.Tokens["office"],
		map[string]any{"employeeId": employeeID, "month": "2030-05"})["id"].(string)
	if through == "draft" {
		return id
	}
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+id+"/submit", fx.Tokens["office"], nil)
	if through == "submitted" {
		return id
	}
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+id+"/approve", fx.Tokens["teamlead"], nil)
	return id
}

// colleague is a further employee with a login and an approved statement.
type colleague struct{ id, token string }

func (s signatureFixture) statementFor(t *testing.T, through string) colleague {
	t.Helper()
	e, fx := s.e, s.fx
	employee := e.addEmployee(t, fx.ID, "Team A")
	email := employee[:8] + "@" + fx.Slug + ".test"
	e.exec(t, `INSERT INTO users (tenant_id, email, password_hash, name, role, team, employee_id)
		VALUES ($1,$2,$3,'colleague','field','Team A',$4)`, fx.ID, email, e.hash, employee)
	token := e.expect(t, 200, "POST", "/api/v1/auth/login", "",
		map[string]string{"email": email, "password": testPassword})["token"].(string)
	return colleague{id: s.statement(t, employee, through), token: token}
}

func (s signatureFixture) get(t *testing.T, token, id string) map[string]any {
	t.Helper()
	for _, item := range s.e.expect(t, 200, "GET", "/api/v1/travel-statements", token, nil)["items"].([]any) {
		if m := item.(map[string]any); m["id"] == id {
			return m
		}
	}
	t.Fatalf("statement %s is not in the list", id)
	return nil
}

func (s signatureFixture) notices(t *testing.T, token string) []string {
	t.Helper()
	var texts []string
	for _, item := range s.e.expect(t, 200, "GET", "/api/v1/notices", token, nil)["items"].([]any) {
		texts = append(texts, item.(map[string]any)["text"].(string))
	}
	return texts
}

// Story: fahrtkosten-unterschrift: Petra erfährt von der Genehmigung
func TestApprovalTellsTheEmployeeToSign(t *testing.T) {
	s := newSignatureFixture(t)
	e, fx := s.e, s.fx
	id := s.statement(t, fx.EmployeeID, "approved")

	want := "Deine Fahrtkostenabrechnung Mai 2030 ist genehmigt und wartet auf deine Unterschrift."
	if got := s.notices(t, fx.Tokens["field"]); len(got) != 1 || got[0] != want {
		t.Fatalf("notices of the employee = %q, want [%q]", got, want)
	}
	if got := s.notices(t, fx.Tokens["office"]); len(got) != 0 {
		t.Fatalf("the office got notices %q, want none", got)
	}
	item := s.get(t, fx.Tokens["field"], id)
	if item["signatureState"] != "open" {
		t.Fatalf("approved statement: %v, want signatureState open", item)
	}

	// An employee without a login gets no notice and the approval still works.
	other := e.addEmployee(t, fx.ID, "Team A")
	e.exec(t, `INSERT INTO trips (tenant_id, employee_id, trip_date, from_label, to_label, distance_km,
		distance_source, rate_cents, amount_cents, status) VALUES ($1,$2,'2030-05-07','a','b',5,'routing',30,150,'complete')`, fx.ID, other)
	second := e.expect(t, 201, "POST", "/api/v1/travel-statements/generate", fx.Tokens["office"],
		map[string]any{"employeeId": other, "month": "2030-05"})["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+second+"/submit", fx.Tokens["office"], nil)
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+second+"/approve", fx.Tokens["teamlead"], nil)
	if n := e.scalar(t, `SELECT count(*)::text FROM notices WHERE tenant_id=$1`, fx.ID); n != "1" {
		t.Fatalf("%s notices in the tenant, want only the first employee's", n)
	}
}

// Story: fahrtkosten-unterschrift: Eingereichte Abrechnung
func TestOnlyApprovedStatementsAwaitASignature(t *testing.T) {
	s := newSignatureFixture(t)
	fx := s.fx
	id := s.statement(t, fx.EmployeeID, "submitted")
	if got := s.get(t, fx.Tokens["field"], id)["signatureState"]; got != "not_required" {
		t.Fatalf("submitted statement: signatureState %v, want not_required", got)
	}
	if got := s.notices(t, fx.Tokens["field"]); len(got) != 0 {
		t.Fatalf("notices before the approval = %q, want none", got)
	}
	s.e.expect(t, 409, "POST", "/api/v1/travel-statements/"+id+"/sign", fx.Tokens["field"],
		map[string]any{"signature": testSignature})
	if n := s.e.scalar(t, `SELECT count(*)::text FROM travel_statements WHERE tenant_id=$1 AND signed_at IS NOT NULL`, fx.ID); n != "0" {
		t.Fatalf("%s signed statements, want none", n)
	}
}

// Story: fahrtkosten-unterschrift: Petra unterschreibt
// Story: fahrtkosten-unterschrift: Zweite Unterschrift
func TestEmployeeSignsAnApprovedStatement(t *testing.T) {
	s := newSignatureFixture(t)
	e, fx := s.e, s.fx
	id := s.statement(t, fx.EmployeeID, "approved")
	path := "/api/v1/travel-statements/" + id + "/sign"
	field := fx.Tokens["field"]

	e.expect(t, 422, "POST", path, field, map[string]any{"signature": ""})
	e.expect(t, 422, "POST", path, field, map[string]any{})
	e.expect(t, 422, "POST", path, field, map[string]any{"signature": "kein bild"})
	if got := s.get(t, field, id)["signatureState"]; got != "open" {
		t.Fatalf("after refused signatures: signatureState %v, want open", got)
	}

	signed := e.expect(t, 200, "POST", path, field, map[string]any{"signature": testSignature})
	if signed["signatureState"] != "signed" || signed["status"] != "approved" || signed["signedAt"] == nil {
		t.Fatalf("signed statement: %v", signed)
	}
	if !strings.HasPrefix(signed["signedAt"].(string), time.Now().Format("2006-01-02")) {
		t.Fatalf("signedAt = %v, want today", signed["signedAt"])
	}
	body, _ := json.Marshal(s.e.expect(t, 200, "GET", "/api/v1/travel-statements", field, nil))
	if strings.Contains(string(body), "base64") || strings.Contains(string(body), "signatureData") {
		t.Fatalf("the statement list carries the signature image: %s", body)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity='travel_statement'
		AND action='sign' AND entity_id=$2`, fx.ID, id); n != "1" {
		t.Fatalf("%s sign audit entries, want 1", n)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND (before::text LIKE '%base64%' OR after::text LIKE '%base64%')`, fx.ID); n != "0" {
		t.Fatalf("the audit log holds the signature image")
	}

	// A second signature changes neither date nor image.
	first := e.scalar(t, `SELECT signed_at::text||signature_data FROM travel_statements WHERE id=$1`, id)
	e.expect(t, 409, "POST", path, field, map[string]any{"signature": testSignature + "x"})
	if now := e.scalar(t, `SELECT signed_at::text||signature_data FROM travel_statements WHERE id=$1`, id); now != first {
		t.Fatalf("the second signature changed the statement")
	}
	// Signed statements stay approved and cannot be touched by the workflow.
	e.expect(t, 409, "POST", "/api/v1/travel-statements/"+id+"/submit", field, nil)
	e.expect(t, 409, "POST", "/api/v1/travel-statements/"+id+"/reject", fx.Tokens["teamlead"], map[string]any{"reason": "x"})
}

// Story: fahrtkosten-unterschrift: Büro unterschreibt nicht für Petra
func TestNobodyButTheEmployeeSigns(t *testing.T) {
	s := newSignatureFixture(t)
	e, fx := s.e, s.fx
	id := s.statement(t, fx.EmployeeID, "approved")
	path := "/api/v1/travel-statements/" + id + "/sign"
	body := map[string]any{"signature": testSignature}

	colleague := e.addEmployee(t, fx.ID, "Team A")
	e.exec(t, `INSERT INTO users (tenant_id, email, password_hash, name, role, team, employee_id)
		VALUES ($1,'colleague@'||$2,$3,'colleague','field','Team A',$4)`, fx.ID, fx.Slug+".test", e.hash, colleague)
	other := e.expect(t, 200, "POST", "/api/v1/auth/login", "",
		map[string]string{"email": "colleague@" + fx.Slug + ".test", "password": testPassword})["token"].(string)
	for name, token := range map[string]string{
		"office": fx.Tokens["office"], "pdl": fx.Tokens["pdl"], "teamlead": fx.Tokens["teamlead"],
		"client": fx.Tokens["client"], "colleague": other,
	} {
		if got, _ := e.call(t, "POST", path, token, body); got != 403 {
			t.Errorf("%s signing for the employee: status %d, want 403", name, got)
		}
	}
	e.expect(t, 404, "POST", "/api/v1/travel-statements/00000000-0000-0000-0000-000000000000/sign", fx.Tokens["field"], body)
	if got := s.get(t, fx.Tokens["office"], id); got["signatureState"] != "open" || got["signedAt"] != nil {
		t.Fatalf("statement after refused signatures: %v", got)
	}
}

// The signature image never reaches the change history, and the employee's
// data export carries a flag instead of the image.
func TestSignatureImageStaysOutOfHistoryAndExport(t *testing.T) {
	s := newSignatureFixture(t)
	e, fx := s.e, s.fx
	id := s.statement(t, fx.EmployeeID, "approved")
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+id+"/sign", fx.Tokens["field"], map[string]any{"signature": testSignature})

	history := e.changes(t, fx.ID, "travel_statement", id)
	last := history[len(history)-1]
	if last.Op != "update" || !contains(last.Changed, "signed_at") || contains(last.Changed, "signature_data") {
		t.Fatalf("history of the signature: %+v", last)
	}
	for _, c := range history {
		for _, side := range []map[string]any{c.Before, c.After} {
			if _, ok := side["signature_data"]; ok {
				t.Fatalf("history holds the signature image: %+v", c)
			}
		}
	}
	dump := e.scalar(t, `SELECT string_agg(coalesce(before::text,'')||coalesce(after::text,''), '') FROM entity_changes WHERE tenant_id=$1`, fx.ID)
	if strings.Contains(dump, "base64") {
		t.Fatal("entity_changes holds the signature image")
	}
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

// Story: fahrtkosten-unterschrift: PDF mit Unterschrift
// Story: fahrtkosten-unterschrift: PDF vor der Unterschrift
func TestStatementPDFCarriesTheSignature(t *testing.T) {
	s := newSignatureFixture(t)
	e, fx := s.e, s.fx
	id := s.statement(t, fx.EmployeeID, "approved")
	path := "/api/v1/travel-statements/" + id

	before := e.raw("GET", path+"/export.pdf", fx.Tokens["office"])
	text := strings.Join(strings.Fields(pdftest.Text(before.Body.Bytes())), " ")
	if before.Code != 200 || !strings.Contains(text, confirmationSentence) {
		t.Fatalf("pdf before the signature: %d\n%s", before.Code, text)
	}
	if strings.Contains(before.Body.String(), "/Subtype /Image") {
		t.Error("the pdf shows a signature image before anyone signed")
	}
	if strings.Contains(text, "Unterschrieben am") {
		t.Errorf("the pdf names a signing date before anyone signed\n%s", text)
	}

	e.expect(t, 200, "POST", path+"/sign", fx.Tokens["field"], map[string]any{"signature": testSignature})
	after := e.raw("GET", path+"/export.pdf", fx.Tokens["office"])
	text = strings.Join(strings.Fields(pdftest.Text(after.Body.Bytes())), " ")
	today := time.Now().Format("02.01.2006")
	for _, want := range []string{confirmationSentence, "Erika Muster", today} {
		if !strings.Contains(text, want) {
			t.Errorf("signed pdf is missing %q\n%s", want, text)
		}
	}
	if !strings.Contains(after.Body.String(), "/Subtype /Image") {
		t.Error("the signed pdf carries no signature image")
	}
}

// Story: fahrtkosten-unterschrift: Lohnexport mit Unterschriftsdatum
func TestPayrollExportNamesTheSigningDate(t *testing.T) {
	s := newSignatureFixture(t)
	e, fx := s.e, s.fx
	signedID := s.statement(t, fx.EmployeeID, "approved")
	peter := e.scalar(t, `INSERT INTO employees (tenant_id, first_name, last_name, employment_type, weekly_hours, team)
		VALUES ($1,'Peter','Probe','part_time',20,'Team A') RETURNING id::text`, fx.ID)
	s.statement(t, peter, "approved")
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+signedID+"/sign", fx.Tokens["field"], map[string]any{"signature": testSignature})

	rec := e.raw("GET", "/api/v1/travel-statements/export.csv?month=2030-05", fx.Tokens["office"])
	lines := strings.Split(strings.TrimSpace(strings.TrimPrefix(rec.Body.String(), "\ufeff")), "\n")
	if rec.Code != 200 || len(lines) != 2 {
		t.Fatalf("payroll export: %d %q, want the header and Erika only", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("X-Unsigned-Statements"); got != "1" {
		t.Errorf("X-Unsigned-Statements = %q, want 1 for Peter's open statement", got)
	}
	today := time.Now().Format("02.01.2006")
	if !strings.HasSuffix(lines[0], ";Freigabedatum;Unterschrieben am") {
		t.Fatalf("header = %q", lines[0])
	}
	cols := strings.Split(strings.TrimSpace(lines[1]), ";")
	if len(cols) != 8 || cols[0] != "Erika Muster" || cols[7] != today {
		t.Errorf("Erika's row = %q, want 8 columns with the signing date %q", lines[1], today)
	}
	if strings.Contains(rec.Body.String(), "Peter Probe") {
		t.Errorf("the export names Peter, whose statement is not signed:\n%s", rec.Body.String())
	}

	single := e.raw("GET", "/api/v1/travel-statements/"+signedID+"/export.csv", fx.Tokens["office"])
	head := strings.Split(strings.TrimPrefix(single.Body.String(), "\ufeff"), "\n")
	if !strings.HasSuffix(head[0], ";Unterschrieben am") || !strings.HasSuffix(strings.TrimSpace(head[1]), ";"+today) {
		t.Fatalf("single csv: %q", head[:2])
	}
}

// Story: fahrtkosten-unterschrift: Nach der Unterschrift im Export
func TestPayrollExportAfterTheSignature(t *testing.T) {
	s := newSignatureFixture(t)
	e, fx := s.e, s.fx
	peter := e.addEmployee(t, fx.ID, "Team A")
	email := peter[:8] + "@" + fx.Slug + ".test"
	e.exec(t, `INSERT INTO users (tenant_id, email, password_hash, name, role, team, employee_id)
		VALUES ($1,$2,$3,'Peter','field','Team A',$4)`, fx.ID, email, e.hash, peter)
	token := e.expect(t, 200, "POST", "/api/v1/auth/login", "",
		map[string]string{"email": email, "password": testPassword})["token"].(string)
	id := s.statement(t, peter, "approved")
	const exportPath = "/api/v1/travel-statements/export.csv?month=2030-05"

	before := e.raw("GET", exportPath, fx.Tokens["office"])
	if got := before.Header().Get("X-Unsigned-Statements"); got != "1" || strings.Contains(before.Body.String(), "Probe") {
		t.Fatalf("before the signature: X-Unsigned-Statements %q, body %q, want 1 and no row", got, before.Body.String())
	}

	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+id+"/sign", token, map[string]any{"signature": testSignature})

	after := e.raw("GET", exportPath, fx.Tokens["office"])
	lines := strings.Split(strings.TrimSpace(strings.TrimPrefix(after.Body.String(), "\ufeff")), "\n")
	if after.Code != 200 || len(lines) != 2 {
		t.Fatalf("export after the signature: %d %q, want the header and one row", after.Code, after.Body.String())
	}
	if !strings.HasSuffix(strings.TrimSpace(lines[1]), ";"+time.Now().Format("02.01.2006")) {
		t.Errorf("row = %q, want the signing date as last column", lines[1])
	}
	if got := after.Header().Get("X-Unsigned-Statements"); got != "0" {
		t.Errorf("X-Unsigned-Statements = %q, want 0", got)
	}
}

// An export without a single signed statement is not an error: it holds the
// header, and the header of the response counts what was left out.
func TestPayrollExportWithoutSignaturesIsEmpty(t *testing.T) {
	s := newSignatureFixture(t)
	e, fx := s.e, s.fx
	s.statement(t, fx.EmployeeID, "approved")

	rec := e.raw("GET", "/api/v1/travel-statements/export.csv?month=2030-05", fx.Tokens["office"])
	lines := strings.Split(strings.TrimSpace(strings.TrimPrefix(rec.Body.String(), "\ufeff")), "\n")
	if rec.Code != 200 || len(lines) != 1 || !strings.HasPrefix(lines[0], "Mitarbeiter;") {
		t.Fatalf("payroll export: %d %q, want 200 with the header only", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("X-Unsigned-Statements"); got != "1" {
		t.Errorf("X-Unsigned-Statements = %q, want 1", got)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity='travel_statement' AND action='export'`, fx.ID); n != "0" {
		t.Errorf("audit entries for an empty payroll export: %s, want 0", n)
	}
}

// Story: fahrtkosten-unterschrift: Offene Unterschriften finden
// Story: fahrtkosten-unterschrift: Ungültiger Filter
func TestStatementListFiltersOnTheSignature(t *testing.T) {
	s := newSignatureFixture(t)
	e, fx := s.e, s.fx
	signedID := s.statement(t, fx.EmployeeID, "approved")
	peter := e.scalar(t, `INSERT INTO employees (tenant_id, first_name, last_name, employment_type, weekly_hours, team)
		VALUES ($1,'Peter','Probe','part_time',20,'Team A') RETURNING id::text`, fx.ID)
	openID := s.statement(t, peter, "approved")
	draftID := s.statement(t, e.addEmployee(t, fx.ID, "Team A"), "draft")
	e.expect(t, 200, "POST", "/api/v1/travel-statements/"+signedID+"/sign", fx.Tokens["field"], map[string]any{"signature": testSignature})

	ids := func(query string) map[string]bool {
		out := map[string]bool{}
		for _, item := range e.expect(t, 200, "GET", "/api/v1/travel-statements"+query, fx.Tokens["office"], nil)["items"].([]any) {
			out[item.(map[string]any)["id"].(string)] = true
		}
		return out
	}
	if got := ids("?signature=open"); len(got) != 1 || !got[openID] {
		t.Errorf("signature=open = %v, want only Peter's %s", got, openID)
	}
	if got := ids("?signature=signed"); len(got) != 1 || !got[signedID] {
		t.Errorf("signature=signed = %v, want only Erika's %s", got, signedID)
	}
	if got := ids("?signature=all"); len(got) != 3 || !got[draftID] {
		t.Errorf("signature=all = %v, want all three", got)
	}
	if got := ids(""); len(got) != 3 {
		t.Errorf("no filter = %v, want all three", got)
	}

	rec := e.raw("GET", "/api/v1/travel-statements?signature=vielleicht", fx.Tokens["office"])
	if rec.Code != 400 {
		t.Fatalf("signature=vielleicht: status %d, want 400", rec.Code)
	}
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if msg, _ := out["message"].(string); !strings.Contains(msg, "ungültig") {
		t.Fatalf("error = %v, want a German message naming the signature filter", out)
	}
}

// Story: fahrtkosten-unterschrift: Unterschrift ohne Netz
func TestSignatureSentLaterKeepsTheDayOfSigning(t *testing.T) {
	s := newSignatureFixture(t)
	e, fx := s.e, s.fx
	id := s.statement(t, fx.EmployeeID, "approved")
	path := "/api/v1/travel-statements/" + id + "/sign"
	field := fx.Tokens["field"]
	e.exec(t, `UPDATE travel_statements SET approved_at=now() - interval '5 days' WHERE id=$1`, id)

	// A time before the approval or in the future cannot be true; it counts as now.
	future := time.Now().Add(48 * time.Hour).Format(time.RFC3339)
	signed := e.expect(t, 200, "POST", path, field, map[string]any{"signature": testSignature, "timestamp": future})
	if !strings.HasPrefix(signed["signedAt"].(string), time.Now().Format("2006-01-02")) {
		t.Fatalf("signedAt with a future timestamp = %v, want today", signed["signedAt"])
	}

	other := s.statementFor(t, "approved")
	e.exec(t, `UPDATE travel_statements SET approved_at=now() - interval '5 days' WHERE id=$1`, other.id)
	early := time.Now().Add(-10 * 24 * time.Hour).Format(time.RFC3339)
	signed = e.expect(t, 200, "POST", "/api/v1/travel-statements/"+other.id+"/sign", other.token,
		map[string]any{"signature": testSignature, "timestamp": early})
	if !strings.HasPrefix(signed["signedAt"].(string), time.Now().Format("2006-01-02")) {
		t.Fatalf("signedAt with a timestamp before the approval = %v, want today", signed["signedAt"])
	}

	third := s.statementFor(t, "approved")
	e.exec(t, `UPDATE travel_statements SET approved_at=now() - interval '5 days' WHERE id=$1`, third.id)
	offline := time.Now().Add(-48 * time.Hour)
	signed = e.expect(t, 200, "POST", "/api/v1/travel-statements/"+third.id+"/sign", third.token,
		map[string]any{"signature": testSignature, "timestamp": offline.Format(time.RFC3339)})
	if !strings.HasPrefix(signed["signedAt"].(string), offline.Format("2006-01-02")) {
		t.Fatalf("signedAt of a signature taken offline = %v, want %s", signed["signedAt"], offline.Format("2006-01-02"))
	}
}

// Retrying a signature the server already took, with the same Idempotency-Key,
// answers the first response instead of a conflict.
func TestSigningTwiceWithTheSameKeyIsHarmless(t *testing.T) {
	s := newSignatureFixture(t)
	e, fx := s.e, s.fx
	id := s.statement(t, fx.EmployeeID, "approved")
	path := "/api/v1/travel-statements/" + id + "/sign"
	body := map[string]any{"signature": testSignature}
	for i := 0; i < 2; i++ {
		if got, out, _ := e.keyed(t, path, fx.Tokens["field"], "sign-1", body); got != 200 {
			t.Fatalf("attempt %d: status %d: %v, want 200", i+1, got, out)
		}
	}
}
