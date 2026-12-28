package api

import (
	"fmt"
	"testing"
	"time"
)

// mdEnv drives the master data tests through the shared integration
// environment. Roles resolve to the tokens of two isolated tenants.
type mdEnv struct {
	*itEnv
	t         *testing.T
	fx, other tenantFx
}

type mdResp struct {
	Status int
	Body   map[string]any
}

func newMDEnv(t *testing.T) *mdEnv {
	t.Helper()
	env := newEnv(t)
	return &mdEnv{itEnv: env, t: t, fx: env.newTenant(t), other: env.newTenant(t)}
}

func (e *mdEnv) do(method, path, who string, body any) mdResp {
	e.t.Helper()
	token := ""
	switch who {
	case mdOtherTeam:
		token = e.other.Tokens["office"]
	case "":
	default:
		token = e.fx.Tokens[who]
	}
	status, out := e.call(e.t, method, path, token, body)
	if out == nil {
		out = map[string]any{}
	}
	return mdResp{Status: status, Body: out}
}

func (r mdResp) want(t *testing.T, status int) mdResp {
	t.Helper()
	if r.Status != status {
		t.Fatalf("status %d, want %d: %v", r.Status, status, r.Body)
	}
	return r
}

func (r mdResp) field(t *testing.T, name string) {
	t.Helper()
	fields, _ := r.Body["fields"].(map[string]any)
	if _, ok := fields[name]; !ok {
		t.Fatalf("no field error for %q: %v", name, r.Body)
	}
}

const (
	mdOffice    = "office"
	mdPDL       = "pdl"
	mdField     = "field"
	mdOtherTeam = "other-tenant"
)

func mdUnique(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano()%1_000_000_000)
}

func mdServicePayload(code string, price int) map[string]any {
	return map[string]any{"code": code, "name": "Testleistung " + code, "category": "einzelbetreuung", "unit": "hour", "priceCents": price, "active": true}
}

func mdClientPayload(payerID string) map[string]any {
	return map[string]any{
		"firstName": "Erika", "lastName": mdUnique("Muster"), "birthDate": "1940-05-17", "careLevel": 3,
		"street": "Bilker Allee 12", "zip": "40217", "city": "Düsseldorf", "phone": "0211 123456",
		"payerId": payerID, "billingMode": "assignment", "assignmentSigned": true, "assignmentValidFrom": "2020-01-01",
		"budgetCents": 13100, "verhinderungBudgetCents": 161200, "status": "active", "startDate": "2020-01-01",
		"contacts": []map[string]any{{"name": "Hans Muster", "relation": "Sohn", "phone": "0171 1", "email": "hans@example.de", "authorized": true}},
	}
}

func mdEmployeePayload() map[string]any {
	return map[string]any{
		"firstName": "Lena", "lastName": mdUnique("Test"), "email": "lena@example.de", "employmentType": "part_time",
		"weeklyHours": 20, "vacationDays": 28, "vacationCarryover": 2, "team": "Team A", "location": "Düsseldorf",
		"active": true, "qualifications": []map[string]any{{"name": "Erste Hilfe", "validUntil": "2027-06-30"}},
	}
}

// Story: kundenverwaltung: Individuelles Budget setzen
// Story: kundenverwaltung: Abtretung ohne Erklärung
func TestClientValidationAndAccess(t *testing.T) {
	e := newMDEnv(t)
	payer := e.fx.PayerID

	created := e.do("POST", "/api/v1/clients", mdOffice, mdClientPayload(payer)).want(t, 201)
	id := created.Body["id"].(string)

	broken := mdClientPayload(payer)
	broken["lastName"] = " "
	broken["careLevel"] = 6
	broken["birthDate"] = ""
	broken["status"] = "weird"
	broken["zip"] = "12"
	broken["budgetCents"] = -5
	resp := e.do("POST", "/api/v1/clients", mdOffice, broken).want(t, 422)
	for _, f := range []string{"lastName", "careLevel", "birthDate", "status", "zip", "budgetCents"} {
		resp.field(t, f)
	}
	if resp.Body["error"] == nil {
		t.Fatal("422 without message")
	}

	unsigned := mdClientPayload(payer)
	unsigned["assignmentSigned"] = false
	e.do("POST", "/api/v1/clients", mdOffice, unsigned).want(t, 422).field(t, "assignmentSigned")
	noPayer := mdClientPayload(payer)
	noPayer["payerId"] = nil
	e.do("POST", "/api/v1/clients", mdOffice, noPayer).want(t, 422).field(t, "payerId")
	badContact := mdClientPayload(payer)
	badContact["contacts"] = []map[string]any{{"name": "", "relation": "Sohn", "email": "kaputt"}}
	cr := e.do("POST", "/api/v1/clients", mdOffice, badContact).want(t, 422)
	cr.field(t, "contacts[0].name")
	cr.field(t, "contacts[0].email")

	// Without an own amount, or with 0, the client follows the legal amounts.
	noBudget := mdClientPayload(payer)
	delete(noBudget, "budgetCents")
	zero := mdClientPayload(payer)
	zero["budgetCents"], zero["verhinderungBudgetCents"] = 0, 0
	if got := e.do("POST", "/api/v1/clients", mdOffice, zero).want(t, 201); got.Body["budgetCents"] != nil || got.Body["verhinderungBudgetCents"] != nil {
		t.Fatalf("0 is stored as an own amount: %v", got.Body)
	}
	got := e.do("POST", "/api/v1/clients", mdOffice, noBudget).want(t, 201)
	if got.Body["budgetCents"] != nil || got.Body["budget"].(map[string]any)["monthlyRateCents"].(float64) != 13100 {
		t.Fatalf("default budget: %v", got.Body)
	}

	// Edit an existing client including contacts and budget.
	edit := mdClientPayload(payer)
	edit["lastName"] = "Geändert"
	edit["budgetCents"] = 16000
	edit["careLevel"] = 4
	edit["contacts"] = []map[string]any{}
	updated := e.do("PUT", "/api/v1/clients/"+id, mdPDL, edit).want(t, 200)
	if updated.Body["lastName"] != "Geändert" || updated.Body["budgetCents"].(float64) != 16000 || updated.Body["careLevel"].(float64) != 4 {
		t.Fatalf("update: %v", updated.Body)
	}
	e.do("PUT", "/api/v1/clients/"+id, mdOffice, broken).want(t, 422)

	// Access control.
	e.do("POST", "/api/v1/clients", mdField, mdClientPayload(payer)).want(t, 403)
	e.do("PUT", "/api/v1/clients/"+id, mdField, edit).want(t, 403)
	e.do("GET", "/api/v1/clients/"+id, mdField, nil).want(t, 403)
	e.do("GET", "/api/v1/clients/"+id, mdOtherTeam, nil).want(t, 404)
	e.do("PUT", "/api/v1/clients/"+id, mdOtherTeam, mdClientPayload(e.other.PayerID)).want(t, 404)
	e.do("GET", "/api/v1/clients/not-a-uuid", mdOffice, nil).want(t, 400)
	e.do("PUT", "/api/v1/clients/not-a-uuid", mdOffice, edit).want(t, 404)
	for _, item := range e.do("GET", "/api/v1/clients?query=Ge%C3%A4ndert", mdOtherTeam, nil).want(t, 200).Body["items"].([]any) {
		if item.(map[string]any)["id"] == id {
			t.Fatal("client leaked into another tenant")
		}
	}
}

// Story: mitarbeiterverwaltung: Monats-Sollwert berechnen
func TestEmployeeValidationAndAccess(t *testing.T) {
	e := newMDEnv(t)
	// Employed all month, so the target is not pro-rated.
	payload := mdEmployeePayload()
	payload["startDate"] = "2020-01-01"
	// No carry-over: after its cutoff the remaining days would depend on the date.
	payload["vacationCarryover"] = 0
	created := e.do("POST", "/api/v1/employees", mdOffice, payload).want(t, 201)
	id := created.Body["id"].(string)
	if created.Body["targetHours"].(float64) != 86.6 || created.Body["vacationRemaining"].(float64) != 28 {
		t.Fatalf("derived values: %v", created.Body)
	}

	broken := mdEmployeePayload()
	broken["firstName"] = ""
	broken["employmentType"] = "freelance"
	broken["weeklyHours"] = 61
	broken["vacationDays"] = -1
	broken["vacationCarryover"] = 99
	broken["email"] = "kaputt"
	broken["startDate"] = "kein-datum"
	broken["qualifications"] = []map[string]any{{"name": "", "validUntil": "morgen"}}
	resp := e.do("POST", "/api/v1/employees", mdOffice, broken).want(t, 422)
	for _, f := range []string{"firstName", "employmentType", "weeklyHours", "vacationDays", "vacationCarryover", "email", "startDate", "qualifications[0].name", "qualifications[0].validUntil"} {
		resp.field(t, f)
	}

	noHours := mdEmployeePayload()
	noHours["weeklyHours"] = 0
	e.do("POST", "/api/v1/employees", mdOffice, noHours).want(t, 422).field(t, "weeklyHours")
	honorary := mdEmployeePayload()
	honorary["employmentType"] = "honorary"
	honorary["weeklyHours"] = 0
	e.do("POST", "/api/v1/employees", mdOffice, honorary).want(t, 201)

	edit := mdEmployeePayload()
	edit["weeklyHours"] = 30
	edit["active"] = false
	edit["vacationDays"] = 30
	updated := e.do("PUT", "/api/v1/employees/"+id, mdPDL, edit).want(t, 200)
	if updated.Body["weeklyHours"].(float64) != 30 || updated.Body["active"] != false {
		t.Fatalf("update: %v", updated.Body)
	}
	e.do("PUT", "/api/v1/employees/"+id, mdOffice, broken).want(t, 422)

	e.do("POST", "/api/v1/employees", mdField, mdEmployeePayload()).want(t, 403)
	e.do("PUT", "/api/v1/employees/"+id, mdField, edit).want(t, 403)
	e.do("GET", "/api/v1/employees/"+id, mdField, nil).want(t, 403)
	e.do("GET", "/api/v1/employees/"+id, mdOtherTeam, nil).want(t, 404)
	e.do("PUT", "/api/v1/employees/"+id, mdOtherTeam, edit).want(t, 404)
	e.do("PUT", "/api/v1/employees/not-a-uuid", mdOffice, edit).want(t, 404)
}

func TestClientUpdateValidatesPayerChangeAndAuditsPriorValues(t *testing.T) {
	e := newMDEnv(t)
	payload := mdClientPayload(e.fx.PayerID)
	payload["endDate"] = "2030-12-31"
	id := e.do("POST", "/api/v1/clients", mdOffice, payload).want(t, 201).Body["id"].(string)

	foreign := mdClientPayload(e.other.PayerID)
	e.do("PUT", "/api/v1/clients/"+id, mdOffice, foreign).want(t, 422).field(t, "payerId")

	payload["endDate"] = "2031-01-31"
	e.do("PUT", "/api/v1/clients/"+id, mdOffice, payload).want(t, 200)
	prior := e.scalar(t, `SELECT before->>'endDate' FROM audit_log WHERE entity='client' AND entity_id=$1 AND action='update' ORDER BY created_at DESC LIMIT 1`, id)
	if prior != "2030-12-31" {
		t.Fatalf("audit before.endDate = %q, want 2030-12-31", prior)
	}
}

func TestClientPartialUpdateKeepsOwnBudgetAndMissingPayer(t *testing.T) {
	e := newMDEnv(t)
	id := e.do("POST", "/api/v1/clients", mdOffice, mdClientPayload(e.fx.PayerID)).want(t, 201).Body["id"].(string)
	got := e.do("PUT", "/api/v1/clients/"+id, mdOffice, map[string]any{"budgetCents": 16000}).want(t, 200)
	got = e.do("PUT", "/api/v1/clients/"+id, mdOffice, map[string]any{"notes": "eigener Betrag"}).want(t, 200)
	if got.Body["budgetCents"].(float64) != 16000 {
		t.Fatalf("partial update changed the own budget to %v", got.Body["budgetCents"])
	}
	// 0 is no own amount: the client follows the legal Entlastungsbetrag.
	got = e.do("PUT", "/api/v1/clients/"+id, mdOffice, map[string]any{"budgetCents": 0}).want(t, 200)
	if got.Body["budgetCents"] != nil {
		t.Fatalf("explicit zero budget became %v", got.Body["budgetCents"])
	}

	e.exec(t, `UPDATE clients SET payer_id=NULL, billing_mode='private' WHERE id=$1`, id)
	got = e.do("PUT", "/api/v1/clients/"+id, mdOffice, map[string]any{"notes": "ohne Kostenträger"}).want(t, 200)
	if got.Body["notes"] != "ohne Kostenträger" || e.scalar(t, `SELECT COALESCE(payer_id::text,'null') FROM clients WHERE id=$1`, id) != "null" {
		t.Fatalf("client without payer after update: %v", got.Body)
	}
}
