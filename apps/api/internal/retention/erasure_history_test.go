package retention

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/erasure"
)

// The erasure of a client or employee must take the change history with it:
// the history keeps the full state of every row it ever saw, so a name that the
// erasure removed from the table would otherwise live on there. These tests run
// the steps through erasure.Execute and erasure.ProcessDue and read the history
// the way a reader of the database would.

// Markers that appear in the fixtures only once, so a hit in the history is a leak.
const (
	mName      = "Hedwig"
	mLastName  = "Zellerbach"
	mEmail     = "hedwig.zellerbach@example.test"
	mPhone     = "0211-555-0101"
	mStreet    = "Rosenweg 9"
	mNotes     = "Notiz-Zellerbach"
	mContact   = "Tochter-Zellerbach"
	mAssignNot = "Schluessel-Zellerbach"
	mVisitNote = "Blutdruck-Zellerbach"
	mPhoto     = "foto-zellerbach.png"
	mDocument  = "vertrag-zellerbach.pdf"
	mAbsence   = "Arzttermin-Zellerbach"
	mHome      = "Gartenweg 5"
	mUserName  = "Zellerbach Login"
)

// leaks counts the history entries of the tenant that name the marker in a
// state or as the actor.
func (e *env) leaks(t *testing.T, tn tenant, marker string) string {
	t.Helper()
	return e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1
		AND (coalesce(before::text,'') || coalesce(after::text,'') || coalesce(actor_name,'')) LIKE '%' || $2 || '%'`, tn.id, marker)
}

func (e *env) entries(t *testing.T, tn tenant, entity string, ids ...string) string {
	t.Helper()
	return e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE tenant_id=$1 AND entity=$2 AND entity_id::text = ANY($3)`, tn.id, entity, ids)
}

// execAs runs the statement as the given user, so the history names them as the actor.
func (e *env) execAs(t *testing.T, tn tenant, userID, sql string, args ...any) {
	t.Helper()
	ctx := context.Background()
	tx, err := e.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true), set_config('app.channel', 'app', true)`, tn.id, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, sql, args...); err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
}

// erase runs one erasure step the way the API and the retention job do: a
// plan at the given time, then Execute for a first request or ProcessDue for a
// later run, in one tenant transaction of the application role.
func (e *env) erase(t *testing.T, tn tenant, kind erasure.Kind, id string, at time.Time, execute bool) []string {
	t.Helper()
	var steps []string
	e.inTenant(t, tn.id, func(tx pgx.Tx) {
		ctx := context.Background()
		plan, err := erasure.Preview(ctx, tx, tn.id, kind, id, at)
		if err != nil {
			t.Fatal(err)
		}
		if execute {
			steps, err = erasure.Execute(ctx, tx, tn.id, plan, erasure.Actor{}, at)
		} else {
			steps, err = erasure.ProcessDue(ctx, tx, tn.id, plan, erasure.Actor{}, at)
		}
		if err != nil {
			t.Fatal(err)
		}
	})
	return steps
}

func (e *env) wantGone(t *testing.T, tn tenant, step string, markers ...string) {
	t.Helper()
	for _, m := range markers {
		if got := e.leaks(t, tn, m); got != "0" {
			t.Errorf("after %s %q is still in %s history entries", step, m, got)
		}
	}
}

func (e *env) wantKept(t *testing.T, tn tenant, step string, markers ...string) {
	t.Helper()
	for _, m := range markers {
		if got := e.leaks(t, tn, m); got == "0" {
			t.Errorf("after %s %q is gone from the history although the step did not clear it", step, m)
		}
	}
}

// loginOf adds a login for the client or employee and lets it change the record
// and a service type, so the history holds its name as the actor of a change
// that survives the erasure.
func (e *env) loginOf(t *testing.T, tn tenant, column, id, role string) string {
	t.Helper()
	user := e.scalar(t, `INSERT INTO users (tenant_id, email, name, role, `+column+`)
		VALUES ($1,$2,$3,$4,$5) RETURNING id::text`, tn.id, mEmail, mUserName, role, id)
	table := map[string]string{"client_id": "clients", "employee_id": "employees"}[column]
	e.execAs(t, tn, user, `UPDATE `+table+` SET phone=$2 WHERE id=$1`, id, mPhone+"-9")
	e.execAs(t, tn, user, `UPDATE service_types SET name=name || '+' WHERE id=$1`, tn.service)
	return user
}

func TestErasingARecordWithoutEvidenceDeletesItsHistory(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	client := e.scalar(t, `INSERT INTO clients (tenant_id, first_name, last_name, birth_date, street, phone, notes, contacts)
		VALUES ($1,$2,$3,'1941-04-05',$4,$5,$6,$7::jsonb) RETURNING id::text`,
		tn.id, mName, mLastName, mStreet, mPhone, mNotes, `[{"name":"`+mContact+`"}]`)
	assignment := e.scalar(t, `INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time,
			valid_from, active, notes) VALUES ($1,$2,$3,$4,1,'08:00','09:00','2030-01-01',false,$5) RETURNING id::text`,
		tn.id, client, tn.employee, tn.service, mAssignNot)
	visit := e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, notes)
		VALUES ($1,$2,$3,$4,$5,$5::timestamptz + interval '1 hour','cancelled',$6) RETURNING id::text`,
		tn.id, client, tn.employee, tn.service, days(30), mVisitNote)
	attachment := e.scalar(t, `INSERT INTO visit_attachments (tenant_id, visit_id, kind, content_type, filename, size_bytes, data)
		VALUES ($1,$2,'photo','image/png',$3,1,'\x01') RETURNING id::text`, tn.id, visit, mPhoto)
	document := e.scalar(t, `INSERT INTO client_documents (tenant_id, client_id, kind, content_type, filename, size_bytes, data)
		VALUES ($1,$2,'betreuungsvertrag','application/pdf',$3,4,'%PDF') RETURNING id::text`, tn.id, client, mDocument)
	invoice := e.scalar(t, `INSERT INTO invoices (tenant_id, number, client_id, period_start, period_end, status, subtotal_cents, total_cents)
		VALUES ($1,'E-'||left(gen_random_uuid()::text,8),$2,'2030-01-01','2030-01-31','draft',3000,3000) RETURNING id::text`, tn.id, client)
	line := e.scalar(t, `INSERT INTO invoice_lines (tenant_id, invoice_id, description) VALUES ($1,$2,$3) RETURNING id::text`,
		tn.id, invoice, "Pflege "+mLastName)
	user := e.loginOf(t, tn, "client_id", client, "client")
	e.execAs(t, tn, user, `UPDATE clients SET notes=notes || ' ' || $2 WHERE id=$1`, client, mNotes)

	steps := e.erase(t, tn, erasure.Client, client, now, true)
	if len(steps) != 1 || steps[0] != erasure.ActionDelete {
		t.Fatalf("steps %v, want a plain deletion", steps)
	}

	for entity, id := range map[string]string{"client": client, "assignment": assignment, "visit": visit,
		"visit_attachment": attachment, "client_document": document, "invoice": invoice, "invoice_line": line} {
		if got := e.entries(t, tn, entity, id); got != "0" {
			t.Errorf("history entries of the deleted %s remain: %s", entity, got)
		}
	}
	e.wantGone(t, tn, "the deletion", mName, mLastName, mEmail, mPhone, mStreet, mNotes, mContact, mAssignNot, mVisitNote, mPhoto, mDocument, mUserName)
	if got := e.scalar(t, `SELECT count(*)::text FROM entity_versions WHERE tenant_id=$1 AND entity_id=$2`, tn.id, client); got != "1" {
		t.Errorf("the version counter of the deleted client is gone (%s rows): a deleted id must not be reused", got)
	}
	if got := e.scalar(t, `SELECT string_agg(DISTINCT actor_name, ',') FROM entity_changes WHERE tenant_id=$1 AND actor_user_id=$2`, tn.id, user); got != "Gelöscht" {
		t.Errorf("the changes of the erased person's login name %q as the actor, want the pseudonym Gelöscht", got)
	}
}

func TestArchivingAClientScrubsOnlyWhatItCleared(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	client := e.scalar(t, `INSERT INTO clients (tenant_id, first_name, last_name, birth_date, street, phone, email, notes, contacts)
		VALUES ($1,$2,$3,'1941-04-05',$4,$5,$6,$7,$8::jsonb) RETURNING id::text`,
		tn.id, mName, mLastName, mStreet, mPhone, mEmail, mNotes, `[{"name":"`+mContact+`"}]`)
	e.scalar(t, `INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time,
			valid_from, active, notes) VALUES ($1,$2,$3,$4,1,'08:00','09:00','2030-01-01',false,$5) RETURNING id::text`,
		tn.id, client, tn.employee, tn.service, mAssignNot)
	visit := e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end,
			actual_start, actual_end, status, price_cents, notes, photo_urls, voice_note_url)
		VALUES ($1,$2,$3,$4,$5,$5::timestamptz + interval '1 hour',$5,$5::timestamptz + interval '1 hour','completed',3000,$6,$7::jsonb,'/files/memo-zellerbach')
		RETURNING id::text`, tn.id, client, tn.employee, tn.service, days(30), mVisitNote, `["/files/`+mPhoto+`"]`)
	attachment := e.scalar(t, `INSERT INTO visit_attachments (tenant_id, visit_id, kind, content_type, filename, size_bytes, data)
		VALUES ($1,$2,'photo','image/png',$3,1,'\x01') RETURNING id::text`, tn.id, visit, mPhoto)
	document := e.scalar(t, `INSERT INTO client_documents (tenant_id, client_id, kind, content_type, filename, size_bytes, data)
		VALUES ($1,$2,'betreuungsvertrag','application/pdf',$3,4,'%PDF') RETURNING id::text`, tn.id, client, mDocument)
	e.scalar(t, `INSERT INTO invoices (tenant_id, number, client_id, period_start, period_end, status, subtotal_cents, total_cents, issued_at)
		VALUES ($1,'E-'||left(gen_random_uuid()::text,8),$2,$3::date,$3::date,'issued',3000,3000,$3) RETURNING id::text`, tn.id, client, days(30))
	draft := e.scalar(t, `INSERT INTO invoices (tenant_id, number, client_id, period_start, period_end, status, subtotal_cents, total_cents)
		VALUES ($1,'E-'||left(gen_random_uuid()::text,8),$2,'2030-02-01','2030-02-28','draft',3000,3000) RETURNING id::text`, tn.id, client)
	user := e.loginOf(t, tn, "client_id", client, "client")

	// Archiving: contact data, notes and logins go, the identity and the care records stay.
	steps := e.erase(t, tn, erasure.Client, client, now, true)
	if len(steps) != 1 || steps[0] != erasure.ActionArchive {
		t.Fatalf("steps %v, want archiving only", steps)
	}
	e.wantGone(t, tn, "archiving", mPhone, mEmail, mNotes, mContact, mAssignNot, mUserName)
	e.wantKept(t, tn, "archiving", mName, mLastName, mStreet, mVisitNote, mPhoto, mDocument)
	if got := e.entries(t, tn, "invoice", draft); got != "0" {
		t.Errorf("the history of the deleted draft invoice remains: %s entries", got)
	}
	if got := e.scalar(t, `SELECT string_agg(DISTINCT actor_name, ',') FROM entity_changes WHERE tenant_id=$1 AND actor_user_id=$2`, tn.id, user); got != "Gelöscht" {
		t.Errorf("the login's changes name %q as the actor, want the pseudonym Gelöscht", got)
	}

	// The care period is over, the billing period is not: care records go.
	later := now.AddDate(4, 0, 0)
	if steps := e.erase(t, tn, erasure.Client, client, later, false); len(steps) != 1 || steps[0] != erasure.ActionCareRecords {
		t.Fatalf("steps %v, want the care records only", steps)
	}
	e.wantGone(t, tn, "erasing the care records", mVisitNote, mPhoto)
	e.wantKept(t, tn, "erasing the care records", mName, mLastName, mStreet, mDocument)
	if got := e.entries(t, tn, "visit_attachment", attachment); got != "0" {
		t.Errorf("the history of the deleted photo remains: %s entries", got)
	}

	// Every period is over: the identity goes.
	much := now.AddDate(12, 0, 0)
	if steps := e.erase(t, tn, erasure.Client, client, much, false); len(steps) != 1 || steps[0] != erasure.ActionAnonymize {
		t.Fatalf("steps %v, want anonymisation", steps)
	}
	e.wantGone(t, tn, "anonymisation", mName, mLastName, mStreet, mDocument)
	if got := e.entries(t, tn, "client_document", document); got != "0" {
		t.Errorf("the history of the deleted contract remains: %s entries", got)
	}
	if got := e.entries(t, tn, "client", client); got == "0" {
		t.Error("anonymisation removed the whole history of the client, which is kept without the personal fields")
	}
}

func TestErasingAnEmployeeScrubsTheHistoryToo(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	e.scalar(t, `UPDATE employees SET first_name=$2, last_name=$3, email=$4, phone=$5, home_address=$6, location='Neuss' WHERE id=$1 RETURNING id::text`,
		tn.employee, mName, mLastName, mEmail, mPhone, mHome)
	absence := e.scalar(t, `INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, status, note)
		VALUES ($1,$2,'sick',$3::date,$3::date,'approved',$4) RETURNING id::text`, tn.id, tn.employee, days(30), mAbsence)
	trip := e.scalar(t, `INSERT INTO trips (tenant_id, employee_id, trip_date, from_label, to_label, distance_km, amount_cents)
		VALUES ($1,$2,$3::date,$4,$5,7.5,225) RETURNING id::text`, tn.id, tn.employee, days(30), mHome, mStreet)
	user := e.loginOf(t, tn, "employee_id", tn.employee, "field")

	steps := e.erase(t, tn, erasure.Employee, tn.employee, now, true)
	if len(steps) != 1 || steps[0] != erasure.ActionArchive {
		t.Fatalf("steps %v, want archiving only", steps)
	}
	e.wantGone(t, tn, "archiving the employee", mEmail, mPhone, mAbsence, mUserName)
	e.wantKept(t, tn, "archiving the employee", mName, mLastName, mHome, mStreet)
	if got := e.scalar(t, `SELECT string_agg(DISTINCT actor_name, ',') FROM entity_changes WHERE tenant_id=$1 AND actor_user_id=$2`, tn.id, user); got != "Gelöscht" {
		t.Errorf("the login's changes name %q as the actor, want the pseudonym Gelöscht", got)
	}

	much := now.AddDate(12, 0, 0)
	if steps := e.erase(t, tn, erasure.Employee, tn.employee, much, false); len(steps) != 1 || steps[0] != erasure.ActionAnonymize {
		t.Fatalf("steps %v, want anonymisation", steps)
	}
	e.wantGone(t, tn, "anonymising the employee", mName, mLastName, mHome, mStreet)
	if got := e.scalar(t, `SELECT coalesce(string_agg(coalesce(before->>'from_label','-') || '>' || coalesce(before->>'to_label','-')
			|| '|' || (after->>'from_label') || '>' || (after->>'to_label'), ',' ORDER BY version), '')
		FROM entity_changes WHERE tenant_id=$1 AND entity='trip' AND entity_id=$2`, tn.id, trip); got != "->-|Wohnung>Kunde,Wohnung>Kunde|Wohnung>Kunde" {
		t.Errorf("the history of the trip reads %q after anonymisation", got)
	}
	if got := e.entries(t, tn, "absence", absence); got == "0" {
		t.Error("anonymisation removed the history of the absence, which stays without its note")
	}
}

// A work day is payroll evidence: the erasure of its employee archives instead
// of deleting, and the work day, which names no person, stays.
func TestErasingAnEmployeeKeepsTheirWorkDays(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	workDay := e.scalar(t, `INSERT INTO work_days (tenant_id, employee_id, started_at, ended_at, start_place)
		VALUES ($1,$2,$3,$3::timestamptz + interval '8 hours','home') RETURNING id::text`, tn.id, tn.employee, days(30))

	steps := e.erase(t, tn, erasure.Employee, tn.employee, now, true)
	if len(steps) != 1 || steps[0] != erasure.ActionArchive {
		t.Fatalf("steps %v, want archiving only", steps)
	}
	if got := e.entries(t, tn, "work_day", workDay); got == "0" {
		t.Error("the erasure removed the history of the work day, which is kept as payroll evidence")
	}
}

func TestErasingAnEmployeeWithoutEvidenceDeletesTheirHistory(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	e.scalar(t, `UPDATE employees SET first_name=$2, last_name=$3, email=$4 WHERE id=$1 RETURNING id::text`, tn.employee, mName, mLastName, mEmail)
	assignment := e.scalar(t, `INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday, start_time, end_time,
			valid_from, active, notes) VALUES ($1,$2,$3,$4,1,'08:00','09:00','2030-01-01',false,$5) RETURNING id::text`,
		tn.id, tn.client, tn.employee, tn.service, mAssignNot)
	visit := e.scalar(t, `INSERT INTO visits (tenant_id, client_id, employee_id, service_type_id, planned_start, planned_end, status, notes)
		VALUES ($1,$2,$3,$4,$5,$5::timestamptz + interval '1 hour','cancelled',$6) RETURNING id::text`,
		tn.id, tn.client, tn.employee, tn.service, days(30), mVisitNote)
	user := e.loginOf(t, tn, "employee_id", tn.employee, "field")

	steps := e.erase(t, tn, erasure.Employee, tn.employee, now, true)
	if len(steps) != 1 || steps[0] != erasure.ActionDelete {
		t.Fatalf("steps %v, want a plain deletion", steps)
	}
	for entity, id := range map[string]string{"employee": tn.employee, "assignment": assignment, "visit": visit} {
		if got := e.entries(t, tn, entity, id); got != "0" {
			t.Errorf("history entries of the deleted %s remain: %s", entity, got)
		}
	}
	e.wantGone(t, tn, "the deletion", mName, mLastName, mEmail, mUserName, mAssignNot, mVisitNote)
	if got := e.scalar(t, `SELECT string_agg(DISTINCT actor_name, ',') FROM entity_changes WHERE tenant_id=$1 AND actor_user_id=$2`, tn.id, user); got != "Gelöscht" {
		t.Errorf("the login's changes name %q as the actor, want the pseudonym Gelöscht", got)
	}
}

// careLevelAudit logs a care level of the client that still exists and one
// deleted before, and returns how many of these entries still hold data.
func (e *env) careLevelAudit(t *testing.T, tn tenant, client string) func() string {
	t.Helper()
	e.scalar(t, `WITH logged AS (
		INSERT INTO audit_log (tenant_id, action, entity, entity_id, before, after)
		SELECT $1::uuid, 'update', 'client_care_level', l.id, '{"careLevel":2}'::jsonb, jsonb_build_object('clientId', $2::text, 'careLevel', 3)
		FROM client_care_levels l WHERE l.client_id=$2::uuid
		UNION ALL SELECT $1::uuid, 'delete', 'client_care_level', gen_random_uuid(), jsonb_build_object('clientId', $2::text, 'careLevel', 4), NULL
		RETURNING 1) SELECT count(*)::text FROM logged`, tn.id, client)
	var ids []string
	e.inTenant(t, tn.id, func(tx pgx.Tx) {
		rows, err := tx.Query(context.Background(), `SELECT id::text FROM audit_log WHERE entity='client_care_level' AND COALESCE(after, before) ->> 'clientId' = $1`, client)
		if err == nil {
			ids, err = pgx.CollectRows(rows, pgx.RowTo[string])
		}
		if err != nil || len(ids) != 2 {
			t.Fatalf("logged care levels %v (%v), want 2", ids, err)
		}
	})
	return func() string {
		return e.scalar(t, `SELECT count(*)::text FROM audit_log WHERE id::text = ANY($1) AND (before IS NOT NULL OR after IS NOT NULL)`, ids)
	}
}

func TestErasingAClientEmptiesTheAuditOfItsCareLevels(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	anonymised, _, _ := e.archivedClient(t, tn, 12)
	newClient := func() string {
		return e.scalar(t, `INSERT INTO clients (tenant_id, first_name, last_name, birth_date, care_level)
			VALUES ($1,'Ohne','Belege','1940-01-01',3) RETURNING id::text`, tn.id)
	}
	deleted, untouched := newClient(), newClient()
	left := map[string]func() string{}
	for _, client := range []string{anonymised, deleted, untouched} {
		left[client] = e.careLevelAudit(t, tn, client)
	}
	if steps := e.erase(t, tn, erasure.Client, anonymised, now, false); !slices.Contains(steps, erasure.ActionAnonymize) {
		t.Fatalf("steps %v, want anonymisation", steps)
	}
	if steps := e.erase(t, tn, erasure.Client, deleted, now, true); !slices.Contains(steps, erasure.ActionDelete) {
		t.Fatalf("steps %v, want deletion", steps)
	}
	for client, want := range map[string]string{anonymised: "0", deleted: "0", untouched: "2"} {
		if got := left[client](); got != want {
			t.Errorf("care level audit entries with data = %s, want %s (anonymised %v, deleted %v)", got, want, client == anonymised, client == deleted)
		}
	}
}
