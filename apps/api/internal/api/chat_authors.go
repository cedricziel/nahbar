package api

import (
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5"
)

// describeChatAuthors says of everyone who wrote, deleted or replied in the
// entries whether their name is a pseudonym, and otherwise their role. ids are
// the people the entries name.
func (s *Server) describeChatAuthors(r *http.Request, ids []string, entries []ChatEntry) error {
	roles, err := s.tenantRoles(r)
	if err != nil {
		return err
	}
	rows, err := s.q(r).Query(r.Context(), `SELECT u.id::text, u.email LIKE 'geloescht-%' || $2,
			ARRAY(SELECT h.role_key FROM user_roles h WHERE h.user_id = u.id)
		FROM users u WHERE u.id = ANY($1::uuid[])`, ids, erasedLoginDomain)
	if err != nil {
		return err
	}
	type person struct {
		role          string
		pseudonymised bool
	}
	people := map[string]person{}
	var id string
	var erased bool
	var held []string
	if _, err := pgx.ForEachRow(rows, []any{&id, &erased, &held}, func() error {
		p := person{pseudonymised: erased}
		if first := slices.IndexFunc(roles, func(role RoleInfo) bool { return slices.Contains(held, role.Key) }); first >= 0 && !erased {
			p.role = roles[first].Name
		}
		people[id] = p
		return nil
	}); err != nil {
		return err
	}
	describe := func(a *ChatAuthor) {
		a.Role, a.Pseudonymised = people[a.ID].role, people[a.ID].pseudonymised
	}
	for i := range entries {
		e := &entries[i]
		describe(&e.Author)
		if e.Deletion != nil {
			describe(&e.Deletion.By)
		}
		if e.Replies != nil {
			for j := range e.Replies.People {
				describe(&e.Replies.People[j])
			}
		}
	}
	return nil
}
