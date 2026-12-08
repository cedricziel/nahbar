package api

import (
	"net/http"
	"strings"
)

// importSelfPayLabels are the insurer entries that mean "no insurer pays": the
// client is a self-payer (billingMode private, no payerId), not a payer of that name.
var importSelfPayLabels = map[string]bool{
	"privatversichert": true, "privat": true, "selbstzahler": true, "selbstzahlerin": true,
	"keine": true, "keiner": true, "keine krankenkasse": true,
}

type importPayer struct{ id, name string }

// payerIndex holds the tenant's active payers by normalised name, loaded once
// per file so a 5,000-row import costs one query.
type payerIndex map[string][]importPayer

func (s *Server) loadPayerIndex(r *http.Request) (payerIndex, error) {
	rows, err := s.q(r).Query(r.Context(),
		`SELECT id::text, name FROM payers WHERE tenant_id=$1 AND active ORDER BY name, id`,
		claimsFrom(r.Context()).TenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	index := payerIndex{}
	for rows.Next() {
		var payer importPayer
		if err := rows.Scan(&payer.id, &payer.name); err != nil {
			return nil, err
		}
		key := normalizedHeader(payer.name)
		index[key] = append(index[key], payer)
	}
	return index, rows.Err()
}

// resolve maps an insurer cell to a payer. Matching ignores case, spacing,
// hyphens and umlaut spelling; it never guesses fuzzily or by abbreviation.
// A self-pay entry or an empty cell yields no payer and no reason.
func (i payerIndex) resolve(value string) (id, name, reason string) {
	value = strings.TrimSpace(value)
	if value == "" || importSelfPayLabels[strings.ToLower(value)] {
		return "", "", ""
	}
	matches := i[normalizedHeader(value)]
	switch len(matches) {
	case 0:
		return "", "", "Kostenträger nicht gefunden"
	case 1:
		return matches[0].id, matches[0].name, ""
	}
	return "", "", "Kostenträger nicht eindeutig"
}
