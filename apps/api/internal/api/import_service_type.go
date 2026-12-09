package api

import (
	"net/http"
	"strings"
)

type importServiceType struct{ id, name, code string }

// serviceTypeIndex holds the tenant's active service types by lower-case name
// and code, loaded once per file. A name wins over another entry's code.
type serviceTypeIndex map[string]importServiceType

func newServiceTypeIndex(items []importServiceType) serviceTypeIndex {
	index := serviceTypeIndex{}
	for _, item := range items {
		if key := strings.ToLower(strings.TrimSpace(item.name)); key != "" {
			index[key] = item
		}
	}
	for _, item := range items {
		key := strings.ToLower(strings.TrimSpace(item.code))
		if _, taken := index[key]; key != "" && !taken {
			index[key] = item
		}
	}
	return index
}

func (s *Server) loadServiceTypeIndex(r *http.Request) (serviceTypeIndex, error) {
	rows, err := s.q(r).Query(r.Context(),
		`SELECT id::text, name, code FROM service_types WHERE tenant_id=$1 AND active ORDER BY name, id`,
		claimsFrom(r.Context()).TenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []importServiceType
	for rows.Next() {
		var item importServiceType
		if err := rows.Scan(&item.id, &item.name, &item.code); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return newServiceTypeIndex(items), rows.Err()
}

// resolve maps a cell to an active service type by name or code, ignoring
// case. An empty cell is no service type and no reason; unlike the series
// import there is no fallback to the first service type.
func (i serviceTypeIndex) resolve(value string) (id, name, reason string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", "", ""
	}
	if item, ok := i[strings.ToLower(value)]; ok {
		return item.id, item.name, ""
	}
	return "", "", "Leistungsart „" + value + "“ nicht gefunden"
}
