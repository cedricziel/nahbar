package api

import (
	"encoding/json"
	"time"
)

// assignmentParagraphs is the law each budget of a declaration rests on.
var assignmentParagraphs = map[string]string{
	budgetEntlastung:   "§ 45b SGB XI",
	budgetVerhinderung: "§ 39 SGB XI",
	budgetUmwandlung:   "§ 45a SGB XI",
}

// assignmentText is the assignment as a service proof words it for its month.
func assignmentText(budget, provider string) string {
	return "Ich beauftrage die Pflegekasse, die mir zustehenden Leistungen nach " + assignmentParagraphs[budget] +
		" für den o. g. Zeitraum an die " + provider + " zu zahlen."
}

// assignmentLines words, per client, the assignments her proof of the month
// carries: one for each budget she uses whose declaration is valid on at least
// one day of the month, and none for a client billed privately. Every client
// has an entry, empty without any.
func (e actionEnv) assignmentLines(clientIDs []string, month time.Time) (map[string][]string, error) {
	lines := map[string][]string{}
	for _, id := range clientIDs {
		lines[id] = []string{}
	}
	provider, err := e.letterhead()
	if err != nil {
		return nil, err
	}
	rows, err := e.Q.Query(e.Ctx, `
		SELECT c.id::text, b.budget
		FROM clients c CROSS JOIN LATERAL (VALUES
			(1, 'entlastung', c.relief_in_use IS DISTINCT FROM false),
			(2, 'verhinderung', c.verhinderung_in_use),
			(3, 'umwandlung', c.umwandlung_in_use)) b(position, budget, used)
		WHERE c.tenant_id=$1 AND c.id = ANY($2::text[]::uuid[]) AND c.billing_mode='assignment' AND b.used
		  AND EXISTS (SELECT 1 FROM assignment_declarations d WHERE d.tenant_id=$1 AND d.client_id=c.id AND d.budget=b.budget AND `+inForce+`
		              AND daterange(d.valid_from, d.valid_until, '[]') && daterange($3::date, $4::date))
		ORDER BY c.id, b.position`,
		e.Claims.TenantID, clientIDs, month.Format(dayLayout), month.AddDate(0, 1, 0).Format(dayLayout))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, budget string
		if err := rows.Scan(&id, &budget); err != nil {
			return nil, err
		}
		lines[id] = append(lines[id], assignmentText(budget, provider.Name))
	}
	return lines, rows.Err()
}

// lockMonth releases the proofs of the clients and fixes their assignment
// lines, unless the month's signature fixed them before.
func (e actionEnv) lockMonth(clientIDs []string, month time.Time) error {
	lines, err := e.assignmentLines(clientIDs, month)
	if err != nil {
		return err
	}
	byClient, err := json.Marshal(lines)
	if err != nil {
		return err
	}
	_, err = e.Q.Exec(e.Ctx, `
		INSERT INTO care_proofs (tenant_id, client_id, month, locked_at, locked_by, assignment_lines)
		SELECT $1, key::uuid, $3::date, now(), $4, ARRAY(SELECT jsonb_array_elements_text(value)) FROM jsonb_each($2::jsonb)
		ON CONFLICT (tenant_id, client_id, month) DO UPDATE SET locked_at=now(), locked_by=$4,
			assignment_lines=COALESCE(care_proofs.assignment_lines, EXCLUDED.assignment_lines)
		WHERE care_proofs.locked_at IS NULL`,
		e.Claims.TenantID, string(byClient), month.Format(dayLayout), e.Claims.UserID)
	return err
}
