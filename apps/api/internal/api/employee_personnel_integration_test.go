package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"matthias/api/internal/webhooks"
)

// The values are synthetic. A leak test looks for them as plain text.
const (
	secretIBAN      = "DE89370400440532013000"
	secretNewIBAN   = "DE02120300000000202051"
	secretTaxID     = "86095742719"
	secretNewTaxID  = "47036892816"
	secretSSN       = "12010190A123"
	secretBirthName = "Schneiderbirth"
)

var personnelSecrets = []string{secretIBAN, secretNewIBAN, "DE89 3704", secretTaxID, secretNewTaxID, secretSSN, secretBirthName}

func personnelBlock(extra map[string]any) map[string]any {
	block := map[string]any{
		"birthName": secretBirthName, "maritalStatus": "verheiratet", "healthInsurance": "AOK Rheinland/Hamburg",
		"socialSecurityNumber": secretSSN, "iban": "DE89 3704 0044 0532 0130 00", "accountHolder": "Erika Muster",
		"taxId": secretTaxID, "severelyDisabled": true, "disabilityDegree": 50,
	}
	for k, v := range extra {
		block[k] = v
	}
	return map[string]any{"personnel": block}
}

func (e *itEnv) personnelOf(t *testing.T, token, id string) map[string]any {
	t.Helper()
	got := e.expect(t, 200, "GET", "/api/v1/employees/"+id, token, nil)["personnel"]
	block, _ := got.(map[string]any)
	return block
}

// leaks lists the places of the tenant's data that hold one of the secrets as text.
func (e *itEnv) leaks(t *testing.T, tenantID string, secrets ...string) []string {
	t.Helper()
	var found []string
	for _, table := range []string{"audit_log", "entity_changes", "access_log", "webhook_deliveries", "notices", "entity_versions"} {
		for _, secret := range secrets {
			if e.scalar(t, `SELECT count(*)::text FROM `+table+` r WHERE r.tenant_id=$1 AND r::text LIKE '%' || $2 || '%'`, tenantID, secret) != "0" {
				found = append(found, table+" holds "+secret)
			}
		}
	}
	return found
}

// Story: mitarbeiter-erfassung: Personalbogen erfassen
func TestPersonnelRecordIsSavedAndShownToThoseWhoMaySee(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, personnelBlock(nil))

	got := e.personnelOf(t, office, fx.EmployeeID)
	if got["birthName"] != secretBirthName || got["maritalStatus"] != "verheiratet" || got["healthInsurance"] != "AOK Rheinland/Hamburg" ||
		got["socialSecurityNumber"] != secretSSN || got["iban"] != secretIBAN || got["disabilityDegree"] != float64(50) {
		t.Fatalf("personnel record %v", got)
	}
	if got["severelyDisabled"] != true || got["emergencyContact"] == nil {
		t.Errorf("personnel record %v", got)
	}
	// The PDL may read; the list carries the record too.
	if e.personnelOf(t, fx.Tokens["pdl"], fx.EmployeeID)["iban"] != secretIBAN {
		t.Error("the PDL does not see the personnel record")
	}
	list := e.expect(t, 200, "GET", "/api/v1/employees", office, nil)["items"].([]any)
	if list[0].(map[string]any)["personnel"].(map[string]any)["iban"] != secretIBAN {
		t.Errorf("list entry %v", list[0])
	}
}

func TestPersonnelBlockIsMergedFieldByField(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, personnelBlock(nil))
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, map[string]any{"personnel": map[string]any{"taxId": secretNewTaxID}})
	got := e.personnelOf(t, office, fx.EmployeeID)
	if got["taxId"] != secretNewTaxID || got["iban"] != secretIBAN {
		t.Errorf("after changing the tax id only: %v", got)
	}
	// A save without the block leaves the record alone.
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, map[string]any{"team": "Team Q"})
	if e.personnelOf(t, office, fx.EmployeeID)["iban"] != secretIBAN {
		t.Error("a save without personnel block changed the record")
	}
	// An employee without a record shows an empty block.
	other := e.addEmployee(t, fx.ID, "Team A")
	if got := e.personnelOf(t, office, other); got == nil || got["iban"] != "" || got["severelyDisabled"] != false {
		t.Errorf("empty record %v", got)
	}
	e.expect(t, 400, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, map[string]any{"personnel": map[string]any{"salary": 1}})
}

func TestPersonnelBlockOnCreateAndMinijobAnswers(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	body := personnelBlock(map[string]any{"otherMinijob": true, "pensionInsuranceWaiver": true})
	body["minijob"], body["weeklyHours"] = true, 6
	created := newKraft(e, t, office, body)
	id := created["id"].(string)
	got := created["personnel"].(map[string]any)
	if got["otherMinijob"] != true || got["pensionInsuranceWaiver"] != true || got["iban"] != secretIBAN {
		t.Fatalf("created personnel %v", got)
	}
	// Nobody else keeps the answers that only a minijob has.
	e.expect(t, 200, "PUT", "/api/v1/employees/"+id, office, map[string]any{"minijob": false, "weeklyHours": 20,
		"personnel": map[string]any{"city": "Neuss"}})
	if got := e.personnelOf(t, office, id); got["otherMinijob"] != false || got["pensionInsuranceWaiver"] != false || got["city"] != "Neuss" {
		t.Errorf("after the change to part time %v", got)
	}
}

// Story: mitarbeiter-erfassung: Falsche IBAN
func TestPersonnelWithAWrongIBANIsRefusedAndKeepsTheOldRecord(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, personnelBlock(nil))

	out := e.expect(t, 422, "PUT", "/api/v1/employees/"+fx.EmployeeID, office,
		map[string]any{"team": "Team Neu", "personnel": map[string]any{"iban": "DE89370400440532013001", "birthName": "Neuer Name"}})
	if out["fields"].(map[string]any)["personnel.iban"] != "invalid" {
		t.Fatalf("answer %v", out)
	}
	got := e.personnelOf(t, office, fx.EmployeeID)
	if got["iban"] != secretIBAN || got["birthName"] != secretBirthName {
		t.Errorf("record changed to %v", got)
	}
	if team := e.scalar(t, `SELECT team FROM employees WHERE id=$1`, fx.EmployeeID); team != "Team A" {
		t.Errorf("the employee was saved although the record was refused: team %s", team)
	}
}

// Story: mitarbeiter-erfassung: Falsche Steuer-ID
func TestPersonnelWithAWrongTaxIDIsRefused(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	for name, taxID := range map[string]string{"ten digits": "8609574271", "wrong check digit": "86095742718"} {
		out := e.expect(t, 422, "PUT", "/api/v1/employees/"+fx.EmployeeID, fx.Tokens["office"],
			map[string]any{"personnel": map[string]any{"taxId": taxID}})
		if out["fields"].(map[string]any)["personnel.taxId"] != "invalid" {
			t.Errorf("%s: answer %v", name, out)
		}
	}
	for field, value := range map[string]any{"socialSecurityNumber": "12010190123", "gender": "x", "maritalStatus": "kompliziert",
		"birthDate": "1.1.1980", "zip": "123", "privateEmail": "kein-at", "disabilityDegree": 45} {
		body := map[string]any{field: value}
		if field == "disabilityDegree" {
			body["severelyDisabled"] = true
		}
		out := e.expect(t, 422, "PUT", "/api/v1/employees/"+fx.EmployeeID, fx.Tokens["office"], map[string]any{"personnel": body})
		if out["fields"].(map[string]any)["personnel."+field] != "invalid" {
			t.Errorf("%s: answer %v", field, out)
		}
	}
	// A degree without the severe disability is refused as well.
	e.expect(t, 422, "PUT", "/api/v1/employees/"+fx.EmployeeID, fx.Tokens["office"],
		map[string]any{"personnel": map[string]any{"disabilityDegree": 50}})
}

// Story: mitarbeiter-erfassung: Teamleitung sieht keine Personalangaben
func TestTeamLeadAndFieldStaffGetTheEmployeeWithoutPersonnel(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, fx.Tokens["office"], personnelBlock(nil))

	for _, role := range []string{"teamlead", "field"} {
		for _, path := range []string{"/api/v1/employees/" + fx.EmployeeID, "/api/v1/employees"} {
			status, body := e.getText(t, path, fx.Tokens[role])
			if role == "field" && path == "/api/v1/employees" {
				if status != http.StatusForbidden {
					t.Errorf("field staff list: %d", status)
				}
				continue
			}
			if status != http.StatusOK {
				t.Fatalf("%s %s: %d", role, path, status)
			}
			if strings.Contains(body, "personnel") {
				t.Errorf("%s %s carries a personnel block: %s", role, path, body)
			}
			for _, secret := range personnelSecrets {
				if strings.Contains(body, secret) {
					t.Errorf("%s %s carries %s", role, path, secret)
				}
			}
		}
	}
	if body := e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID, fx.Tokens["teamlead"], nil); body["firstName"] != "Erika" || body["team"] != "Team A" || body["weeklyHours"] == nil {
		t.Errorf("the team lead lost the master data: %v", body)
	}
}

func (e *itEnv) getText(t *testing.T, path, token string) (int, string) {
	t.Helper()
	rec := e.getRaw(t, path, token)
	return rec.Code, rec.Body.String()
}

// Story: mitarbeiter-erfassung: Änderung ohne Recht
func TestChangingPersonnelNeedsPersonalakteBearbeiten(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, fx.Tokens["office"], personnelBlock(nil))

	pdl := fx.Tokens["pdl"] // may edit employees and read the personnel record, not change it
	e.expect(t, 403, "PUT", "/api/v1/employees/"+fx.EmployeeID, pdl,
		map[string]any{"team": "Team X", "personnel": map[string]any{"iban": secretNewIBAN}})
	if got := e.personnelOf(t, fx.Tokens["office"], fx.EmployeeID)["iban"]; got != secretIBAN {
		t.Errorf("the IBAN is %v after the refused change", got)
	}
	if team := e.scalar(t, `SELECT team FROM employees WHERE id=$1`, fx.EmployeeID); team != "Team A" {
		t.Errorf("the refused request still saved the team: %s", team)
	}
	e.expect(t, 403, "POST", "/api/v1/employees", pdl, map[string]any{
		"firstName": "Neu", "lastName": "Kraft", "weeklyHours": 20, "vacationDays": 30, "active": true,
		"personnel": map[string]any{"iban": secretIBAN}})

	// Without the block the PDL still edits the employee, and the record stays.
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, pdl, map[string]any{"team": "Team X"})
	if got := e.personnelOf(t, pdl, fx.EmployeeID)["iban"]; got != secretIBAN {
		t.Errorf("the IBAN is %v after an edit without personnel block", got)
	}
}

// Story: mitarbeiter-erfassung: Maskierter Änderungsverlauf
func TestHistoryReaderWithoutPersonalakteLesenSeesOnlyTheFieldName(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, personnelBlock(nil))
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, map[string]any{"personnel": map[string]any{"taxId": secretNewTaxID}})

	e.newRole(t, office, "verlaufsleser", "aenderungen.lesen", "mitarbeitende.lesen:alle")
	lead := e.holdOnly(t, office, "teamlead@"+fx.Slug+".test", "verlaufsleser")
	e.expect(t, 403, "GET", "/api/v1/employees/"+fx.EmployeeID+"/export", lead, nil)
	if _, has := e.expect(t, 200, "GET", "/api/v1/employees/"+fx.EmployeeID, lead, nil)["personnel"]; has {
		t.Fatal("the history reader sees the personnel block")
	}
	for _, path := range []string{
		"/api/v1/changes?entity=employee_personnel",
		"/api/v1/changes",
		"/api/v1/history/employee_personnel/" + fx.EmployeeID,
		"/api/v1/history/employee_personnel/" + fx.EmployeeID + "/2",
		"/api/v1/history/employee_personnel/" + fx.EmployeeID + "/2?compare=1",
	} {
		status, body := e.getText(t, path, lead)
		if status != http.StatusOK {
			t.Fatalf("%s: %d %s", path, status, body)
		}
		for _, secret := range personnelSecrets {
			if strings.Contains(body, secret) {
				t.Errorf("%s shows %s", path, secret)
			}
		}
	}
	history := e.expect(t, 200, "GET", "/api/v1/history/employee_personnel/"+fx.EmployeeID, lead, nil)
	versions := history["versions"].([]any)
	if len(versions) != 2 || versions[0].(map[string]any)["changedFields"].([]any)[0] != "tax_id" || len(versions[0].(map[string]any)["changedFields"].([]any)) != 1 {
		t.Errorf("the history names %v, want one change of tax_id on top", versions)
	}
}

// Story: mitarbeiter-erfassung: Verlauf ohne Werte auch für das Büro
func TestOfficeHistoryAndCompareCarryNoPersonnelValues(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, personnelBlock(nil))
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, map[string]any{"personnel": map[string]any{"iban": secretNewIBAN}})

	base := "/api/v1/history/employee_personnel/" + fx.EmployeeID
	for _, path := range []string{"/api/v1/changes", "/api/v1/changes?entity=employee_personnel", base, base + "/1", base + "/2", base + "/2?compare=1", base + "/1?compare=2"} {
		status, body := e.getText(t, path, office)
		if status != http.StatusOK {
			t.Fatalf("%s: %d %s", path, status, body)
		}
		for _, secret := range personnelSecrets {
			if strings.Contains(body, secret) {
				t.Errorf("the office reads %s in %s", secret, path)
			}
		}
	}
	version := e.expect(t, 200, "GET", base+"/2", office, nil)
	if fields := version["changedFields"].([]any); len(fields) != 1 || fields[0] != "iban" {
		t.Errorf("version 2 names %v, want iban", fields)
	}
	if cmp := e.expect(t, 200, "GET", base+"/2?compare=1", office, nil); len(cmp["differences"].([]any)) != 0 {
		t.Errorf("the comparison lists differences: %v", cmp["differences"])
	}
	if found := e.leaks(t, fx.ID, personnelSecrets...); len(found) > 0 {
		t.Errorf("secrets in the change log or elsewhere: %v", found)
	}
	// The employee's own history is the master data's and never carries the record.
	_, body := e.getText(t, "/api/v1/history/employee/"+fx.EmployeeID, office)
	if strings.Contains(body, "iban") || strings.Contains(body, "personnel") {
		t.Errorf("the history of the employee mentions the record: %s", body)
	}
}

// Story: mitarbeiter-erfassung: Personalangaben in der Datenauskunft
func TestDataAccessExportContainsThePersonnelRecordForThoseWhoMayRead(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, fx.Tokens["office"], personnelBlock(nil))

	files := unzip(t, e.getRaw(t, "/api/v1/employees/"+fx.EmployeeID+"/export", fx.Tokens["pdl"]).Body.Bytes())
	raw, ok := files["personalangaben.json"]
	if !ok {
		t.Fatalf("export files %v", fileNames(files))
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil || doc["iban"] != secretIBAN || doc["tax_id"] != secretTaxID || doc["birth_name"] != secretBirthName {
		t.Errorf("personalangaben.json %s (%v)", raw, err)
	}
	// An employee without a record still gets an (empty) file.
	other := e.addEmployee(t, fx.ID, "Team A")
	files = unzip(t, e.getRaw(t, "/api/v1/employees/"+other+"/export", fx.Tokens["pdl"]).Body.Bytes())
	var empty map[string]any
	if err := json.Unmarshal(files["personalangaben.json"], &empty); err != nil || len(empty) != 0 {
		t.Errorf("empty export %q (%v)", files["personalangaben.json"], err)
	}
	// Whoever may run the export but not read the record does not get it.
	e.newRole(t, fx.Tokens["office"], "auskunft", "datenschutz.verwalten", "mitarbeitende.lesen:alle")
	clerk := e.holdOnly(t, fx.Tokens["office"], "teamlead@"+fx.Slug+".test", "auskunft")
	files = unzip(t, e.getRaw(t, "/api/v1/employees/"+fx.EmployeeID+"/export", clerk).Body.Bytes())
	if _, has := files["personalangaben.json"]; has {
		t.Error("an export without personalakte.lesen carries the record")
	}
}

func fileNames(m map[string][]byte) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

// Story: mitarbeiter-erfassung: Webhook ohne Personalangaben
func TestWebhooksNeverCarryThePersonnelRecord(t *testing.T) {
	e := newWebhookEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	rcv := newHookReceiver(t, http.StatusNoContent)
	e.createWebhook(t, office, rcv.URL, allEventTypes()...)
	engine := e.engineFor(rcv)
	deliver := func() int {
		e.dispatch(t)
		n, err := engine.RunTenant(t.Context(), fx.ID)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	// Seed the record first, so the later changes find an existing one.
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, personnelBlock(nil))
	deliver()
	before := len(rcv.requests())

	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, map[string]any{"weeklyHours": 30})
	if n := deliver(); n != 1 {
		t.Fatalf("the change of the hours delivered %d events, want 1", n)
	}
	after := rcv.requests()[before:]
	if !strings.Contains(after[0].body, `"type":"employee.updated"`) || !strings.Contains(after[0].body, "weekly_hours") {
		t.Fatalf("the hours event: %s", after[0].body)
	}
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, map[string]any{"personnel": map[string]any{"iban": secretNewIBAN}})
	if n := deliver(); n != 0 {
		t.Errorf("the change of the IBAN delivered %d events", n)
	}
	for _, req := range rcv.requests() {
		for _, secret := range personnelSecrets {
			if strings.Contains(req.body, secret) {
				t.Errorf("an event carries %s: %s", secret, req.body)
			}
		}
		for _, word := range []string{"iban", "tax_id", "social_security", "severely_disabled", "employee_personnel"} {
			if strings.Contains(req.body, word) {
				t.Errorf("an event names %s: %s", word, req.body)
			}
		}
	}
	for _, entity := range []string{"employee_personnel"} {
		for _, source := range webhooksChangeEntities() {
			if source == entity {
				t.Errorf("a change of %s becomes a webhook event", entity)
			}
		}
	}
}

func webhooksChangeEntities() []string {
	var out []string
	for _, et := range webhooks.Catalog() {
		out = append(out, strings.SplitN(et.Type, ".", 2)[0])
	}
	return out
}

// Story: mitarbeiter-erfassung: MCP-Werkzeuge des Büros ohne Personalangaben
func TestMCPToolsOfTheOfficeCarryNoPersonnelValues(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, personnelBlock(nil))
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, office, map[string]any{"personnel": map[string]any{"iban": secretNewIBAN}})

	calls := []struct {
		tool string
		args map[string]any
	}{
		{"list_changes", map[string]any{"limit": 200}},
		{"list_changes", map[string]any{"entity": "employee_personnel"}},
		{"entity_history", map[string]any{"entity": "employee_personnel", "entityId": fx.EmployeeID}},
		{"entity_history", map[string]any{"entity": "employee", "entityId": fx.EmployeeID}},
		{"entity_version", map[string]any{"entity": "employee_personnel", "entityId": fx.EmployeeID, "version": 2}},
		{"entity_version", map[string]any{"entity": "employee_personnel", "entityId": fx.EmployeeID, "version": 2, "compare": 1}},
		{"entity_version", map[string]any{"entity": "employee", "entityId": fx.EmployeeID, "version": 1}},
		{"whoami", map[string]any{}},
		{"dashboard_summary", map[string]any{}},
	}
	for _, c := range calls {
		out, isErr := e.callTool(t, office, c.tool, c.args)
		if isErr {
			t.Fatalf("%s %v failed: %v", c.tool, c.args, out)
		}
		raw, _ := json.Marshal(out)
		for _, secret := range personnelSecrets {
			if strings.Contains(string(raw), secret) {
				t.Errorf("%s %v returns %s", c.tool, c.args, secret)
			}
		}
	}
	version, _ := e.callTool(t, office, "entity_version", map[string]any{"entity": "employee_personnel", "entityId": fx.EmployeeID, "version": 2})
	if fields, _ := version["changedFields"].([]any); len(fields) != 1 || fields[0] != "iban" {
		t.Errorf("the change of the IBAN shows as %v, want iban", version["changedFields"])
	}
}

// The assistant and the MCP tools share the tool table; none of them reads the
// personnel record, so no role can get a value out of it.
func TestNoToolOrAssistantCodeReadsThePersonnelRecord(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		name := filepath.Base(file)
		if !(strings.HasPrefix(name, "tools") || strings.HasPrefix(name, "assistant") || strings.HasPrefix(name, "mcp") || strings.HasPrefix(name, "handlers_assistant")) ||
			strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, word := range []string{"employee_personnel", "Personnel", "personalakte"} {
			if strings.Contains(string(src), word) {
				t.Errorf("%s mentions %s", name, word)
			}
		}
	}
}

func TestPersonnelAuditEventNamesFieldsOnly(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 200, "PUT", "/api/v1/employees/"+fx.EmployeeID, fx.Tokens["office"], personnelBlock(nil))
	_, _, after := e.auditEntry(t, fx.ID, "update", "employee_personnel", fx.EmployeeID)
	if !strings.Contains(after, "iban") || strings.Contains(after, secretIBAN) {
		t.Errorf("audit entry %s", after)
	}
	if found := e.leaks(t, fx.ID, personnelSecrets...); len(found) > 0 {
		t.Errorf("secrets leaked: %v", found)
	}
}
