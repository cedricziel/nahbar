package api

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// lockHolder is an open owner transaction whose locks requests queue behind,
// so a test decides when they go on.
type lockHolder struct {
	tx  pgx.Tx
	pid int
}

func (e *itEnv) holdLocks(t *testing.T) lockHolder {
	t.Helper()
	ctx := context.Background()
	tx, err := e.owner.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(ctx) })
	h := lockHolder{tx: tx}
	if err := tx.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&h.pid); err != nil {
		t.Fatal(err)
	}
	return h
}

func (h lockHolder) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := h.tx.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
}

func (h lockHolder) commit(t *testing.T) {
	t.Helper()
	if err := h.tx.Commit(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// queuedBehind counts the backends that wait for a lock of the holders,
// directly or behind another waiter.
func (e *itEnv) queuedBehind(t *testing.T, holders ...lockHolder) int {
	t.Helper()
	var pids []int32
	for _, h := range holders {
		pids = append(pids, int32(h.pid))
	}
	var n int
	if err := e.owner.QueryRow(context.Background(), `
		WITH RECURSIVE waiting(pid) AS (
			SELECT pid FROM pg_stat_activity WHERE pg_blocking_pids(pid) && $1::int[]
			UNION
			SELECT a.pid FROM pg_stat_activity a JOIN waiting w ON w.pid = ANY(pg_blocking_pids(a.pid)))
		SELECT count(*)::int FROM waiting`, pids).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func waitUntil(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !cond(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting until %s", what)
		}
	}
}

type answer struct {
	status int
	body   map[string]any
}

// callAsync sends the request from its own goroutine; the channel holds the
// answer once it is there.
func (e *itEnv) callAsync(t *testing.T, method, path, token string, body any) chan answer {
	out := make(chan answer, 1)
	go func() {
		status, res := e.call(t, method, path, token, body)
		out <- answer{status, res}
	}()
	return out
}

// Two role changes of one login end with one of the two role sets, never
// both.
func TestConcurrentRoleChangesReplaceEachOther(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	id := e.userID(t, "field@"+fx.Slug+".test")

	// A third request holds the login until both changes are under way.
	holder := e.holdLocks(t)
	holder.exec(t, `SELECT 1 FROM users WHERE id=$1 FOR UPDATE`, id)
	toPDL := e.callAsync(t, "PUT", "/api/v1/users/"+id+"/roles", office, map[string]any{"roles": []string{"pdl"}})
	toLead := e.callAsync(t, "PUT", "/api/v1/users/"+id+"/roles", office, map[string]any{"roles": []string{"teamleitung"}})
	waitUntil(t, "both changes wait", func() bool { return e.queuedBehind(t, holder) == 2 })
	holder.commit(t)

	for _, res := range []answer{<-toPDL, <-toLead} {
		if res.status != 200 {
			t.Fatalf("status %d: %v", res.status, res.body)
		}
	}
	roles := e.scalar(t, `SELECT string_agg(role_key, ',' ORDER BY role_key) FROM user_roles WHERE user_id=$1`, id)
	if roles != "pdl" && roles != "teamleitung" {
		t.Fatalf("the login holds %s", roles)
	}
}

// Spec: Keine Rechteausweitung – Letztes Büro. Of two blocks that each take
// one of the last two office logins, one must fail, even when the first one
// read its login while a concurrent unblock had not committed yet.
func TestConcurrentBlocksKeepAnOffice(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	office := fx.Tokens["office"]
	all := Grants{}
	for _, p := range permissions {
		all[p.Key] = ScopeAll
	}
	e.expect(t, 201, "POST", "/api/v1/roles", office, map[string]any{"key": "alles", "name": "Alles", "kind": "personal",
		"permissions": all.grantStrings()})
	pdlEmail := "pdl@" + fx.Slug + ".test"
	e.expect(t, 200, "PUT", "/api/v1/users/"+e.userID(t, pdlEmail)+"/roles", office, map[string]any{"roles": []string{"alles"}})
	admin := e.token(t, pdlEmail)
	b := e.userID(t, "office@"+fx.Slug+".test")
	created := e.expect(t, 201, "POST", "/api/v1/users", office, map[string]any{
		"email": "buero2@" + fx.Slug + ".test", "roles": []string{"buero"}, "employeeId": e.addEmployee(t, fx.ID, "")})
	a := created["user"].(map[string]any)["id"].(string)
	e.expect(t, 200, "POST", "/api/v1/users/"+a+"/block", admin, nil)
	e.addLink(t, fx.ID, "buero2@"+fx.Slug+".test", "invite", "1 day")

	// An unblock of a is under way while its block starts; the open link of
	// a holds the block back once that unblock has committed.
	unblock := e.holdLocks(t)
	unblock.exec(t, `UPDATE users SET active = true WHERE id=$1`, a)
	link := e.holdLocks(t)
	link.exec(t, `SELECT 1 FROM password_tokens WHERE user_id=$1 FOR UPDATE`, a)
	blockA := e.callAsync(t, "POST", "/api/v1/users/"+a+"/block", admin, nil)
	waitUntil(t, "the block of a waits", func() bool { return e.queuedBehind(t, unblock, link) == 1 })
	unblock.commit(t)
	blockB := e.callAsync(t, "POST", "/api/v1/users/"+b+"/block", admin, nil)
	waitUntil(t, "the block of b is done or waits", func() bool { return len(blockB) == 1 || e.queuedBehind(t, link) == 2 })
	link.commit(t)

	statuses := []int{}
	for _, res := range []answer{<-blockA, <-blockB} {
		statuses = append(statuses, res.status)
		if res.status == 409 && res.body["reason"] != "last_office" {
			t.Errorf("409 for %v", res.body)
		}
	}
	slices.Sort(statuses)
	if !slices.Equal(statuses, []int{200, 409}) {
		t.Fatalf("statuses %v, want one 200 and one 409", statuses)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM users u JOIN user_roles ur ON ur.user_id = u.id AND ur.role_key = 'buero'
		WHERE u.active AND u.tenant_id=$1`, fx.ID); n != "1" {
		t.Fatalf("%s active office logins", n)
	}
}

// Spec: Keine Rechteausweitung. A role widened while it is assigned is
// checked as widened.
func TestAssignmentSeesAConcurrentlyWidenedRole(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	e.expect(t, 201, "POST", "/api/v1/roles", fx.Tokens["office"], map[string]any{"key": "feiertage", "name": "Feiertage",
		"kind": "personal", "permissions": []string{"feiertage.lesen"}})
	id := e.userID(t, "field@"+fx.Slug+".test")

	// The edit locks the role as PUT /roles/{key} does and grants what the
	// assigning pdl lacks.
	edit := e.holdLocks(t)
	edit.exec(t, `SELECT 1 FROM roles WHERE tenant_id=$1 AND key='feiertage' FOR UPDATE`, fx.ID)
	edit.exec(t, `UPDATE roles SET permissions = '{feiertage.lesen,rollen.verwalten}' WHERE tenant_id=$1 AND key='feiertage'`, fx.ID)
	assign := e.callAsync(t, "PUT", "/api/v1/users/"+id+"/roles", fx.Tokens["pdl"], map[string]any{"roles": []string{"feiertage"}})
	waitUntil(t, "the assignment waits", func() bool { return e.queuedBehind(t, edit) == 1 })
	edit.commit(t)

	if res := <-assign; res.status != 403 {
		t.Fatalf("status %d, want 403: %v", res.status, res.body)
	}
	if roles := e.scalar(t, `SELECT string_agg(role_key, ',') FROM user_roles WHERE user_id=$1`, id); roles != "betreuungskraft" {
		t.Fatalf("the login holds %s", roles)
	}
}
