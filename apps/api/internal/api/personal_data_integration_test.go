package api

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"
)

func unzip(t *testing.T, body []byte) map[string][]byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatalf("not a zip: %v", err)
	}
	out := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		out[f.Name], _ = io.ReadAll(rc)
		_ = rc.Close()
	}
	return out
}

func fileNamed(files map[string][]byte, prefix string) []byte {
	for name, data := range files {
		if strings.HasPrefix(name, prefix) {
			return data
		}
	}
	return nil
}

// addIssuedInvoice bills the client's visit with an issued invoice of the
// given total, dated at issued.
func (e *itEnv) addIssuedInvoice(t *testing.T, fx tenantFx, clientID, visitID string, issued time.Time, total int) string {
	t.Helper()
	id := e.scalar(t, `INSERT INTO invoices (tenant_id, number, client_id, payer_id, period_start, period_end, status,
			subtotal_cents, total_cents, issued_at, created_at)
		VALUES ($1, 'R-'||left(gen_random_uuid()::text, 8), $2, $3, $4::timestamptz::date, $4::timestamptz::date, 'issued', $5, $5, $4, $4)
		RETURNING id::text`, fx.ID, clientID, fx.PayerID, issued, total)
	e.exec(t, `INSERT INTO invoice_lines (tenant_id, invoice_id, description, amount_cents) VALUES ($1,$2,'Einzelbetreuung',$3)`, fx.ID, id, total)
	e.exec(t, `UPDATE visits SET invoice_id=$1 WHERE id=$2`, id, visitID)
	return id
}

func clientLogin(fx tenantFx) string { return "client@" + fx.Slug + ".test" }

// Story: datenschutz-betroffenenrechte: Auskunft über einen Kunden
// Story: datenschutz-betroffenenrechte: Auskunft ohne Geheimnisse
func TestClientExportContainsEverythingButSecrets(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE clients SET phone='0211 123', notes='mag Kaffee', contacts='[{"name":"Tochter Anna"}]' WHERE id=$1`, fx.ClientID)
	e.exec(t, `INSERT INTO client_care_slots (tenant_id, client_id, position, label, care_pattern, care_visits, care_interval_weeks,
			care_minutes, care_service_type_id, time_from)
		VALUES ($1, $2, 1, 'morgens', 'weekly', 2, 1, 90, $3, '08:00')`, fx.ID, fx.ClientID, fx.ServiceID)
	visit := e.addVisit(t, fx, fx.ClientID, "completed", time.Now().AddDate(0, -1, 0), 60)
	e.exec(t, `UPDATE visits SET notes='Blutdruck gemessen' WHERE id=$1`, visit)
	e.exec(t, `INSERT INTO visit_attachments (tenant_id, visit_id, kind, content_type, filename, size_bytes, data)
		VALUES ($1,$2,'photo','image/png','wunde.png',3,'\x010203')`, fx.ID, visit)
	e.exec(t, `INSERT INTO client_documents (tenant_id, client_id, kind, content_type, filename, size_bytes, data)
		VALUES ($1,$2,'betreuungsvertrag','application/pdf','vertrag.pdf',4,'%PDF')`, fx.ID, fx.ClientID)
	e.addIssuedInvoice(t, fx, fx.ClientID, visit, time.Now().AddDate(0, 0, -10), 3000)
	e.exec(t, `INSERT INTO care_proofs (tenant_id, client_id, month, signed_at, signature_data)
		VALUES ($1,$2,date_trunc('month', now() - interval '1 month')::date,now(),'monatsunterschrift')`, fx.ID, fx.ClientID)
	e.exec(t, `INSERT INTO api_keys (tenant_id, user_id, name, key_hash)
		SELECT tenant_id, id, 'Schlüssel', 'secret-key-hash' FROM users WHERE client_id=$1`, fx.ClientID)

	rec := e.getRaw(t, "/api/v1/clients/"+fx.ClientID+"/export", fx.Tokens["pdl"])
	status, body := rec.Code, rec.Body.Bytes()
	if status != 200 {
		t.Fatalf("export: status %d: %s", status, body)
	}
	files := unzip(t, body)
	for _, want := range []string{"LIESMICH.txt", "stammdaten.json", "betreuungsbedarf.json", "einsaetze.json", "rechnungen.json", "leistungsnachweise.json", "zugaenge.json", "protokoll.json", "abtretungen.json"} {
		if files[want] == nil {
			t.Errorf("export lacks %s; has %v", want, keys(files))
		}
	}
	var master map[string]any
	if err := json.Unmarshal(files["stammdaten.json"], &master); err != nil {
		t.Fatal(err)
	}
	var declarations []map[string]any
	if err := json.Unmarshal(files["abtretungen.json"], &declarations); err != nil {
		t.Fatal(err)
	}
	if len(declarations) != 1 || declarations[0]["budget"] != "entlastung" || declarations[0]["source"] != "paper" {
		t.Errorf("abtretungen.json = %v, want the § 45b declaration", declarations)
	}
	var slots []map[string]any
	if err := json.Unmarshal(files["betreuungsbedarf.json"], &slots); err != nil {
		t.Fatal(err)
	}
	if len(slots) != 1 || slots[0]["label"] != "morgens" || slots[0]["care_visits"] != float64(2) ||
		slots[0]["care_interval_weeks"] != float64(1) || slots[0]["care_minutes"] != float64(90) || slots[0]["time_from"] != "08:00:00" {
		t.Errorf("export lacks the care demand slot: %v", slots)
	}
	if slots[0]["care_service_type_id"] != fx.ServiceID || slots[0]["care_service_type_name"] == nil {
		t.Errorf("export lacks the service type of the care demand slot: %v", slots[0])
	}
	for _, want := range []string{"0211 123", "Tochter Anna", "Blutdruck gemessen", "client@"} {
		if !bytes.Contains(bytes.Join(values(files), nil), []byte(want)) {
			t.Errorf("export lacks %q", want)
		}
	}
	if got := fileNamed(files, "dokumente/"); string(got) != "%PDF" {
		t.Errorf("contract document = %q", got)
	}
	if got := fileNamed(files, "anhaenge/"); !bytes.Equal(got, []byte{1, 2, 3}) {
		t.Errorf("photo = %v", got)
	}
	if fileNamed(files, "unterschriften/") == nil {
		t.Error("export lacks the signature image")
	}
	if got := fileNamed(files, "unterschriften/monat-"); string(got) != "monatsunterschrift" {
		t.Errorf("monthly signature = %q", got)
	}
	var logins []map[string]any
	if err := json.Unmarshal(files["zugaenge.json"], &logins); err != nil || len(logins) != 1 {
		t.Fatalf("zugaenge.json = %s (%v)", files["zugaenge.json"], err)
	}
	if logins[0]["email"] != clientLogin(fx) || logins[0]["role"] != "client" || logins[0]["created_at"] == nil {
		t.Errorf("login in the export = %v, want e-mail, role and creation time", logins[0])
	}
	if keys, _ := logins[0]["api_keys"].([]any); len(keys) != 1 || keys[0].(map[string]any)["name"] != "Schlüssel" {
		t.Errorf("api keys in the export = %v, want the key by name only", logins[0]["api_keys"])
	}
	all := bytes.Join(values(files), nil)
	for _, secret := range []string{e.hash, "secret-key-hash", "password_hash", "token_version", "key_hash"} {
		if bytes.Contains(all, []byte(secret)) {
			t.Errorf("export reveals %q", secret)
		}
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action='export_personal_data' AND entity='client' AND entity_id=$2`,
		fx.ID, fx.ClientID); n != "1" {
		t.Errorf("audit entries for the export = %s, want 1", n)
	}
}

func TestEmployeeExportLeavesOutClientsCareRecords(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	visit := e.addVisit(t, fx, fx.ClientID, "completed", time.Now().AddDate(0, -1, 0), 60)
	e.exec(t, `UPDATE visits SET notes='Blutdruck gemessen', start_lat=51.1 WHERE id=$1`, visit)
	e.exec(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, note)
		VALUES ($1,$2,'sick','2026-01-05','2026-01-06',2,'Grippe')`, fx.ID, fx.EmployeeID)

	rec := e.getRaw(t, "/api/v1/employees/"+fx.EmployeeID+"/export", fx.Tokens["office"])
	status, body := rec.Code, rec.Body.Bytes()
	if status != 200 {
		t.Fatalf("export: status %d: %s", status, body)
	}
	files := unzip(t, body)
	all := bytes.Join(values(files), nil)
	for _, want := range []string{"Grippe", "51.1", "field@"} {
		if !bytes.Contains(all, []byte(want)) {
			t.Errorf("export lacks %q", want)
		}
	}
	for _, foreign := range []string{"Blutdruck", testSignature[30:60], e.hash} {
		if bytes.Contains(all, []byte(foreign)) {
			t.Errorf("employee export reveals %q", foreign)
		}
	}
}

// Story: datenschutz-betroffenenrechte: Andere Rollen und Mandanten
func TestPersonalDataRoutesStayInTenant(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	for _, path := range []string{
		"/api/v1/clients/" + b.ClientID + "/export", "/api/v1/employees/" + b.EmployeeID + "/export",
		"/api/v1/clients/" + b.ClientID + "/erasure", "/api/v1/employees/" + b.EmployeeID + "/erasure",
	} {
		if status := e.getRaw(t, path, a.Tokens["office"]).Code; status != 404 {
			t.Errorf("GET %s from another tenant: status %d, want 404", path, status)
		}
	}
	e.expect(t, 404, "POST", "/api/v1/clients/"+b.ClientID+"/erasure", a.Tokens["office"], map[string]string{"confirmName": "Karl Kunde"})
	e.expect(t, 404, "POST", "/api/v1/employees/"+b.EmployeeID+"/erasure", a.Tokens["office"], map[string]string{"confirmName": "Erika Muster"})
	if n := e.scalar(t, `SELECT count(*)::text FROM clients WHERE id=$1 AND archived_at IS NULL`, b.ClientID); n != "1" {
		t.Error("the other tenant's client changed")
	}
	for _, role := range []string{"teamlead", "field", "client"} {
		if status := e.getRaw(t, "/api/v1/clients/"+a.ClientID+"/export", a.Tokens[role]).Code; status != 403 {
			t.Errorf("export as %s: status %d, want 403", role, status)
		}
	}
}

// Story: datenschutz-betroffenenrechte: Kunde ohne Belege
// Story: datenschutz-betroffenenrechte: Falsche Bestätigung
func TestClientWithoutEvidenceIsDeleted(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	path := "/api/v1/clients/" + fx.ClientID + "/erasure"

	plan := e.expect(t, 200, "GET", path, fx.Tokens["office"], nil)
	if plan["mode"] != "delete" || plan["name"] != "Karl Kunde" || len(plan["blockers"].([]any)) != 0 {
		t.Fatalf("plan = %v", plan)
	}
	e.expect(t, 422, "POST", path, fx.Tokens["office"], map[string]string{"confirmName": "Karl"})
	if n := e.scalar(t, `SELECT count(*)::text FROM clients WHERE id=$1`, fx.ClientID); n != "1" {
		t.Fatal("a wrong confirmation deleted the client")
	}
	e.expect(t, 200, "POST", path, fx.Tokens["office"], map[string]string{"confirmName": " Karl Kunde "})
	if n := e.scalar(t, `SELECT count(*)::text FROM clients WHERE id=$1`, fx.ClientID); n != "0" {
		t.Error("client still exists")
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='assignment_declaration'`, fx.ID); n != "0" {
		t.Errorf("%s changes of the deleted client's declarations are left", n)
	}
	e.expect(t, 401, "POST", "/api/v1/auth/login", "", map[string]string{"email": clientLogin(fx), "password": testPassword})
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND action='erase_delete' AND entity_id=$2 AND role='buero' AND user_id IS NOT NULL`, fx.ID, fx.ClientID); n != "1" {
		t.Errorf("audit entries for the deletion = %s", n)
	}
}

// Story: datenschutz-betroffenenrechte: Kunde mit Rechnung
// Story: datenschutz-betroffenenrechte: Archivierter Kunde ist nur lesbar
func TestClientWithInvoiceIsArchivedAndReadOnly(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE clients SET phone='0211 123', email='karl@example.org', notes='mag Kaffee', care_hints='Hund im Haus', identifier='Süd-17',
		contacts='[{"name":"Tochter Anna"}]', status='ended', end_date=CURRENT_DATE - 1 WHERE id=$1`, fx.ClientID)
	e.expect(t, 200, "PUT", "/api/v1/clients/"+fx.ClientID+"/care-demand", fx.Tokens["office"],
		map[string]any{"visits": 2, "intervalWeeks": 1, "minutes": 90, "serviceTypeId": fx.ServiceID})
	visit := e.addVisit(t, fx, fx.ClientID, "completed", time.Now().AddDate(0, -2, 0), 60)
	e.exec(t, `UPDATE visits SET notes='Blutdruck gemessen', team_hint='Einkaufsfahrt' WHERE id=$1`, visit)
	invoice := e.addIssuedInvoice(t, fx, fx.ClientID, visit, time.Now().AddDate(0, -1, 0), 3000)
	path := "/api/v1/clients/" + fx.ClientID + "/erasure"

	plan := e.expect(t, 200, "GET", path, fx.Tokens["pdl"], nil)
	year := time.Now().Year()
	if plan["mode"] != "archive" || plan["billingRecordsUntil"] != itoa(year+10)+"-12-31" || plan["careRecordsUntil"] != itoa(year+3)+"-12-31" {
		t.Fatalf("plan = %v", plan)
	}
	e.expect(t, 200, "POST", path, fx.Tokens["pdl"], map[string]string{"confirmName": "Karl Kunde"})

	got := e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"], nil)
	if got["phone"] != "" || got["email"] != "" || got["notes"] != "" || len(got["contacts"].([]any)) != 0 || got["archivedAt"] == nil {
		t.Errorf("archived client keeps data without retention duty: %v", got)
	}
	if got["careHints"] != nil || e.scalar(t, `SELECT team_hint FROM visits WHERE id=$1`, visit) != "" {
		t.Error("archived client still has operational hints")
	}
	if count := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1
		AND ((entity_id=$2 AND (before ->> 'care_hints' <> '' OR after ->> 'care_hints' <> ''))
		  OR (entity_id=$3 AND (before ->> 'team_hint' <> '' OR after ->> 'team_hint' <> '')))`, fx.ID, fx.ClientID, visit); count != "0" {
		t.Errorf("history contains hints in %s entries after archiving", count)
	}
	if count := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE entity_id=$1 AND 'Süd-17' IN (before ->> 'identifier', after ->> 'identifier')`,
		fx.ClientID); got["identifier"] != "" || count != "0" {
		t.Errorf("archived client keeps its Kennung %v, %s history entries", got["identifier"], count)
	}
	if got["careDemand"] != nil {
		t.Errorf("archived client keeps its care demand: %v", got["careDemand"])
	}
	if count := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity='client_care_slot'`, fx.ID); count != "0" {
		t.Errorf("history contains the care demand slots in %s entries after archiving", count)
	}
	if count := e.scalar(t, `SELECT count(*)::text FROM client_care_slots WHERE client_id=$1`, fx.ClientID); count != "0" {
		t.Errorf("archived client keeps %s care demand slots", count)
	}
	if got["lastName"] != "Kunde" || got["insuranceNumber"] != "A123456780" {
		t.Errorf("archived client lost billing data: %v", got)
	}
	if notes := e.scalar(t, `SELECT notes FROM visits WHERE id=$1`, visit); notes != "Blutdruck gemessen" {
		t.Errorf("care record erased before its period ended: %q", notes)
	}
	if total := e.scalar(t, `SELECT total_cents::text||status FROM invoices WHERE id=$1`, invoice); total != "3000issued" {
		t.Errorf("invoice changed: %s", total)
	}
	e.expect(t, 401, "POST", "/api/v1/auth/login", "", map[string]string{"email": clientLogin(fx), "password": testPassword})

	list := e.expect(t, 200, "GET", "/api/v1/clients", fx.Tokens["office"], nil)
	if list["total"].(float64) != 0 {
		t.Errorf("archived client is listed: %v", list)
	}
	list = e.expect(t, 200, "GET", "/api/v1/clients?archived=true", fx.Tokens["office"], nil)
	if list["total"].(float64) != 1 {
		t.Errorf("archive list = %v", list)
	}
	body := clientBody()
	e.expect(t, 409, "PUT", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"], body)
	e.expect(t, 409, "PUT", "/api/v1/visits/"+visit+"/hint", fx.Tokens["office"], map[string]string{"hint": "Einkauf"})
	e.expect(t, 404, "POST", "/api/v1/assignments", fx.Tokens["office"], map[string]any{
		"clientId": fx.ClientID, "employeeId": fx.EmployeeID, "serviceTypeId": fx.ServiceID,
		"weekday": 1, "startTime": "09:00", "endTime": "10:00", "validFrom": time.Now().Format(dayLayout),
	})
	if text, isErr := e.mcpTool(t, fx.Tokens["office"], "plan_visit", map[string]any{
		"clientId": fx.ClientID, "employeeId": fx.EmployeeID, "weekday": 3, "startTime": "08:00", "endTime": "09:00",
	}); !isErr {
		t.Errorf("the assistant planned a visit for an archived client: %s", text)
	}
	e.expect(t, 404, "POST", "/api/v1/invoices/generate", fx.Tokens["office"], generateMarch(fx.ClientID))
	e.expect(t, 409, "POST", path, fx.Tokens["pdl"], map[string]string{"confirmName": "Karl Kunde"})
}

// Story: datenschutz-betroffenenrechte: Offene Planung
func TestErasureWaitsForRunningAssignments(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addAssignment(t, fx, fx.EmployeeID, "09:00", "10:00")
	path := "/api/v1/clients/" + fx.ClientID + "/erasure"
	plan := e.expect(t, 200, "GET", path, fx.Tokens["office"], nil)
	if blockers := plan["blockers"].([]any); len(blockers) != 1 || blockers[0] != "open_assignments" {
		t.Fatalf("blockers = %v", plan["blockers"])
	}
	out := e.expect(t, 409, "POST", path, fx.Tokens["office"], map[string]string{"confirmName": "Karl Kunde"})
	if out["reason"] != "erasure_blocked" || out["message"] == "" {
		t.Errorf("409 without a reason: %v", out)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM clients WHERE id=$1`, fx.ClientID); n != "1" {
		t.Error("a blocked erasure removed the client")
	}
}

// Story: datenschutz-betroffenenrechte: Offene Planung
func TestErasureWaitsForOpenPlanning(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.addVisit(t, fx, fx.ClientID, "planned", time.Now().Add(48*time.Hour), 60)
	plan := e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID+"/erasure", fx.Tokens["office"], nil)
	if blockers := plan["blockers"].([]any); len(blockers) != 1 || blockers[0] != "planned_visits" {
		t.Fatalf("blockers = %v", plan["blockers"])
	}
	out := e.expect(t, 409, "POST", "/api/v1/clients/"+fx.ClientID+"/erasure", fx.Tokens["office"], map[string]string{"confirmName": "Karl Kunde"})
	if out["blockers"] == nil || out["reason"] != "erasure_blocked" || out["message"] == "" {
		t.Errorf("409 without blockers: %v", out)
	}
}

func TestOldClientIsAnonymisedAtOnce(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	long := time.Now().AddDate(-12, 0, 0)
	visit := e.addVisit(t, fx, fx.ClientID, "completed", long, 60)
	e.exec(t, `INSERT INTO visit_attachments (tenant_id, visit_id, kind, content_type, filename, size_bytes, data)
		VALUES ($1,$2,'voice','audio/mp4','memo.m4a',3,'\x010203')`, fx.ID, visit)
	e.exec(t, `INSERT INTO client_documents (tenant_id, client_id, kind, content_type, filename, size_bytes, data)
		VALUES ($1,$2,'vollmacht','application/pdf','vollmacht.pdf',4,'%PDF')`, fx.ID, fx.ClientID)
	invoice := e.addIssuedInvoice(t, fx, fx.ClientID, visit, long, 4500)
	e.exec(t, `INSERT INTO audit_log (tenant_id, action, entity, entity_id, after) VALUES ($1,'update','client',$2,'{"lastName":"Kunde"}')`, fx.ID, fx.ClientID)

	out := e.expect(t, 200, "POST", "/api/v1/clients/"+fx.ClientID+"/erasure", fx.Tokens["office"], map[string]string{"confirmName": "Karl Kunde"})
	if steps, _ := json.Marshal(out["steps"]); string(steps) != `["erase_archive","erase_care_records","anonymize"]` {
		t.Errorf("steps = %s", steps)
	}
	got := e.expect(t, 200, "GET", "/api/v1/clients/"+fx.ClientID, fx.Tokens["office"], nil)
	if got["firstName"] != "Anonymisiert" || got["lastName"] == "Kunde" || got["insuranceNumber"] != "" || got["street"] != "" || got["anonymizedAt"] == nil {
		t.Errorf("client not anonymised: %v", got)
	}
	if left := e.scalar(t, `SELECT (SELECT count(*) FROM visit_attachments WHERE visit_id=$1) + (SELECT count(*) FROM client_documents WHERE client_id=$2)
		+ (SELECT count(*) FROM visits WHERE id=$1 AND signature_data <> '')`, visit, fx.ClientID); left != "0" {
		t.Errorf("%s files or signatures left", left)
	}
	if total := e.scalar(t, `SELECT total_cents::text FROM invoices WHERE id=$1`, invoice); total != "4500" {
		t.Errorf("invoice total = %s", total)
	}
	if copies := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE entity_id=$1 AND after::text LIKE '%Kunde%'`, fx.ClientID); copies != "0" {
		t.Errorf("%s audit copies keep the name", copies)
	}
}

func TestEmployeeWithTripsIsArchived(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.exec(t, `UPDATE employees SET email='erika@example.org', phone='0170', active=false WHERE id=$1`, fx.EmployeeID)
	e.exec(t, `INSERT INTO trips (tenant_id, employee_id, trip_date, from_label, to_label, distance_km) VALUES ($1,$2,CURRENT_DATE - 30,'Wohnort','Karl Kunde',5)`,
		fx.ID, fx.EmployeeID)
	path := "/api/v1/employees/" + fx.EmployeeID + "/erasure"
	plan := e.expect(t, 200, "GET", path, fx.Tokens["office"], nil)
	if plan["mode"] != "archive" || plan["careRecordsUntil"] != nil {
		t.Fatalf("plan = %v", plan)
	}
	e.expect(t, 200, "POST", path, fx.Tokens["office"], map[string]string{"confirmName": "Erika Muster"})
	got := e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID, fx.Tokens["office"], nil)
	if got["email"] != "" || got["phone"] != "" || got["archivedAt"] == nil || got["lastName"] != "Muster" {
		t.Errorf("archived employee = %v", got)
	}
	e.expect(t, 401, "POST", "/api/v1/auth/login", "", map[string]string{"email": "field@" + fx.Slug + ".test", "password": testPassword})
	e.expect(t, 409, "PUT", "/api/v1/employees/"+fx.EmployeeID, fx.Tokens["office"], employeeBody())
	list := e.expect(t, 200, "GET", "/api/v1/employees?active=all", fx.Tokens["office"], nil)
	for _, item := range list["items"].([]any) {
		if item.(map[string]any)["id"] == fx.EmployeeID {
			t.Error("archived employee is listed")
		}
	}
}

// Story: datenschutz-betroffenenrechte: Standardfristen
// Story: datenschutz-betroffenenrechte: Zu kurze Abrechnungsfrist
func TestRetentionSettings(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	got := e.expect(t, 200, "GET", "/api/v1/tenant", fx.Tokens["pdl"], nil)
	if got["careRecordRetentionYears"] != 3.0 || got["billingRecordRetentionYears"] != 10.0 {
		t.Errorf("defaults = %v / %v", got["careRecordRetentionYears"], got["billingRecordRetentionYears"])
	}
	e.expect(t, 422, "PUT", "/api/v1/tenant/retention", fx.Tokens["office"], map[string]int{"careRecordRetentionYears": 3, "billingRecordRetentionYears": 5})
	e.expect(t, 422, "PUT", "/api/v1/tenant/retention", fx.Tokens["office"], map[string]int{"careRecordRetentionYears": 0, "billingRecordRetentionYears": 10})
	e.expect(t, 403, "PUT", "/api/v1/tenant/retention", fx.Tokens["pdl"], map[string]int{"careRecordRetentionYears": 5, "billingRecordRetentionYears": 12})
	got = e.expect(t, 200, "PUT", "/api/v1/tenant/retention", fx.Tokens["office"], map[string]int{"careRecordRetentionYears": 5, "billingRecordRetentionYears": 12})
	if got["careRecordRetentionYears"] != 5.0 || got["billingRecordRetentionYears"] != 12.0 {
		t.Errorf("after update = %v", got)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE tenant_id=$1 AND entity='retention_settings'`, fx.ID); n != "1" {
		t.Errorf("audit entries = %s", n)
	}
}

func keys(m map[string][]byte) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func values(m map[string][]byte) [][]byte {
	out := make([][]byte, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}
