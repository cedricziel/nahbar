package api

import (
	"fmt"
	"strings"
)

// maxCandidates is how many matches an ambiguity error lists.
const maxCandidates = 5

// candidate is one record a name or ID lookup found.
type candidate struct {
	ID, Name, Detail string
}

// chooseCandidate returns the single record a lookup refers to. An ambiguous
// name is an error that lists the candidates with their IDs, so the caller can
// repeat the call with one of them. A name that equals exactly one candidate
// wins over longer names that merely contain it.
func chooseCandidate(kind, idKey, query string, found []candidate) (candidate, error) {
	if len(found) == 0 {
		return candidate{}, fmt.Errorf("%s nicht gefunden", kind)
	}
	if len(found) == 1 {
		return found[0], nil
	}
	var exact []candidate
	for _, c := range found {
		if query != "" && strings.EqualFold(c.Name, query) {
			exact = append(exact, c)
		}
	}
	if len(exact) == 1 {
		return exact[0], nil
	}
	var lines []string
	for i, c := range found {
		if i == maxCandidates {
			lines = append(lines, "- … und weitere Treffer")
			break
		}
		line := "- " + c.Name
		if c.Detail != "" {
			line += " (" + c.Detail + ")"
		}
		lines = append(lines, fmt.Sprintf("%s, %s: %s", line, idKey, c.ID))
	}
	return candidate{}, fmt.Errorf("%s ist nicht eindeutig. Bitte mit %s erneut aufrufen:\n%s", kind, idKey, strings.Join(lines, "\n"))
}

// candidateLimit caps a lookup at one row more than chooseCandidate lists, which
// is enough to tell that there are further hits.
const candidateLimit = " LIMIT 6"

// pick runs a lookup that selects id, name and detail, and chooses the one
// record it refers to. The query must not end in a LIMIT.
func (tc *ToolContext) pick(kind, idKey, query, sql string, args ...any) (candidate, error) {
	rows, err := tc.Q.Query(tc.Ctx, sql+candidateLimit, args...)
	if err != nil {
		return candidate{}, err
	}
	defer rows.Close()
	var found []candidate
	for rows.Next() {
		var c candidate
		if err := rows.Scan(&c.ID, &c.Name, &c.Detail); err != nil {
			return candidate{}, err
		}
		found = append(found, c)
	}
	if err := rows.Err(); err != nil {
		return candidate{}, err
	}
	return chooseCandidate(kind, idKey, query, found)
}

// resolveEmployee finds an unarchived employee by ID or name inside the
// team scope of dienstplan.bearbeiten, the permission of plan_visit.
func (tc *ToolContext) resolveEmployee(name, id string) (candidate, error) {
	return tc.pick("Mitarbeiter:in", "employeeId", name, `
		SELECT e.id::text, e.first_name || ' ' || e.last_name, COALESCE(e.team,'')
		FROM employees e
		WHERE e.tenant_id=$1 AND e.archived_at IS NULL AND ($2='' OR e.id::text=$2)
		  AND ($3='' OR e.first_name || ' ' || e.last_name ILIKE '%' || $3 || '%')
		  AND `+teamScopeCond("e.team", 4)+`
		ORDER BY e.last_name, e.first_name, e.id`,
		tc.withTeamScope("dienstplan.bearbeiten", tc.TenantID, id, name)...)
}

func (tc *ToolContext) resolveClient(name, id string) (candidate, error) {
	return tc.pick("Kunde", "clientId", name, `
		SELECT c.id::text, c.first_name || ' ' || c.last_name, COALESCE(c.city,'')
		FROM clients c
		WHERE c.tenant_id=$1 AND c.archived_at IS NULL AND ($2='' OR c.id::text=$2)
		  AND ($3='' OR c.first_name || ' ' || c.last_name ILIKE '%' || $3 || '%')
		ORDER BY c.last_name, c.first_name, c.id`,
		tc.TenantID, id, name)
}

func (tc *ToolContext) resolvePayer(name, id string) (candidate, error) {
	return tc.pick("Kostenträger", "payerId", name, `
		SELECT p.id::text, p.name, COALESCE(p.type::text,'')
		FROM payers p
		WHERE p.tenant_id=$1 AND ($2='' OR p.id::text=$2) AND ($3='' OR p.name ILIKE '%' || $3 || '%')
		ORDER BY p.name, p.id`,
		tc.TenantID, id, name)
}
