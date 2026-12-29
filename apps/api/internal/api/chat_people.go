package api

import (
	"net/http"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

// The logins the erasures pseudonymise get an address of this shape.
const (
	erasedLoginPrefix = "geloescht-"
	erasedLoginDomain = "@invalid"
)

func isErasedLogin(email string) bool {
	return strings.HasPrefix(email, erasedLoginPrefix) && strings.HasSuffix(email, erasedLoginDomain)
}

const chatUnknownPerson = "Unbekannt"

// chatPeople are logins as the chat shows them, by id.
type chatPeople map[string]ChatAuthor

func (p chatPeople) name(id string) string {
	if a, ok := p[id]; ok {
		return a.Name
	}
	return chatUnknownPerson
}

func (p chatPeople) author(id *string) ChatAuthor {
	if id == nil {
		return ChatAuthor{Name: chatUnknownPerson}
	}
	return ChatAuthor{ID: *id, Name: p.name(*id), Role: p[*id].Role, Pseudonymised: p[*id].Pseudonymised}
}

// chatPeople loads the current names of the logins ids, of all of the tenant
// for nil, with their first role or the fact that the name is a pseudonym.
func (s *Server) chatPeople(r *http.Request, ids []string) (chatPeople, error) {
	// System roles come first, then the tenant's own by name.
	var keys []string
	roleNames := map[string]string{}
	for _, role := range systemRoles {
		keys, roleNames[role.Key] = append(keys, role.Key), role.Name
	}
	var key, name, email string
	rows, err := s.q(r).Query(r.Context(), `SELECT key, name FROM roles ORDER BY lower(name), key`)
	if err != nil {
		return nil, err
	}
	if _, err := pgx.ForEachRow(rows, []any{&key, &name}, func() error {
		if _, system := roleNames[key]; !system {
			keys, roleNames[key] = append(keys, key), name
		}
		return nil
	}); err != nil {
		return nil, err
	}
	rows, err = s.q(r).Query(r.Context(), `SELECT u.id::text, u.name, u.email,
			ARRAY(SELECT h.role_key FROM user_roles h WHERE h.user_id = u.id)
		FROM users u WHERE u.tenant_id = $1 AND ($2::uuid[] IS NULL OR u.id = ANY($2::uuid[]))`,
		claimsFrom(r.Context()).TenantID, ids)
	if err != nil {
		return nil, err
	}
	people := chatPeople{}
	var id string
	var held []string
	_, err = pgx.ForEachRow(rows, []any{&id, &name, &email, &held}, func() error {
		a := ChatAuthor{ID: id, Name: name, Pseudonymised: isErasedLogin(email)}
		if i := slices.IndexFunc(keys, func(k string) bool { return slices.Contains(held, k) }); i >= 0 && !a.Pseudonymised {
			a.Role = roleNames[keys[i]]
		}
		people[id] = a
		return nil
	})
	return people, err
}
