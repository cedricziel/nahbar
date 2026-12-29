package retention

import (
	"context"
	"testing"
)

// archivedClient adds a client archived today whose last visit and issued
// invoice lie the given number of years back.
func (e *env) archivedClient(t *testing.T, tn tenant, years int) (client, visit, invoice string) {
	t.Helper()
	at := now.AddDate(-years, 0, 0)
	client = e.scalar(t, `INSERT INTO clients (tenant_id, first_name, last_name, birth_date, street, insurance_number, archived_at)
		VALUES ($1,'Klara','Alt','1930-02-03','Hauptstr. 1','B987654321',now()) RETURNING id::text`, tn.id)
	visit = e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end,
			actual_start, actual_end, status, price_cents, notes, signature_data, start_lat)
		VALUES ($1,$2,$3,$4,$5,$5::timestamptz + interval '1 hour',$5,$5::timestamptz + interval '1 hour',
			'completed',3000,'Blutdruck gemessen','data:image/png;base64,AA==',51.2) RETURNING id::text`,
		tn.id, client, tn.employee, tn.service, at)
	e.scalar(t, `INSERT INTO visit_attachments (tenant_id, visit_id, kind, content_type, filename, size_bytes, data)
		VALUES ($1,$2,'photo','image/png','foto.png',1,'\x01') RETURNING id::text`, tn.id, visit)
	e.scalar(t, `INSERT INTO care_proofs (tenant_id, client_id, month, signed_at, signature_data, assignment_entlastung, assignment_verhinderung)
		VALUES ($1,$2,date_trunc('month', $3::timestamptz)::date,now(),'data:image/png;base64,AA==',true,false) RETURNING id::text`,
		tn.id, client, at)
	e.scalar(t, `INSERT INTO client_documents (tenant_id, client_id, kind, content_type, filename, size_bytes, data)
		VALUES ($1,$2,'betreuungsvertrag','application/pdf','vertrag.pdf',4,'%PDF') RETURNING id::text`, tn.id, client)
	invoice = e.scalar(t, `INSERT INTO invoices (tenant_id, number, client_id, period_start, period_end, status,
			subtotal_cents, total_cents, issued_at)
		VALUES ($1,'R-'||left(gen_random_uuid()::text,8),$2,$3::timestamptz::date,$3::timestamptz::date,'issued',3000,3000,$3)
		RETURNING id::text`, tn.id, client, at)
	e.scalar(t, `INSERT INTO invoice_documents (tenant_id, invoice_id, kind, filename, data)
		VALUES ($1,$2,'invoice','rechnung.pdf','%PDF') RETURNING id::text`, tn.id, invoice)
	return client, visit, invoice
}

func (e *env) count(t *testing.T, sql string, args ...any) string {
	t.Helper()
	return e.scalar(t, `SELECT (`+sql+`)::text`, args...)
}

// Story: datenschutz-betroffenenrechte: Pflegefrist abgelaufen
// Story: datenschutz-betroffenenrechte: Alle Fristen abgelaufen
// Story: datenschutz-betroffenenrechte: Andere Mandanten bleiben unberührt
func TestEraseHonoursEachTenantsPeriods(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	e.scalar(t, `UPDATE tenants SET care_record_retention_years=10 WHERE id=$1 RETURNING id::text`, b.id)

	careOver, careVisit, _ := e.archivedClient(t, a, 5)
	allOver, allVisit, allInvoice := e.archivedClient(t, a, 12)
	bCareKept, bVisit, _ := e.archivedClient(t, b, 5)
	active := e.scalar(t, `UPDATE clients SET notes='bleibt' WHERE id=$1 RETURNING id::text`, b.client)

	res, err := Erase(context.Background(), e.app, now)
	if err != nil {
		t.Fatal(err)
	}
	if res.CareRecords < 2 || res.Anonymized < 1 {
		t.Fatalf("result %+v", res)
	}

	if got := e.count(t, `SELECT notes || signature_data FROM visits WHERE id=$1`, careVisit); got != "" {
		t.Errorf("care records kept after the care period: %q", got)
	}
	if got := e.count(t, `SELECT count(*) FROM visit_attachments WHERE visit_id=$1`, careVisit); got != "0" {
		t.Errorf("%s photos kept after the care period", got)
	}
	if got := e.count(t, `SELECT count(*) FROM care_proofs WHERE client_id=$1 AND signature_data <> ''`, careOver); got != "0" {
		t.Errorf("%s monthly signatures kept after the care period", got)
	}
	if got := e.count(t, `SELECT count(*) FROM care_proofs WHERE client_id=$1 AND signed_at IS NOT NULL AND assignment_entlastung`, careOver); got != "1" {
		t.Error("the assignment chosen with the signature is a billing record and must outlive the care period")
	}
	if got := e.count(t, `SELECT last_name || insurance_number || (client_number <> '') || (SELECT count(*) FROM client_documents WHERE client_id=$1) FROM clients WHERE id=$1`, careOver); got != "AltB987654321true1" {
		t.Errorf("identity or documents gone before the billing period ended: %q", got)
	}

	if got := e.count(t, `SELECT first_name || street || insurance_number || client_number || birth_date FROM clients WHERE id=$1`, allOver); got != "Anonymisiert1900-01-01" {
		t.Errorf("client not anonymised: %q", got)
	}
	// Story: pflegegradverlauf: Anonymisierter Kunde
	if got := e.count(t, `SELECT (SELECT count(*) FROM client_care_levels WHERE client_id=$1) || '/' || (SELECT count(*) FROM entity_changes
		WHERE entity='client_care_level' AND COALESCE(after, before) ->> 'client_id' = $1::text)`, allOver); got != "0/0" {
		t.Errorf("care levels / their change log after every period = %s, want none", got)
	}
	if got := e.count(t, `SELECT count(*) FROM client_care_levels WHERE client_id=$1`, careOver); got != "1" {
		t.Errorf("%s care levels before the billing period ended, want 1", got)
	}
	if got := e.count(t, `SELECT count(*) FROM client_documents WHERE client_id=$1`, allOver); got != "0" {
		t.Errorf("%s documents kept after every period", got)
	}
	if got := e.count(t, `SELECT count(*) FROM invoice_documents WHERE invoice_id=$1`, allInvoice); got != "0" {
		t.Errorf("%s invoice documents kept after the billing period", got)
	}
	if got := e.count(t, `SELECT count(*) FROM invoice_documents d JOIN invoices i ON i.id=d.invoice_id WHERE i.client_id=$1`, careOver); got != "1" {
		t.Errorf("%s invoice documents left within the billing period, want 1", got)
	}
	if got := e.count(t, `SELECT (start_lat IS NULL)::text || price_cents FROM visits WHERE id=$1`, allVisit); got != "true3000" {
		t.Errorf("visit after anonymisation: %q", got)
	}
	if got := e.count(t, `SELECT total_cents::text || status FROM invoices WHERE id=$1`, allInvoice); got != "3000issued" {
		t.Errorf("invoice changed: %q", got)
	}

	if got := e.count(t, `SELECT notes FROM visits WHERE id=$1`, bVisit); got != "Blutdruck gemessen" {
		t.Errorf("tenant B's longer care period was ignored: %q", got)
	}
	if got := e.count(t, `SELECT care_records_erased_at IS NULL FROM clients WHERE id=$1`, bCareKept); got != "true" {
		t.Error("tenant B's client was marked as erased")
	}
	if got := e.count(t, `SELECT notes FROM clients WHERE id=$1`, active); got != "bleibt" {
		t.Errorf("an active client changed: %q", got)
	}
	if got := e.count(t, `SELECT count(*) FROM audit_log WHERE tenant_id=$1 AND user_id IS NULL
		AND action IN ('erase_care_records','anonymize')`, a.id); got != "3" {
		t.Errorf("tenant A has %s audit entries of the job, want 3", got)
	}

	again, err := Erase(context.Background(), e.app, now)
	if err != nil {
		t.Fatal(err)
	}
	if got := e.count(t, `SELECT count(*) FROM audit_log WHERE tenant_id=$1 AND user_id IS NULL`, a.id); got != "3" {
		t.Errorf("second run wrote more audit entries (%s); result %+v", got, again)
	}
}

// The end of a frozen invoice's period is set when it is issued. A tenant that
// shortens its period later must not leave the invoice behind without a client
// the job would come back to.
func TestEraseWaitsForFrozenInvoicesAfterThePeriodWasShortened(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	e.scalar(t, `UPDATE tenants SET billing_record_retention_years=10 WHERE id=$1 RETURNING id::text`, tn.id)
	client, _, invoice := e.archivedClient(t, tn, 9)
	e.scalar(t, `UPDATE tenants SET billing_record_retention_years=8 WHERE id=$1 RETURNING id::text`, tn.id)
	name := func() string { return e.count(t, `SELECT first_name FROM clients WHERE id=$1`, client) }
	documents := func() string {
		return e.count(t, `SELECT count(*) FROM invoice_documents WHERE invoice_id=$1`, invoice)
	}

	if _, err := Erase(context.Background(), e.app, now); err != nil {
		t.Fatal(err)
	}
	if name() != "Klara" || documents() != "1" {
		t.Fatalf("client %q with %s frozen invoices, want both kept until the invoice's period ends", name(), documents())
	}
}

func TestEraseAnonymisesArchivedEmployees(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	e.scalar(t, `UPDATE employees SET home_address='Gartenweg 5', archived_at=now(), active=false WHERE id=$1 RETURNING id::text`, tn.employee)
	trip := e.scalar(t, `INSERT INTO trips (tenant_id, employee_id, trip_date, from_label, to_label, distance_km, amount_cents)
		VALUES ($1,$2,$3,'Gartenweg 5','Klara Alt',7.5,225) RETURNING id::text`, tn.id, tn.employee, now.AddDate(-12, 0, 0).Format("2006-01-02"))

	if _, err := Erase(context.Background(), e.app, now); err != nil {
		t.Fatal(err)
	}
	if got := e.count(t, `SELECT first_name || home_address FROM employees WHERE id=$1`, tn.employee); got != "Anonymisiert" {
		t.Errorf("employee not anonymised: %q", got)
	}
	if got := e.count(t, `SELECT from_label || '>' || to_label || ' ' || distance_km || ' ' || amount_cents FROM trips WHERE id=$1`, trip); got != "Wohnung>Kunde 7.5 225" {
		t.Errorf("trip after anonymisation: %q", got)
	}
}

// The handwritten signature is a biometric identifier: once the employee is
// anonymised, the retained payroll row keeps the day it was signed and loses
// the image.
func TestEraseDropsTheSignatureImageOfAnonymisedEmployees(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	e.scalar(t, `UPDATE employees SET archived_at=now(), active=false WHERE id=$1 RETURNING id::text`, tn.employee)
	statement := e.scalar(t, `INSERT INTO travel_statements (tenant_id, employee_id, period_start, period_end, total_km, total_cents,
			status, approved_at, signed_at, signature_data)
		VALUES ($1,$2,$3,$4,7.5,225,'approved',now(),now(),'data:image/png;base64,AAAA') RETURNING id::text`,
		tn.id, tn.employee, now.AddDate(-12, 0, 0).Format("2006-01-02"), now.AddDate(-12, 0, 29).Format("2006-01-02"))

	if _, err := Erase(context.Background(), e.app, now); err != nil {
		t.Fatal(err)
	}
	if got := e.count(t, `SELECT first_name FROM employees WHERE id=$1`, tn.employee); got != "Anonymisiert" {
		t.Fatalf("employee not anonymised: %q", got)
	}
	if got := e.count(t, `SELECT signature_data || '|' || (signed_at IS NOT NULL) FROM travel_statements WHERE id=$1`, statement); got != "|true" {
		t.Errorf("signature after anonymisation: %q, want no image and the signing date kept", got)
	}
}

// Story: einsatz-besonderheit: Löschung mit der Betreuungsdokumentation
func TestEraseClearsTheBesonderheitenWithAuthorAndTime(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	author := e.scalar(t, `INSERT INTO users (tenant_id, name, email, password_hash, role)
		VALUES ($1,'Petra','petra@'||$1||'.test','x','field') RETURNING id::text`, tn.id)
	_, visit, _ := e.archivedClient(t, tn, 5)
	e.scalar(t, `UPDATE visits SET notes='Arztfahrt', notes_by=$2, notes_at=now(),
			team_hint='Arztfahrt', team_hint_by=$2, team_hint_at=now() WHERE id=$1 RETURNING id::text`, visit, author)
	withAuthorInHistory := `SELECT count(*) FROM entity_changes WHERE entity='visit' AND entity_id=$1
		AND (after ->> 'notes_by' IS NOT NULL OR after ->> 'team_hint_by' IS NOT NULL)`
	if got := e.count(t, withAuthorInHistory, visit); got == "0" {
		t.Fatal("the history of the visit does not show the author before the erasure")
	}

	if _, err := Erase(context.Background(), e.app, now); err != nil {
		t.Fatal(err)
	}

	got := e.count(t, `SELECT notes || coalesce(notes_by::text, '') || coalesce(notes_at::text, '')
		|| team_hint || coalesce(team_hint_by::text, '') || coalesce(team_hint_at::text, '') FROM visits WHERE id=$1`, visit)
	if got != "" {
		t.Errorf("Besonderheiten of the visit after the erasure: %q", got)
	}
	if got := e.count(t, withAuthorInHistory, visit); got != "0" {
		t.Errorf("%s history entries of the visit still name the author", got)
	}
}
