package erasure

import (
	"context"
	"os"
	"slices"
	"testing"

	"matthias/api/internal/db"
)

// trackedEntitiesOf lists the history entities of the tables that reference
// the table of the kind and have a change trigger, which a new table gets from
// its migration.
func trackedEntitiesOf(t *testing.T, kind Kind) []string {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	pool, err := db.Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	rows, err := pool.Query(context.Background(), `
		SELECT DISTINCT split_part(encode(g.tgargs, 'escape'), '\000', 1)
		FROM pg_trigger g
		JOIN pg_class c ON c.oid=g.tgrelid
		JOIN pg_constraint k ON k.conrelid=c.oid AND k.contype='f' AND k.confrelid=('public.' || $1)::regclass
		WHERE g.tgname='entity_change' AND NOT g.tgisinternal
		ORDER BY 1`, kind.Table())
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var entity string
		if err := rows.Scan(&entity); err != nil {
			t.Fatal(err)
		}
		out = append(out, entity)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// A table that points at a client or an employee holds rows of that person. If
// the erasure forgets it, its history keeps them. A new table must either join
// the erasure or be named here with the reason it is not deleted with the record.
func TestEveryTrackedTableOfAPersonIsCoveredByTheirErasure(t *testing.T) {
	kept := map[Kind]map[string]string{
		Client:   {loginEntity: "logins are kept and pseudonymised"},
		Employee: {
			loginEntity:        "logins are kept and pseudonymised",
			"client_care_slot": "the regular carer of a slot is a reference by id; deleting the employee clears it, anonymising keeps a pseudonymous id",
		},
	}
	for _, kind := range []Kind{Client, Employee} {
		for _, entity := range trackedEntitiesOf(t, kind) {
			if slices.Contains(deletedWithRecord[kind], entity) || kept[kind][entity] != "" {
				continue
			}
			t.Errorf("%s has rows of a %s but the erasure of a %s neither deletes them with the record nor lists why it keeps them",
				entity, kind, kind)
		}
	}
}
