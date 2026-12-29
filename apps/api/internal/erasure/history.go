package erasure

import "context"

// The change history keeps the full state of every row it ever saw, so an
// erasure that empties a column in the table must empty it in the history too.
// The application role cannot touch history; the SECURITY DEFINER functions
// called here do it, in the caller's transaction and only for records an
// erasure has already reached, so every call comes after the statement it
// belongs to.

// touched lists the ids of the rows an erasure of one record reaches, by
// history entity: the record itself, its series, visits, attachments, documents,
// photo, planned absences, month proofs, budget adjustments, draft invoices, absences,
// trips, statements and logins.
type touched map[string][]string

// loginEntity is the history entity of the logins, which an erasure keeps but
// pseudonymises. Everything else listed is either scrubbed or deleted.
const loginEntity = "user"

// touchedBy collects the rows before the step changes or deletes them.
func touchedBy(ctx context.Context, db DB, tenantID string, p Plan) (touched, error) {
	sql := clientRows
	if p.Kind == Employee {
		sql = employeeRows
	}
	rows, err := db.Query(ctx, sql, tenantID, p.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	t := touched{string(p.Kind): {p.ID}}
	for rows.Next() {
		var entity, id string
		if err := rows.Scan(&entity, &id); err != nil {
			return nil, err
		}
		t[entity] = append(t[entity], id)
	}
	return t, rows.Err()
}

const clientRows = `
	SELECT 'assignment', id::text FROM assignments WHERE tenant_id=$1 AND client_id=$2
	UNION ALL SELECT 'visit', id::text FROM visits WHERE tenant_id=$1 AND client_id=$2
	UNION ALL SELECT 'visit_attachment', a.id::text FROM visit_attachments a JOIN visits v ON v.tenant_id=a.tenant_id AND v.id=a.visit_id
	          WHERE a.tenant_id=$1 AND v.client_id=$2
	UNION ALL SELECT 'client_document', id::text FROM client_documents WHERE tenant_id=$1 AND client_id=$2
	UNION ALL SELECT 'client_photo', id::text FROM client_photos WHERE tenant_id=$1 AND client_id=$2
	UNION ALL SELECT 'client_addon_price', id::text FROM client_addon_prices WHERE tenant_id=$1 AND client_id=$2
	UNION ALL SELECT 'client_absence', id::text FROM client_absences WHERE tenant_id=$1 AND client_id=$2
	UNION ALL SELECT 'client_absence', entity_id::text FROM entity_changes
	          WHERE tenant_id=$1 AND entity='client_absence' AND COALESCE(after, before) ->> 'client_id' = $2
	UNION ALL SELECT 'client_care_slot', id::text FROM client_care_slots WHERE tenant_id=$1 AND client_id=$2
	UNION ALL SELECT 'client_care_slot', entity_id::text FROM entity_changes
	          WHERE tenant_id=$1 AND entity='client_care_slot' AND COALESCE(after, before) ->> 'client_id' = $2
	UNION ALL SELECT 'client_care_level', id::text FROM client_care_levels WHERE tenant_id=$1 AND client_id=$2
	UNION ALL SELECT 'client_care_level', entity_id::text FROM entity_changes
	          WHERE tenant_id=$1 AND entity='client_care_level' AND COALESCE(after, before) ->> 'client_id' = $2
	UNION ALL SELECT 'care_proof', id::text FROM care_proofs WHERE tenant_id=$1 AND client_id=$2
	UNION ALL SELECT 'budget_adjustment', id::text FROM client_budget_adjustments WHERE tenant_id=$1 AND client_id=$2
	UNION ALL SELECT 'invoice', id::text FROM invoices WHERE tenant_id=$1 AND client_id=$2 AND status='draft'
	UNION ALL SELECT 'invoice_line', l.id::text FROM invoice_lines l JOIN invoices i ON i.tenant_id=l.tenant_id AND i.id=l.invoice_id
	          WHERE l.tenant_id=$1 AND i.client_id=$2 AND i.status='draft'
	UNION ALL SELECT 'user', id::text FROM users WHERE tenant_id=$1 AND client_id=$2`

const employeeRows = `
	SELECT 'assignment', id::text FROM assignments WHERE tenant_id=$1 AND employee_id=$2
	UNION ALL SELECT 'visit', id::text FROM visits WHERE tenant_id=$1 AND employee_id=$2
	UNION ALL SELECT 'visit_attachment', a.id::text FROM visit_attachments a JOIN visits v ON v.tenant_id=a.tenant_id AND v.id=a.visit_id
	          WHERE a.tenant_id=$1 AND v.employee_id=$2
	UNION ALL SELECT 'absence', id::text FROM absences WHERE tenant_id=$1 AND employee_id=$2
	UNION ALL SELECT 'trip', id::text FROM trips WHERE tenant_id=$1 AND employee_id=$2
	UNION ALL SELECT 'travel_statement', id::text FROM travel_statements WHERE tenant_id=$1 AND employee_id=$2
	UNION ALL SELECT 'work_day', id::text FROM work_days WHERE tenant_id=$1 AND employee_id=$2
	UNION ALL SELECT 'employee_wage', id::text FROM employee_wages WHERE tenant_id=$1 AND employee_id=$2
	UNION ALL SELECT 'employee_personnel', employee_id::text FROM employee_personnel WHERE tenant_id=$1 AND employee_id=$2
	UNION ALL SELECT 'employee_document', id::text FROM employee_documents WHERE tenant_id=$1 AND employee_id=$2
	UNION ALL SELECT 'employee_contract_decision', id::text FROM employee_contract_decisions WHERE tenant_id=$1 AND employee_id=$2
	UNION ALL SELECT 'user', id::text FROM users WHERE tenant_id=$1 AND employee_id=$2`

// ids returns the ids of the entity, never nil so the database sees an empty array.
func (t touched) ids(entity string) []string {
	if t[entity] == nil {
		return []string{}
	}
	return t[entity]
}

// forget deletes the history of the rows of the entities, which the step has
// deleted.
func (t touched) forget(tenantID string, entities ...string) []stmt {
	var out []stmt
	for _, entity := range entities {
		out = append(out, q(`SELECT delete_entity_history($1::uuid, $2, $3::uuid[])`, tenantID, entity, t.ids(entity)))
	}
	return out
}

// scrub sets the fields the step cleared to null in every history entry of the
// rows, including the entry the clearing statement wrote.
func (t touched) scrub(tenantID, entity string, fields ...string) stmt {
	return q(`SELECT scrub_entity_history($1::uuid, $2, $3::uuid[], $4)`, tenantID, entity, t.ids(entity), fields)
}

// loginsErased follows erase_logins into the history: name and email of the
// logins go from every entry, and the name the history keeps as the actor of
// their changes becomes the pseudonym.
func (t touched) loginsErased(tenantID string) []stmt {
	return []stmt{
		t.scrub(tenantID, loginEntity, "name", "email"),
		q(`SELECT pseudonymize_history_actors($1::uuid, $2::uuid[])`, tenantID, t.ids(loginEntity)),
	}
}

// redactTripLabels generalises the labels in the history of the employee's trips
// like the trips themselves. It reads the home address, so it runs before the
// address is cleared.
func (t touched) redactTripLabels(tenantID string) stmt {
	return q(`SELECT redact_trip_labels_in_history($1::uuid, $2::uuid[])`, tenantID, t.ids("trip"))
}

// deletedWithRecord are the kinds of rows an erasure deletes by deleting the
// record, whose history goes with them.
var deletedWithRecord = map[Kind][]string{
	Client:   {"client", "assignment", "visit", "visit_attachment", "client_document", "client_photo", "client_absence", "client_addon_price", "client_care_slot", "client_care_level", "care_proof", "budget_adjustment", "invoice", "invoice_line"},
	Employee: {"employee", "assignment", "visit", "visit_attachment", "absence", "trip", "travel_statement", "work_day", "employee_wage", "employee_personnel", "employee_document", "employee_contract_decision"},
}
