package retention

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/db"
)

// historyAge inserts one change and one event of the tenant, created years ago.
func (e *env) historyAge(t *testing.T, tn tenant, years int) {
	t.Helper()
	e.scalar(t, `INSERT INTO entity_changes (tenant_id, entity, entity_id, version, op, channel, created_at)
		VALUES ($1,'client',gen_random_uuid(),1,'create','system', now() - make_interval(years => $2)) RETURNING seq::text`, tn.id, years)
	e.scalar(t, `INSERT INTO audit_log (tenant_id, action, entity, created_at)
		VALUES ($1,'update','client', now() - make_interval(years => $2)) RETURNING seq::text`, tn.id, years)
}

func (e *env) historyCount(t *testing.T, tn tenant) string {
	t.Helper()
	return e.scalar(t, `SELECT (SELECT count(*) FROM entity_changes WHERE tenant_id=$1 AND entity='client' AND created_at < now() - interval '1 day')::text
		|| '/' || (SELECT count(*) FROM audit_log WHERE tenant_id=$1 AND created_at < now() - interval '1 day')::text`, tn.id)
}

func TestPurgeDeletesHistoryAfterTenYears(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	e.historyAge(t, tn, 11)
	e.historyAge(t, tn, 9)
	if got := e.historyCount(t, tn); got != "2/2" {
		t.Fatalf("fixture: %s", got)
	}

	res, err := Purge(context.Background(), e.app, now, 90)
	if err != nil {
		t.Fatal(err)
	}
	if res.HistoryChanges < 1 || res.HistoryEvents < 1 {
		t.Fatalf("result %+v, want the expired change and event counted", res)
	}
	if got := e.historyCount(t, tn); got != "1/1" {
		t.Fatalf("after the purge %s old changes/events remain, want only the 9 year old ones (1/1)", got)
	}
}

func TestPurgeDeletesHistoryEvenWithoutLocationRetention(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	e.historyAge(t, tn, 11)
	if _, err := Purge(context.Background(), e.app, now, 0); err != nil {
		t.Fatal(err)
	}
	if got := e.historyCount(t, tn); got != "0/0" {
		t.Fatalf("history older than ten years survived: %s", got)
	}
}

func TestHistoryFunctionsRefuseForeignTenantsAndYoungHistory(t *testing.T) {
	e := newEnv(t)
	mine, other := e.newTenant(t), e.newTenant(t)
	e.historyAge(t, other, 11)
	ctx := context.Background()
	tx, err := e.app.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, mine.id); err != nil {
		t.Fatal(err)
	}
	for name, sql := range map[string]string{
		"another tenant":           `SELECT * FROM purge_expired_history('` + other.id + `', now() - interval '10 years')`,
		"a cutoff under ten years": `SELECT * FROM purge_expired_history('` + mine.id + `', now() - interval '9 years')`,
		"trips of another tenant":  `SELECT redact_trip_labels_in_history('` + other.id + `', ARRAY[gen_random_uuid()])`,
	} {
		sp, err := tx.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := sp.Exec(ctx, sql); err == nil {
			t.Errorf("%s was accepted", name)
		}
		_ = sp.Rollback(ctx)
	}
	if got := e.historyCount(t, other); got != "1/1" {
		t.Fatalf("the other tenant's history changed: %s", got)
	}
}

func TestPurgeRedactsTripLabelsInTheHistoryToo(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	const home, office, client = "Musterweg 1, 40210 Düsseldorf", "Bürostraße 5, 40213 Düsseldorf", "Karl Kunde, Hauptstr. 7"
	e.scalar(t, `UPDATE employees SET home_address=$1 WHERE id=$2 RETURNING id::text`, home, tn.employee)
	e.scalar(t, `UPDATE tenants SET office_address=$1 WHERE id=$2 RETURNING id::text`, office, tn.id)
	old := e.tripWithLabels(t, tn, days(100), home, client)
	kept := e.tripWithLabels(t, tn, days(100), home, client)
	e.statementFor(t, tn, kept, "approved")

	if _, err := Purge(context.Background(), e.app, now, 90); err != nil {
		t.Fatal(err)
	}

	history := func(id string) string {
		return e.scalar(t, `SELECT coalesce(string_agg(coalesce(before::text,'') || coalesce(after::text,''), ' '), '')
			FROM entity_changes WHERE tenant_id=$1 AND entity='trip' AND entity_id=$2`, tn.id, id)
	}
	got := history(old)
	for _, address := range []string{home, client} {
		if strings.Contains(got, address) {
			t.Errorf("the history of the generalised trip still holds %q: %s", address, got)
		}
	}
	if !strings.Contains(got, `"from_label": "Wohnung"`) || !strings.Contains(got, `"to_label": "Kunde"`) {
		t.Errorf("the history does not show the generalised labels: %s", got)
	}
	if versions := e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE entity_id=$1`, old); versions != "2" {
		t.Errorf("the label change recorded %s entries, want creation and the generalisation", versions)
	}
	if channel := e.scalar(t, `SELECT channel FROM entity_changes WHERE entity_id=$1 AND version=2`, old); channel != "system" {
		t.Errorf("the retention job recorded its change on channel %q, want system", channel)
	}
	if got := history(kept); !strings.Contains(got, home) {
		t.Errorf("a trip in an approved statement must keep its history: %s", got)
	}
}

// inTenant runs fn as the application role in a tenant transaction that is committed.
func (e *env) inTenant(t *testing.T, tenantID string, fn func(tx pgx.Tx)) {
	t.Helper()
	ctx := context.Background()
	tx, err := e.app.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := db.WithActor(ctx, tx, db.Actor{TenantID: tenantID, Channel: "app"}); err != nil {
		t.Fatal(err)
	}
	fn(tx)
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestDeletedHistoryKeepsCountingVersions(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	e.scalar(t, `UPDATE clients SET notes='eins' WHERE id=$1 RETURNING id::text`, tn.client)
	e.scalar(t, `UPDATE clients SET notes='zwei' WHERE id=$1 RETURNING id::text`, tn.client)
	e.scalar(t, `UPDATE clients SET archived_at=now() WHERE id=$1 RETURNING id::text`, tn.client)
	before := e.scalar(t, `SELECT max(version)::text FROM entity_changes WHERE entity_id=$1`, tn.client)

	var removed int64
	e.inTenant(t, tn.id, func(tx pgx.Tx) {
		if err := tx.QueryRow(context.Background(), `SELECT delete_entity_history($1, 'client', ARRAY[$2::uuid])`, tn.id, tn.client).Scan(&removed); err != nil {
			t.Fatal(err)
		}
	})
	if removed != 4 || e.scalar(t, `SELECT count(*)::text FROM entity_changes WHERE entity_id=$1`, tn.client) != "0" {
		t.Fatalf("removed %d entries, want all 4 (creation, two changes and the archiving)", removed)
	}

	e.scalar(t, `UPDATE clients SET notes='drei' WHERE id=$1 RETURNING id::text`, tn.client)
	got := e.scalar(t, `SELECT version::text FROM entity_changes WHERE entity_id=$1`, tn.client)
	if want := e.scalar(t, `SELECT ($1::int + 1)::text`, before); got != want {
		t.Fatalf("the next change got version %s, want %s: a version must never be issued twice", got, want)
	}
}

func TestScrubbedHistoryHasNoValueOfTheNamedFields(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	e.scalar(t, `UPDATE clients SET phone='0211 123456', city='Düsseldorf' WHERE id=$1 RETURNING id::text`, tn.client)

	// Like the anonymisation: the change runs first, then the scrub in the same
	// transaction, so the entry the change itself wrote is covered.
	e.inTenant(t, tn.id, func(tx pgx.Tx) {
		ctx := context.Background()
		if _, err := tx.Exec(ctx, `UPDATE clients SET first_name='Anonym', last_name='K-1', phone='', anonymized_at=now() WHERE id=$1`, tn.client); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `SELECT scrub_entity_history($1, 'client', ARRAY[$2::uuid], ARRAY['first_name','last_name','phone'])`, tn.id, tn.client); err != nil {
			t.Fatal(err)
		}
	})

	var entries int
	var leaked bool
	if err := e.owner.QueryRow(context.Background(), `
		SELECT count(*), coalesce(bool_or(coalesce(before::text,'') || coalesce(after::text,'') ~ 'Karl|Kunde|0211 123456'), false)
		FROM entity_changes WHERE entity_id=$1`, tn.client).Scan(&entries, &leaked); err != nil {
		t.Fatal(err)
	}
	if entries != 3 || leaked {
		t.Fatalf("%d entries, leaked=%v: want creation, two changes and no name or phone number in any of them", entries, leaked)
	}
	if city := e.scalar(t, `SELECT after->>'city' FROM entity_changes WHERE entity_id=$1 AND version=2`, tn.client); city != "Düsseldorf" {
		t.Errorf("a field that was not named lost its value: %q", city)
	}
	if first := e.scalar(t, `SELECT coalesce(after->>'first_name','<null>') FROM entity_changes WHERE entity_id=$1 AND version=3`, tn.client); first != "<null>" {
		t.Errorf("the entry of the anonymising change holds %q", first)
	}
}

func TestHistoryErasureFunctionsRefuseOtherTenants(t *testing.T) {
	e := newEnv(t)
	mine, other := e.newTenant(t), e.newTenant(t)
	ctx := context.Background()
	tx, err := e.app.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, mine.id); err != nil {
		t.Fatal(err)
	}
	for name, sql := range map[string]string{
		"deleting the history of another tenant":  `SELECT delete_entity_history('` + other.id + `', 'client', ARRAY['` + other.client + `'::uuid])`,
		"scrubbing the history of another tenant": `SELECT scrub_entity_history('` + other.id + `', 'client', ARRAY['` + other.client + `'::uuid], ARRAY['first_name'])`,
	} {
		sp, err := tx.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := sp.Exec(ctx, sql); err == nil {
			t.Errorf("%s was accepted", name)
		}
		_ = sp.Rollback(ctx)
	}
}

// The functions change history for the erasure only. A call for a record that
// is live and untouched by an erasure is refused, so a caller that went around
// the application cannot wipe the history of a record in use.
func TestHistoryErasureFunctionsRefuseLiveRecords(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	user := e.scalar(t, `INSERT INTO users (tenant_id, email, name, role, client_id) VALUES ($1,'live@example.test','Live','client',$2) RETURNING id::text`, tn.id, tn.client)
	live := map[string]string{
		"deleting the history of a live client":    `SELECT delete_entity_history($1, 'client', ARRAY['` + tn.client + `'::uuid])`,
		"scrubbing the history of a live client":   `SELECT scrub_entity_history($1, 'client', ARRAY['` + tn.client + `'::uuid], ARRAY['first_name'])`,
		"scrubbing the history of a live employee": `SELECT scrub_entity_history($1, 'employee', ARRAY['` + tn.employee + `'::uuid], ARRAY['first_name'])`,
		"scrubbing the history of a live login":    `SELECT scrub_entity_history($1, 'user', ARRAY['` + user + `'::uuid], ARRAY['name'])`,
		"renaming the actor of a live login":       `SELECT pseudonymize_history_actors($1, ARRAY['` + user + `'::uuid])`,
		"deleting the history of an unknown kind":  `SELECT delete_entity_history($1, 'tenant', ARRAY['` + tn.id + `'::uuid])`,
	}
	try := func(sql string) error {
		var err error
		e.inTenant(t, tn.id, func(tx pgx.Tx) {
			ctx := context.Background()
			sp, berr := tx.Begin(ctx)
			if berr != nil {
				t.Fatal(berr)
			}
			_, err = sp.Exec(ctx, sql, tn.id)
			_ = sp.Rollback(ctx)
		})
		return err
	}
	for name, sql := range live {
		if err := try(sql); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}

	// Once an erasure has reached the record, the same calls are accepted.
	e.scalar(t, `UPDATE clients SET archived_at=now() WHERE id=$1 RETURNING id::text`, tn.client)
	e.scalar(t, `UPDATE users SET email='geloescht-x@invalid' WHERE id=$1 RETURNING id::text`, user)
	for name, sql := range map[string]string{
		"scrubbing an archived client":          live["scrubbing the history of a live client"],
		"deleting an archived client":           live["deleting the history of a live client"],
		"scrubbing an erased login":             live["scrubbing the history of a live login"],
		"renaming the actor of an erased login": live["renaming the actor of a live login"],
	} {
		if err := try(sql); err != nil {
			t.Errorf("%s was refused: %v", name, err)
		}
	}
	if err := try(live["scrubbing the history of a live employee"]); err == nil {
		t.Error("archiving the client opened the history of an unrelated employee")
	}
}
