// Package erasure deletes, archives and anonymises clients and employees
// (Art. 17 DSGVO) while keeping what retention law requires.
//
// A record without evidence (no issued invoice, no documented visit, trip,
// travel statement or absence) is deleted. Any other record is archived:
// data without a retention duty goes at once, the login is blocked and
// pseudonymised, and the record leaves lists and planning. Care records
// (visit notes, signatures, photos, voice memos) go when the tenant's care
// period is over, the identity when every period is over. Invoices and
// amounts always stay.
//
// Every function works on the caller's transaction, which must carry the
// tenant context so row-level security applies.
package erasure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"matthias/api/internal/zone"
)

type Kind string

const (
	Client   Kind = "client"
	Employee Kind = "employee"
)

// Table is the master data table of the kind.
func (k Kind) Table() string {
	if k == Employee {
		return "employees"
	}
	return "clients"
}

// Modes of an erasure.
const (
	ModeDelete  = "delete"
	ModeArchive = "archive"
)

// Blockers that stop an erasure.
const (
	BlockPlannedVisits   = "planned_visits"
	BlockOpenAssignments = "open_assignments"
	BlockArchived        = "archived"
)

// Audit actions of data subject requests. Their entries carry no personal
// data, so anonymisation leaves them intact.
const (
	ActionDelete      = "erase_delete"
	ActionArchive     = "erase_archive"
	ActionCareRecords = "erase_care_records"
	ActionAnonymize   = "anonymize"
	ActionExport      = "export_personal_data"
)

var ownActions = []string{ActionDelete, ActionArchive, ActionCareRecords, ActionAnonymize, ActionExport}

const (
	anonymousFirstName = "Anonymisiert"
	anonymousBirthDate = "1900-01-01"
)

var ErrNotFound = errors.New("not found")

// DB is what the package needs from a transaction.
type DB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Plan says what an erasure of the record would do. Retained-until dates
// are the last day a kind of record must be kept; nil means there is
// nothing of that kind to keep.
type Plan struct {
	Kind                Kind       `json:"kind"`
	ID                  string     `json:"id"`
	Name                string     `json:"name"`
	Mode                string     `json:"mode"`
	Blockers            []string   `json:"blockers"`
	CareRecordsUntil    *string    `json:"careRecordsUntil"`
	BillingRecordsUntil *string    `json:"billingRecordsUntil"`
	ArchivedAt          *time.Time `json:"archivedAt"`
	CareRecordsErasedAt *time.Time `json:"careRecordsErasedAt"`
	AnonymizedAt        *time.Time `json:"anonymizedAt"`
	careDue, billingDue bool
}

// retainedUntil returns the last day of the period that starts at the end
// of lastYear, and whether that day has passed at now.
func retainedUntil(lastYear *int, years int, now time.Time) (*string, bool) {
	if lastYear == nil {
		return nil, true
	}
	until := fmt.Sprintf("%04d-12-31", *lastYear+years)
	return &until, dayPassed(until, now)
}

func dayPassed(day string, now time.Time) bool {
	return now.In(time.Local).Format(time.DateOnly) > day
}

// Preview loads the record and works out the plan at now.
func Preview(ctx context.Context, db DB, tenantID string, kind Kind, id string, now time.Time) (Plan, error) {
	p := Plan{Kind: kind, ID: id, Blockers: []string{}}
	var (
		careYears, billingYears int
		careYear, billingYear   *int
		evidence                bool
		planned, open           bool
		frozenUntil             *string
	)
	var err error
	zoneName := zone.Name()
	switch kind {
	case Client:
		err = db.QueryRow(ctx, `
			SELECT c.first_name || ' ' || c.last_name, c.archived_at, c.care_records_erased_at, c.anonymized_at,
			       t.care_record_retention_years, t.billing_record_retention_years,
			       (SELECT extract(year FROM max(COALESCE(v.actual_start, v.planned_start)) AT TIME ZONE '`+zoneName+`')::int
			        FROM visits v WHERE v.tenant_id=c.tenant_id AND v.client_id=c.id
			          AND (v.actual_start IS NOT NULL OR v.status IN ('in_progress','completed'))),
			       (SELECT extract(year FROM max(COALESCE(i.issued_at, i.created_at)) AT TIME ZONE '`+zoneName+`')::int
			        FROM invoices i WHERE i.tenant_id=c.tenant_id AND i.client_id=c.id AND i.status <> 'draft'),
			       (SELECT to_char(max(d.retain_until), 'YYYY-MM-DD') FROM invoice_documents d
			        JOIN invoices i ON i.tenant_id=d.tenant_id AND i.id=d.invoice_id
			        WHERE i.tenant_id=c.tenant_id AND i.client_id=c.id),
			       EXISTS(SELECT 1 FROM visits v WHERE v.tenant_id=c.tenant_id AND v.client_id=c.id
			                AND v.status='planned' AND v.planned_start >= $3),
			       EXISTS(SELECT 1 FROM assignments a WHERE a.tenant_id=c.tenant_id AND a.client_id=c.id
			                AND a.active AND (a.valid_to IS NULL OR a.valid_to >= ($3::timestamptz AT TIME ZONE '`+zoneName+`')::date))
			FROM clients c JOIN tenants t ON t.id=c.tenant_id
			WHERE c.tenant_id=$1 AND c.id::text=$2`, tenantID, id, now).
			Scan(&p.Name, &p.ArchivedAt, &p.CareRecordsErasedAt, &p.AnonymizedAt, &careYears, &billingYears,
				&careYear, &billingYear, &frozenUntil, &planned, &open)
		evidence = careYear != nil || billingYear != nil
		p.CareRecordsUntil, p.careDue = retainedUntil(careYear, careYears, now)
	case Employee:
		// Working times, work days, trips, travel statements and absences are
		// payroll records and follow the billing period.
		err = db.QueryRow(ctx, `
			SELECT e.first_name || ' ' || e.last_name, e.archived_at, e.anonymized_at,
			       t.billing_record_retention_years,
			       (SELECT extract(year FROM max(d))::int FROM (
			          SELECT max(COALESCE(v.actual_start, v.planned_start) AT TIME ZONE '`+zoneName+`')::date AS d FROM visits v
			          WHERE v.tenant_id=e.tenant_id AND v.employee_id=e.id
			            AND (v.actual_start IS NOT NULL OR v.status IN ('in_progress','completed'))
			          UNION ALL SELECT max(trip_date) FROM trips WHERE tenant_id=e.tenant_id AND employee_id=e.id
			          UNION ALL SELECT (max(started_at) AT TIME ZONE '`+zoneName+`')::date FROM work_days WHERE tenant_id=e.tenant_id AND employee_id=e.id
			          UNION ALL SELECT max(period_end) FROM travel_statements WHERE tenant_id=e.tenant_id AND employee_id=e.id
			          UNION ALL SELECT max(end_date) FROM absences WHERE tenant_id=e.tenant_id AND employee_id=e.id) AS last),
			       EXISTS(SELECT 1 FROM visits v WHERE v.tenant_id=e.tenant_id AND v.employee_id=e.id
			                AND v.status='planned' AND v.planned_start >= $3),
			       EXISTS(SELECT 1 FROM assignments a WHERE a.tenant_id=e.tenant_id AND a.employee_id=e.id
			                AND a.active AND (a.valid_to IS NULL OR a.valid_to >= ($3::timestamptz AT TIME ZONE '`+zoneName+`')::date))
			FROM employees e JOIN tenants t ON t.id=e.tenant_id
			WHERE e.tenant_id=$1 AND e.id::text=$2`, tenantID, id, now).
			Scan(&p.Name, &p.ArchivedAt, &p.AnonymizedAt, &billingYears, &billingYear, &planned, &open)
		evidence = billingYear != nil
		p.careDue = true
	default:
		return p, ErrNotFound
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	if err != nil {
		return p, err
	}
	p.BillingRecordsUntil, p.billingDue = retainedUntil(billingYear, billingYears, now)
	// A frozen invoice keeps the end set when it was issued. Anonymising the
	// client before would leave it behind, since the job never comes back.
	if frozenUntil != nil && (p.BillingRecordsUntil == nil || *frozenUntil > *p.BillingRecordsUntil) {
		p.BillingRecordsUntil = frozenUntil
		p.billingDue = dayPassed(*frozenUntil, now)
	}
	p.Mode = ModeDelete
	if evidence {
		p.Mode = ModeArchive
	}
	if p.ArchivedAt != nil {
		p.Blockers = append(p.Blockers, BlockArchived)
	}
	if planned {
		p.Blockers = append(p.Blockers, BlockPlannedVisits)
	}
	if open {
		p.Blockers = append(p.Blockers, BlockOpenAssignments)
	}
	return p, nil
}

// Actor is who asked for a step, as recorded in the audit trail. The zero
// value stands for the retention job.
type Actor struct{ UserID, APIKeyID, Role string }

// Execute deletes or archives the record as planned. It refuses a plan with
// blockers.
func Execute(ctx context.Context, db DB, tenantID string, p Plan, actor Actor, now time.Time) ([]string, error) {
	if len(p.Blockers) > 0 {
		return nil, errors.New("erasure is blocked: " + p.Blockers[0])
	}
	if p.Mode == ModeDelete {
		if err := deleteRecord(ctx, db, tenantID, p, actor); err != nil {
			return nil, err
		}
		return []string{ActionDelete}, audit(ctx, db, tenantID, actor, ActionDelete, p)
	}
	if err := archive(ctx, db, tenantID, p, actor, now); err != nil {
		return nil, err
	}
	if err := audit(ctx, db, tenantID, actor, ActionArchive, p); err != nil {
		return nil, err
	}
	p.ArchivedAt = &now
	more, err := ProcessDue(ctx, db, tenantID, p, actor, now)
	return append([]string{ActionArchive}, more...), err
}

// ProcessDue runs the steps of an archived record whose periods are over:
// care records first, then the identity once every period is over.
func ProcessDue(ctx context.Context, db DB, tenantID string, p Plan, actor Actor, now time.Time) ([]string, error) {
	var steps []string
	if p.ArchivedAt == nil || p.AnonymizedAt != nil {
		return steps, nil
	}
	if p.Kind == Client && p.CareRecordsErasedAt == nil && p.careDue {
		if err := eraseCareRecords(ctx, db, tenantID, p, now); err != nil {
			return steps, err
		}
		if err := audit(ctx, db, tenantID, actor, ActionCareRecords, p); err != nil {
			return steps, err
		}
		steps = append(steps, ActionCareRecords)
	}
	if !p.careDue || !p.billingDue {
		return steps, nil
	}
	if err := anonymize(ctx, db, tenantID, p, now); err != nil {
		return steps, err
	}
	if err := audit(ctx, db, tenantID, actor, ActionAnonymize, p); err != nil {
		return steps, err
	}
	return append(steps, ActionAnonymize), nil
}

// Due lists the archived, not yet anonymised records of the tenant.
func Due(ctx context.Context, db DB, tenantID string) (clients, employees []string, err error) {
	clients, err = ids(ctx, db, `SELECT id::text FROM clients WHERE tenant_id=$1 AND archived_at IS NOT NULL AND anonymized_at IS NULL ORDER BY id`, tenantID)
	if err != nil {
		return nil, nil, err
	}
	employees, err = ids(ctx, db, `SELECT id::text FROM employees WHERE tenant_id=$1 AND archived_at IS NOT NULL AND anonymized_at IS NULL ORDER BY id`, tenantID)
	return clients, employees, err
}

func ids(ctx context.Context, db DB, sql string, args ...any) ([]string, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// stmt is one statement of a step with its own arguments.
type stmt struct {
	sql  string
	args []any
}

func q(sql string, args ...any) stmt { return stmt{sql, args} }

func run(ctx context.Context, db DB, stmts ...stmt) error {
	for _, s := range stmts {
		if _, err := db.Exec(ctx, s.sql, s.args...); err != nil {
			return err
		}
	}
	return nil
}

// deleteNotices deletes the notices that name the record: those to its logins
// and, for a client, those about its visits. A notice's text names client, day
// and time, so it goes with the person it is about, and before the visit
// deletion that would only detach it.
func deleteNotices(tenantID string, p Plan) stmt {
	if p.Kind == Client {
		return q(`DELETE FROM notices n WHERE n.tenant_id=$1
			AND (n.visit_id IN (SELECT id FROM visits WHERE tenant_id=$1 AND client_id=$2)
			  OR n.user_id IN (SELECT id FROM users WHERE tenant_id=$1 AND client_id=$2))`, tenantID, p.ID)
	}
	// The reminder to decide on a fixed term names the employee for the office logins.
	return q(`DELETE FROM notices n WHERE n.tenant_id=$1
		AND (n.employee_id=$2 OR n.user_id IN (SELECT id FROM users WHERE tenant_id=$1 AND employee_id=$2))`, tenantID, p.ID)
}

// scrubAbsenceAudit empties the data copies of the audit entries of the
// client's planned absences, whose reason may be a health datum.
func scrubAbsenceAudit(p Plan) stmt {
	return q(`SELECT scrub_client_absence_audit($1::uuid, $2)`, p.ID, ownActions)
}

func deleteRecord(ctx context.Context, db DB, tenantID string, p Plan, actor Actor) error {
	if err := scrubAudit(ctx, db, tenantID, p); err != nil {
		return err
	}
	rows, err := touchedBy(ctx, db, tenantID, p)
	if err != nil {
		return err
	}
	stmts := []stmt{deleteNotices(tenantID, p)}
	if p.Kind == Client {
		stmts = append(stmts,
			scrubAbsenceAudit(p),
			q(`SELECT erase_logins($1::uuid, NULL)`, p.ID),
			q(`DELETE FROM invoices WHERE tenant_id=$1 AND client_id=$2 AND status='draft'`, tenantID, p.ID),
			q(`DELETE FROM clients WHERE tenant_id=$1 AND id=$2`, tenantID, p.ID))
	} else {
		stmts = append(stmts, leaveChat(tenantID, `employee_id=$2`, p.ID, actor)...)
		stmts = append(stmts,
			q(`SELECT erase_logins(NULL, $1::uuid)`, p.ID),
			q(`DELETE FROM employees WHERE tenant_id=$1 AND id=$2`, tenantID, p.ID))
	}
	stmts = append(stmts, rows.forget(tenantID, deletedWithRecord[p.Kind]...)...)
	return run(ctx, db, append(stmts, rows.loginsErased(tenantID)...)...)
}

// leaveChat takes the logins that match cond, a condition on users with id as
// $2, out of what only a person who can still read has a use for: the
// selections of chat rooms, with the note a room keeps about that, and the read
// state. Messages stay under the pseudonym of
// the login.
func leaveChat(tenantID, cond, id string, actor Actor) []stmt {
	logins := `SELECT id FROM users WHERE tenant_id=$1 AND ` + cond
	return []stmt{
		q(`WITH gone AS (
				DELETE FROM chat_room_members WHERE tenant_id=$1 AND user_id IN (`+logins+`)
				RETURNING room_id, user_id)
			INSERT INTO chat_messages (tenant_id, room_id, author_id, event, event_user_ids)
			SELECT $1, room_id, NULLIF($3,'')::uuid, 'members_removed', array_agg(user_id) FROM gone GROUP BY room_id`,
			tenantID, id, actor.UserID),
		q(`DELETE FROM chat_read_states WHERE tenant_id=$1 AND user_id IN (`+logins+`)`, tenantID, id),
		q(`DELETE FROM chat_thread_read_states WHERE tenant_id=$1 AND user_id IN (`+logins+`)`, tenantID, id),
	}
}

// intakeFields are the columns of the Erstgespräch (health and referral data
// included). Archiving and anonymising empty them and their history entries.
var intakeFields = []string{"billing_email", "directions", "home_care_service", "home_care_service_name", "gp_name", "gp_phone",
	"tasks", "tasks_note", "agreements", "health_notes", "health_note", "referral", "referral_note", "insurance_kind",
	"advance_directive", "advance_directive_place"}

func withIntake(fields ...string) []string { return append(fields, intakeFields...) }

// archive removes what no retention duty covers.
func archive(ctx context.Context, db DB, tenantID string, p Plan, actor Actor, now time.Time) error {
	rows, err := touchedBy(ctx, db, tenantID, p)
	if err != nil {
		return err
	}
	if p.Kind == Client {
		return run(ctx, db, append([]stmt{
			q(`UPDATE clients SET archived_at=$3, status='ended', phone='', email='', notes='', care_hints='', identifier='', contacts='[]',
			        billing_email='', directions='', home_care_service='unknown', home_care_service_name='', gp_name='', gp_phone='',
			        tasks='[]', tasks_note='', agreements='', health_notes='[]', health_note='', referral='', referral_note='', insurance_kind='',
			        advance_directive='unknown', advance_directive_place=''
			 WHERE tenant_id=$1 AND id=$2`, tenantID, p.ID, now),
			q(`UPDATE assignments SET notes='' WHERE tenant_id=$1 AND client_id=$2`, tenantID, p.ID),
			q(`UPDATE visits SET team_hint='', team_hint_by=NULL, team_hint_at=NULL WHERE tenant_id=$1 AND client_id=$2`, tenantID, p.ID),
			q(`DELETE FROM invoices WHERE tenant_id=$1 AND client_id=$2 AND status='draft'`, tenantID, p.ID),
			deleteNotices(tenantID, p),
			scrubAbsenceAudit(p),
			q(`DELETE FROM client_absences WHERE tenant_id=$1 AND client_id=$2`, tenantID, p.ID),
			// The care demand is planning data of the client, which no duty keeps.
			q(`DELETE FROM client_care_slots WHERE tenant_id=$1 AND client_id=$2`, tenantID, p.ID),
			// The photo rests on the client's consent, which no retention duty outlasts.
			q(`DELETE FROM client_photos WHERE tenant_id=$1 AND client_id=$2`, tenantID, p.ID),
			q(`SELECT erase_logins($1::uuid, NULL)`, p.ID),
			// The demand columns left clients with migration 083; the history before it still holds them.
			rows.scrub(tenantID, "client", withIntake("phone", "email", "notes", "care_hints", "identifier", "contacts",
				"care_visits", "care_interval_weeks", "care_minutes", "care_staff", "care_service_type_id",
				"care_pattern", "care_weekdays", "care_daily_kind", "care_interval_days", "care_month_ordinal", "care_weekday", "care_skip_holidays")...),
			rows.scrub(tenantID, "assignment", "notes"),
			rows.scrub(tenantID, "visit", "team_hint", "team_hint_by", "team_hint_at"),
		}, append(rows.forget(tenantID, "invoice", "invoice_line", "client_absence", "client_photo", "client_care_slot"), rows.loginsErased(tenantID)...)...)...)
	}
	stmts := append(leaveChat(tenantID, `employee_id=$2`, p.ID, actor),
		q(`UPDATE employees SET archived_at=$3, active=false, email='', phone='', qualifications='[]', contract_end=NULL
		 WHERE tenant_id=$1 AND id=$2`, tenantID, p.ID, now),
		q(`UPDATE absences SET note='' WHERE tenant_id=$1 AND employee_id=$2`, tenantID, p.ID),
		// Payroll keeps the wage records, not Nahbar.
		q(`DELETE FROM employee_wages WHERE tenant_id=$1 AND employee_id=$2`, tenantID, p.ID),
		// Nor does it keep the personnel record: social security number, tax id and bank account.
		q(`DELETE FROM employee_personnel WHERE tenant_id=$1 AND employee_id=$2`, tenantID, p.ID),
		// Nor do the documents: driving licence, police certificate, identity card and proofs of disability.
		q(`DELETE FROM employee_documents WHERE tenant_id=$1 AND employee_id=$2`, tenantID, p.ID),
		// Nor the decisions on the fixed term, which name the contract end.
		q(`DELETE FROM employee_contract_decisions WHERE tenant_id=$1 AND employee_id=$2`, tenantID, p.ID),
		deleteNotices(tenantID, p),
		q(`SELECT erase_logins(NULL, $1::uuid)`, p.ID),
		rows.scrub(tenantID, "employee", "email", "phone", "qualifications", "contract_end"),
		rows.scrub(tenantID, "absence", "note"),
	)
	stmts = append(stmts, rows.forget(tenantID, "employee_wage", "employee_personnel", "employee_document", "employee_contract_decision")...)
	return run(ctx, db, append(stmts, rows.loginsErased(tenantID)...)...)
}

func eraseCareRecords(ctx context.Context, db DB, tenantID string, p Plan, now time.Time) error {
	rows, err := touchedBy(ctx, db, tenantID, p)
	if err != nil {
		return err
	}
	return run(ctx, db, append([]stmt{
		q(`SELECT erase_visit_attachments($1::uuid)`, p.ID),
		q(`UPDATE visits SET notes='', notes_by=NULL, notes_at=NULL, team_hint='', team_hint_by=NULL, team_hint_at=NULL, signature_data='', photo_urls='[]', voice_note_url='', status_reason=''
		 WHERE tenant_id=$1 AND client_id=$2`, tenantID, p.ID),
		q(`UPDATE care_proofs SET signature_data='' WHERE tenant_id=$1 AND client_id=$2`, tenantID, p.ID),
		q(`UPDATE clients SET care_records_erased_at=$3 WHERE tenant_id=$1 AND id=$2`, tenantID, p.ID, now),
	}, append(rows.forget(tenantID, "visit_attachment"),
		rows.scrub(tenantID, "visit", "notes", "notes_by", "notes_at", "team_hint", "team_hint_by", "team_hint_at", "signature_data", "photo_urls", "voice_note_url", "status_reason"))...)...)
}

// GeneralLabel maps a stored trip label (column col of trips, joined with
// employees e and tenants tn) to its generic form: the employee's home
// address to "Wohnung", the tenant's office to "Büro", anything else, which
// can only be a client, to "Kunde". Empty and already generic labels stay. The
// SQL function is shared with the generalisation of the change history.
func GeneralLabel(col string) string {
	return "general_trip_label(" + col + ", e.home_address, tn.office_address)"
}

func anonymize(ctx context.Context, db DB, tenantID string, p Plan, now time.Time) error {
	if err := scrubAudit(ctx, db, tenantID, p); err != nil {
		return err
	}
	rows, err := touchedBy(ctx, db, tenantID, p)
	if err != nil {
		return err
	}
	if p.Kind == Client {
		return run(ctx, db, append([]stmt{
			q(`SELECT erase_client_documents($1::uuid)`, p.ID),
			q(`SELECT erase_invoice_documents($1::uuid)`, p.ID),
			q(`UPDATE visits SET start_lat=NULL, start_lng=NULL, start_accuracy=NULL,
			                   end_lat=NULL, end_lng=NULL, end_accuracy=NULL
			 WHERE tenant_id=$1 AND client_id=$2`, tenantID, p.ID),
			// The amount and period stay for the invoices; the note may name a household.
			q(`UPDATE client_addon_prices SET note='' WHERE tenant_id=$1 AND client_id=$2`, tenantID, p.ID),
			q(`UPDATE clients c SET first_name='`+anonymousFirstName+`', last_name='K-' || left(c.id::text, 8),
			        birth_date='`+anonymousBirthDate+`', care_level=0, care_level_since=NULL, street='', zip='', city='',
			        lat=t.office_lat, lng=t.office_lng, phone='', email='', notes='', care_hints='', identifier='', contacts='[]',
			        insurance_number='', relief_in_use=NULL, anonymized_at=$3,
			        billing_email='', directions='', home_care_service='unknown', home_care_service_name='', gp_name='', gp_phone='',
			        tasks='[]', tasks_note='', agreements='', health_notes='[]', health_note='', referral='', referral_note='', insurance_kind='',
			        advance_directive='unknown', advance_directive_place=''
			 FROM tenants t WHERE t.id=c.tenant_id AND c.tenant_id=$1 AND c.id=$2`, tenantID, p.ID, now),
		}, append(rows.forget(tenantID, "client_document"),
			rows.scrub(tenantID, "client_addon_price", "note"),
			rows.scrub(tenantID, "client", withIntake("first_name", "last_name", "birth_date", "care_level", "care_level_since",
				"street", "zip", "city", "lat", "lng", "phone", "email", "notes", "care_hints", "identifier", "contacts", "insurance_number")...))...)...)
	}
	return run(ctx, db,
		q(`UPDATE trips t SET from_label=`+GeneralLabel("t.from_label")+`, to_label=`+GeneralLabel("t.to_label")+`,
		        from_lat=NULL, from_lng=NULL, to_lat=NULL, to_lng=NULL
		 FROM employees e, tenants tn
		 WHERE e.id=t.employee_id AND tn.id=t.tenant_id AND t.tenant_id=$1 AND t.employee_id=$2`, tenantID, p.ID),
		// The labels in the history are generalised against the home address, so
		// this runs before the employee loses it.
		rows.redactTripLabels(tenantID),
		q(`UPDATE visits SET start_lat=NULL, start_lng=NULL, start_accuracy=NULL,
		                   end_lat=NULL, end_lng=NULL, end_accuracy=NULL
		 WHERE tenant_id=$1 AND employee_id=$2`, tenantID, p.ID),
		q(`UPDATE absences SET note='' WHERE tenant_id=$1 AND employee_id=$2`, tenantID, p.ID),
		// The retained statement keeps the day it was signed, the handwriting goes.
		q(`UPDATE travel_statements SET signature_data='' WHERE tenant_id=$1 AND employee_id=$2`, tenantID, p.ID),
		q(`UPDATE employees e SET first_name='`+anonymousFirstName+`', last_name='M-' || left(e.id::text, 8),
		        email='', phone='', qualifications='[]', location='', home_address='',
		        home_lat=t.office_lat, home_lng=t.office_lng, anonymized_at=$3
		 FROM tenants t WHERE t.id=e.tenant_id AND e.tenant_id=$1 AND e.id=$2`, tenantID, p.ID, now),
		rows.scrub(tenantID, "absence", "note"),
		rows.scrub(tenantID, "employee", "first_name", "last_name", "email", "phone",
			"qualifications", "location", "home_address", "home_lat", "home_lng"),
	)
}

// scrubAudit empties the data copies of audit entries about the record, its
// series, visits, absences, trips, statements and logins. The application role
// cannot update audit_log, so a database function does it.
func scrubAudit(ctx context.Context, db DB, tenantID string, p Plan) error {
	_, err := db.Exec(ctx, `SELECT scrub_audit_log($1, $2::uuid, $3)`, p.Kind == Employee, p.ID, ownActions)
	return err
}

// audit records a step without personal data: the retention dates only.
func audit(ctx context.Context, db DB, tenantID string, actor Actor, action string, p Plan) error {
	after := map[string]any{"careRecordsUntil": p.CareRecordsUntil, "billingRecordsUntil": p.BillingRecordsUntil}
	if p.Kind == Employee {
		delete(after, "careRecordsUntil")
	}
	data, err := json.Marshal(after)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `
		INSERT INTO audit_log (tenant_id, user_id, api_key_id, role, action, entity, entity_id, after)
		VALUES ($1, NULLIF($2,'')::uuid, NULLIF($3,'')::uuid, NULLIF($4,''), $5, $6, $7::uuid, $8::jsonb)`,
		tenantID, actor.UserID, actor.APIKeyID, actor.Role, action, string(p.Kind), p.ID, string(data))
	return err
}
