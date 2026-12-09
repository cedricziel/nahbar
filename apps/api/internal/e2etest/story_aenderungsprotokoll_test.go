//go:build e2e

package e2etest

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/retention"
)

// historyOf lists the versions of a record, newest first, with the answer's
// completeness flag.
func historyOf(t *testing.T, s *session, entity, id string) (versions []map[string]any, whole map[string]any) {
	t.Helper()
	whole = s.must(t, http.StatusOK, "GET", "/api/v1/history/"+entity+"/"+id, nil).object(t)
	for _, v := range whole["versions"].([]any) {
		versions = append(versions, v.(map[string]any))
	}
	return versions, whole
}

func fieldsOf(v map[string]any) []string {
	var out []string
	for _, f := range v["changedFields"].([]any) {
		out = append(out, f.(string))
	}
	return out
}

// versionOf reads the state a record had after the given version.
func versionOf(t *testing.T, s *session, entity, id string, version int) map[string]any {
	t.Helper()
	return s.must(t, http.StatusOK, "GET", "/api/v1/history/"+entity+"/"+id+"/"+strconv.Itoa(version), nil).object(t)
}

// ownerPool connects as the database owner, which the e2e run gets from
// MIGRATE_DATABASE_URL, to read what the application role cannot.
func ownerPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("MIGRATE_DATABASE_URL")
	if dsn == "" {
		t.Fatal("MIGRATE_DATABASE_URL is not set; the change-log stories read the database directly")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// storyAssignment is a one-hour assignment on a day far from the demo plan.
func storyAssignment(f *feldFixture, hour int) map[string]any {
	return map[string]any{
		"clientId": f.clientID, "employeeId": f.employeeID, "serviceTypeId": f.serviceTypeID,
		"weekday": isoWeekday(f.day), "startTime": hourClock(hour), "endTime": hourClock(hour + 1),
		"validFrom": day(f.day), "validTo": day(f.day), "active": true, "notes": e2ePrefix + " Protokoll " + f.run,
	}
}

func hourClock(hour int) string {
	return time.Date(2000, 1, 1, hour, 0, 0, 0, time.UTC).Format("15:04")
}

func TestStoriesAenderungsprotokoll(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	me := office.must(t, http.StatusOK, "GET", "/api/v1/me", nil).object(t)

	// Story: aenderungsprotokoll: Kunde geändert
	t.Run("Kunde geändert", func(t *testing.T) {
		client := newStoryClient()
		client["phone"] = "0211 111111"
		id := createStoryClient(t, office, client)["id"].(string)

		client["phone"] = "0211 222222"
		office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+id, client)

		versions, _ := historyOf(t, office, "client", id)
		newest := versions[0]
		if newest["op"] != "update" || newest["channel"] != "app" || newest["actorUserId"] != me["id"] ||
			!reflect.DeepEqual(fieldsOf(newest), []string{"phone"}) {
			t.Fatalf("newest version = %v, want an update by the office user through the app that changed only phone", newest)
		}
		detail := versionOf(t, office, "client", id, int(newest["version"].(float64)))
		if detail["previousState"].(map[string]any)["phone"] != "0211 111111" || detail["state"].(map[string]any)["phone"] != "0211 222222" {
			t.Fatalf("version states = %v / %v, want the old and the new phone number", detail["previousState"], detail["state"])
		}
	})

	// Story: aenderungsprotokoll: Unveränderter Wert
	t.Run("Unveränderter Wert", func(t *testing.T) {
		client := newStoryClient()
		id := createStoryClient(t, office, client)["id"].(string)
		before, _ := historyOf(t, office, "client", id)

		office.must(t, http.StatusOK, "PUT", "/api/v1/clients/"+id, client)

		after, _ := historyOf(t, office, "client", id)
		if len(after) != len(before) || after[0]["version"] != before[0]["version"] {
			t.Fatalf("history after saving the same values = %v, want it unchanged at %v", after, before)
		}
	})

	// Story: aenderungsprotokoll: Einsatzkraft fragt Verlauf ab
	t.Run("Einsatzkraft fragt Verlauf ab", func(t *testing.T) {
		field := login(t, base, envOr("E2E_FIELD_EMAIL", "feld@matthias.de"))
		visits := field.must(t, http.StatusOK, "GET", "/api/v1/visits?limit=1", nil).items(t)
		id := me["id"].(string)
		if len(visits) > 0 {
			id = visits[0]["id"].(string)
		}
		field.must(t, http.StatusForbidden, "GET", "/api/v1/history/visit/"+id, nil)
		field.must(t, http.StatusForbidden, "GET", "/api/v1/changes", nil)
	})

	// Story: aenderungsprotokoll: Fremder Mandant
	t.Run("Fremder Mandant", func(t *testing.T) {
		foreign := login(t, base, envOr("E2E_TENANT_B_EMAIL", "office@nahbar-essen.de"))
		client := newStoryClient()
		id := createStoryClient(t, foreign, client)["id"].(string)
		foreign.must(t, http.StatusOK, "GET", "/api/v1/history/client/"+id, nil)

		feed := office.must(t, http.StatusOK, "GET", "/api/v1/changes?limit=200", nil).items(t)
		for _, entry := range feed {
			if entry["entityId"] == id {
				t.Fatalf("the change log of another tenant lists %v", entry)
			}
		}
		filtered := office.must(t, http.StatusOK, "GET", "/api/v1/changes?entityId="+id, nil).items(t)
		if len(filtered) != 0 {
			t.Fatalf("filtering for a foreign record lists %v, want nothing", filtered)
		}
		office.must(t, http.StatusNotFound, "GET", "/api/v1/history/client/"+id, nil)
	})

	// Story: aenderungsprotokoll: Passwort geändert
	t.Run("Passwort geändert", func(t *testing.T) {
		acc := inviteStoryAccount(t, office, "betreuungskraft")
		oldPassword := acc.activate(t, base)
		user := acc.signIn(t, base, oldPassword, http.StatusOK)
		pool := ownerPool(t)
		var oldHash, newHash string
		if err := pool.QueryRow(context.Background(), `SELECT password_hash FROM users WHERE id=$1`, acc.id).Scan(&oldHash); err != nil {
			t.Fatal(err)
		}
		newPassword := storyPassword()
		user.must(t, http.StatusOK, "POST", "/api/v1/auth/password",
			map[string]string{"currentPassword": oldPassword, "newPassword": newPassword})
		if err := pool.QueryRow(context.Background(), `SELECT password_hash FROM users WHERE id=$1`, acc.id).Scan(&newHash); err != nil || newHash == oldHash {
			t.Fatalf("password hash after the change: %v, same as before: %v", err, newHash == oldHash)
		}

		versions, _ := historyOf(t, office, "user", acc.id)
		for _, v := range versions {
			detail := versionOf(t, office, "user", acc.id, int(v["version"].(float64)))
			raw, _ := json.Marshal(detail)
			if strings.Contains(string(raw), oldHash) || strings.Contains(string(raw), newHash) || strings.Contains(strings.ToLower(string(raw)), "password_hash") {
				t.Fatalf("version %v of the user holds a password hash: %s", v["version"], raw)
			}
		}
	})

	// Story: aenderungsprotokoll: Manipulationsversuch
	t.Run("Manipulationsversuch", func(t *testing.T) {
		dsn := os.Getenv("DATABASE_URL")
		if dsn == "" {
			t.Fatal("DATABASE_URL is not set; the change-log stories connect as the application role")
		}
		app, err := pgxpool.New(context.Background(), dsn)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(app.Close)
		tenant := me["tenantId"].(string)
		// A change the office made earlier gives the statements a row to hit.
		client := newStoryClient()
		id := createStoryClient(t, office, client)["id"].(string)
		for _, statement := range []string{
			`UPDATE entity_changes SET op = 'delete' WHERE tenant_id = $1`,
			`DELETE FROM entity_changes WHERE tenant_id = $1`,
		} {
			tx, err := app.Begin(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			// Row-level security only shows the rows of the tenant in the session.
			if _, err := tx.Exec(context.Background(), `SELECT set_config('app.tenant_id', $1, true)`, tenant); err != nil {
				t.Fatal(err)
			}
			_, err = tx.Exec(context.Background(), statement, tenant)
			_ = tx.Rollback(context.Background())
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
				t.Fatalf("%s: got %v, want the database to refuse it with insufficient privilege", statement, err)
			}
		}
		if versions, _ := historyOf(t, office, "client", id); len(versions) != 1 {
			t.Fatalf("history of the client = %v, want the creation to be still there", versions)
		}
	})
	// Story: aenderungsprotokoll: Änderung über API-Schlüssel
	t.Run("Änderung über API-Schlüssel", func(t *testing.T) {
		f := newFeldFixture(t, office, feldSpot{51.22, 6.78}, feldSpot{51.20, 6.75})
		created := office.must(t, http.StatusCreated, "POST", "/api/v1/api-keys", map[string]any{"name": e2ePrefix + " Protokoll " + f.run}).object(t)
		keyID := created["id"].(string)
		t.Cleanup(func() { office.must(t, http.StatusNoContent, "DELETE", "/api/v1/api-keys/"+keyID, nil) })
		key := &session{base: base, token: created["key"].(string), email: "api-key"}

		call := key.must(t, http.StatusOK, "POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{
			"name": "plan_visit", "arguments": map[string]any{
				"clientId": f.clientID, "employeeId": f.employeeID, "weekday": isoWeekday(f.day), "startTime": "04:00", "endTime": "05:00",
			}}}).object(t)
		if call["error"] != nil {
			t.Fatalf("plan_visit through the key: %v", call)
		}

		var found map[string]any
		for _, entry := range office.must(t, http.StatusOK, "GET", "/api/v1/changes?entity=assignment&limit=200", nil).items(t) {
			if entry["apiKeyId"] == keyID {
				found = entry
				break
			}
		}
		if found == nil {
			t.Fatalf("the change log has no entry of the key %s", keyID)
		}
		if found["channel"] != "api" {
			t.Fatalf("entry of the key = %v, want the channel api", found)
		}
		t.Cleanup(func() {
			// The list ignores a clientId query, so pick the fixture's own assignments.
			for _, a := range office.must(t, http.StatusOK, "GET", "/api/v1/assignments", nil).items(t) {
				if a["clientId"] == f.clientID {
					office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+a["id"].(string), nil)
				}
			}
		})
	})
	// Story: aenderungsprotokoll: Versionen eines Einsatzes
	t.Run("Versionen eines Einsatzes", func(t *testing.T) {
		f := newFeldFixture(t, office, feldSpot{51.22, 6.78}, feldSpot{51.20, 6.75})
		f.plan(t, 10)
		v := f.visits[10]
		office.must(t, http.StatusOK, "PUT", "/api/v1/visits/"+v.id+"/reschedule", map[string]any{
			"date": day(f.day), "startTime": "11:00", "endTime": "12:00",
		})
		office.must(t, http.StatusOK, "POST", "/api/v1/visits/"+v.id+"/cancel",
			cancelBody("client", "Arzttermin", v.start.Add(-time.Hour)))

		versions, _ := historyOf(t, office, "visit", v.id)
		if len(versions) != 3 {
			t.Fatalf("history of the visit = %v, want versions 1, 2 and 3", versions)
		}
		for i, want := range []struct {
			op     string
			fields []string
		}{{"update", []string{"status"}}, {"update", []string{"planned_start", "planned_end"}}, {"create", nil}} {
			got := versions[i]
			if got["op"] != want.op || got["version"] != float64(3-i) || got["actorUserId"] != me["id"] || got["at"] == nil {
				t.Fatalf("version %d = %v, want %s by the office user with a time", 3-i, got, want.op)
			}
			for _, field := range want.fields {
				if !slices.Contains(fieldsOf(got), field) {
					t.Fatalf("version %d changed %v, want it to include %s", 3-i, fieldsOf(got), field)
				}
			}
		}
	})

	// Story: aenderungsprotokoll: Vergleich zweier Versionen
	t.Run("Vergleich zweier Versionen", func(t *testing.T) {
		f := newFeldFixture(t, office, feldSpot{51.22, 6.78}, feldSpot{51.20, 6.75})
		pdl := login(t, base, envOr("E2E_PDL_EMAIL", "pdl@matthias.de"))
		body := storyAssignment(f, 10)
		id := office.must(t, http.StatusCreated, "POST", "/api/v1/assignments", body).object(t)["id"].(string)
		t.Cleanup(func() { office.must(t, http.StatusNoContent, "DELETE", "/api/v1/assignments/"+id, nil) })
		body["notes"] = e2ePrefix + " zweite Fassung"
		office.must(t, http.StatusOK, "PUT", "/api/v1/assignments/"+id, body)
		body["notes"] = e2ePrefix + " dritte Fassung"
		body["startTime"], body["endTime"] = "11:00", "12:00"
		office.must(t, http.StatusOK, "PUT", "/api/v1/assignments/"+id, body)

		cmp := pdl.must(t, http.StatusOK, "GET", "/api/v1/history/assignment/"+id+"/1?compare=3", nil).object(t)
		got := map[string][2]any{}
		for _, d := range cmp["differences"].([]any) {
			d := d.(map[string]any)
			got[d["field"].(string)] = [2]any{d["from"], d["to"]}
		}
		want := map[string][2]any{
			"notes":      {e2ePrefix + " Protokoll " + f.run, e2ePrefix + " dritte Fassung"},
			"start_time": {"10:00:00", "11:00:00"},
			"end_time":   {"11:00:00", "12:00:00"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("differences between version 1 and 3 = %v, want %v", got, want)
		}
	})

	// Story: aenderungsprotokoll: Gelöschter Datensatz
	t.Run("Gelöschter Datensatz", func(t *testing.T) {
		payer := office.must(t, http.StatusCreated, "POST", "/api/v1/payers", map[string]any{
			"name": e2ePrefix + " Protokoll " + strings.ToLower(rand.Text()[:8]), "type": "other",
		}).object(t)
		id := payer["id"].(string)
		office.must(t, http.StatusOK, "DELETE", "/api/v1/payers/"+id, nil)

		versions, _ := historyOf(t, office, "payer", id)
		if len(versions) != 2 || versions[0]["op"] != "delete" || versions[0]["version"] != float64(2) {
			t.Fatalf("history of the deleted payer = %v, want it to end with a delete as version 2", versions)
		}
		last := versionOf(t, office, "payer", id, 2)
		if last["state"] != nil || last["previousState"].(map[string]any)["name"] != payer["name"] {
			t.Fatalf("deleting version = %v, want the payer kept as the previous state", last)
		}
	})
	// Story: aenderungsprotokoll: Check-in mit Geotag
	t.Run("Check-in mit Geotag", func(t *testing.T) {
		desk := feldSpot{51.22, 6.78}
		f := newFeldFixture(t, office, desk, feldSpot{51.20, 6.75})
		f.plan(t, 10)
		f.publish(t)
		employee := f.login(t)
		v := f.visits[10]

		if res := feldSend(t, employee, v, "checkin", "", feldBody(v.start, desk)); res.status != http.StatusOK {
			t.Fatalf("check-in: status %d: %s", res.status, res.body)
		}

		versions, _ := historyOf(t, office, "visit", v.id)
		checkIn := versions[0]
		if !slices.Contains(fieldsOf(checkIn), "status") || !slices.Contains(fieldsOf(checkIn), "actual_start") {
			t.Fatalf("newest version = %v, want the new status and the check-in time", checkIn)
		}
		detail := versionOf(t, office, "visit", v.id, int(checkIn["version"].(float64)))
		for _, side := range []string{"state", "previousState"} {
			for field := range detail[side].(map[string]any) {
				if strings.Contains(field, "lat") || strings.Contains(field, "lng") || strings.Contains(field, "accuracy") {
					t.Fatalf("%s of the check-in holds the location field %s", side, field)
				}
			}
		}
		if detail["state"].(map[string]any)["status"] != "in_progress" {
			t.Fatalf("state after the check-in = %v, want the new status", detail["state"])
		}
	})
	// Story: aenderungsprotokoll: Frist abgelaufen
	t.Run("Frist abgelaufen", func(t *testing.T) {
		owner := ownerPool(t)
		tenant := me["tenantId"].(string)
		old, young := uuidOf(t, owner), uuidOf(t, owner)
		for id, years := range map[string]int{old: 11, young: 9} {
			if _, err := owner.Exec(context.Background(), `INSERT INTO entity_changes (tenant_id, entity, entity_id, version, op, channel, created_at)
				VALUES ($1,'client',$2,1,'create','system', now() - make_interval(years => $3))`, tenant, id, years); err != nil {
				t.Fatal(err)
			}
		}
		t.Cleanup(func() { deleteHistory(t, owner, old, young) })

		purgeHistory(t, 0)

		if kept := keptHistory(t, owner, old, young); !reflect.DeepEqual(kept, []string{young}) {
			t.Fatalf("history entries left after the retention run = %v, want only the 9 year old one %s", kept, young)
		}
	})

	// Story: aenderungsprotokoll: Historie nach Fristablauf gelöscht
	t.Run("Historie nach Fristablauf gelöscht", func(t *testing.T) {
		owner := ownerPool(t)
		payer := map[string]any{"name": e2ePrefix + " Protokoll " + strings.ToLower(rand.Text()[:8]), "type": "other"}
		id := office.must(t, http.StatusCreated, "POST", "/api/v1/payers", payer).object(t)["id"].(string)
		t.Cleanup(func() { office.must(t, http.StatusOK, "DELETE", "/api/v1/payers/"+id, nil) })
		office.must(t, http.StatusOK, "PUT", "/api/v1/payers/"+id, map[string]any{"name": payer["name"], "type": "other", "email": "alt@example.invalid"})

		if _, err := owner.Exec(context.Background(), `UPDATE entity_changes SET created_at = now() - interval '11 years' WHERE entity_id = $1`, id); err != nil {
			t.Fatal(err)
		}
		purgeHistory(t, 0)
		if kept := keptHistory(t, owner, id); len(kept) != 0 {
			t.Fatalf("the history of the payer survived the retention run: %v", kept)
		}

		office.must(t, http.StatusOK, "PUT", "/api/v1/payers/"+id, map[string]any{"name": payer["name"], "type": "other", "email": "neu@example.invalid"})
		versions, _ := historyOf(t, office, "payer", id)
		if len(versions) != 1 || versions[0]["version"] != float64(3) {
			t.Fatalf("history after the next change = %v, want the single new entry as version 3", versions)
		}
	})

	// Story: aenderungsprotokoll: Kundin anonymisiert
	t.Run("Kundin anonymisiert", func(t *testing.T) {
		owner := ownerPool(t)
		f := newFeldFixture(t, office, feldSpot{51.22, 6.78}, feldSpot{51.20, 6.75})
		// The client of this story is erased, which the fixture's own client must not be.
		person := newStoryClient()
		clientID := office.must(t, http.StatusCreated, "POST", "/api/v1/clients", person).object(t)["id"].(string)
		now := time.Now().In(time.Local)
		end := now.Add(-time.Minute)
		office.must(t, http.StatusCreated, "POST", "/api/v1/visits", map[string]any{
			"clientId": clientID, "employeeId": f.employeeID, "serviceTypeId": f.serviceTypeID,
			"actualStart": end.Add(-30 * time.Minute).Format(time.RFC3339), "actualEnd": end.Format(time.RFC3339),
			"reason": e2ePrefix + " Nachtrag " + f.run,
		})
		// The last visit lies long enough back for every retention period to be over.
		if _, err := owner.Exec(context.Background(), `UPDATE visits SET actual_start = actual_start - interval '30 years',
			actual_end = actual_end - interval '30 years', planned_start = planned_start - interval '30 years',
			planned_end = planned_end - interval '30 years' WHERE client_id = $1`, clientID); err != nil {
			t.Fatal(err)
		}
		lastName := person["lastName"].(string)
		if !strings.Contains(string(mustJSON(t, versionOf(t, office, "client", clientID, 1))), lastName) {
			t.Fatal("version 1 of the client does not hold the last name before the erasure")
		}

		res := office.must(t, http.StatusOK, "POST", "/api/v1/clients/"+clientID+"/erasure", map[string]any{"confirmName": person["firstName"].(string) + " " + lastName}).object(t)
		if steps, _ := res["steps"].([]any); !slices.Contains(steps, any("anonymize")) {
			t.Fatalf("erasure steps = %v, want the client anonymised", res["steps"])
		}

		versions, _ := historyOf(t, office, "client", clientID)
		for _, v := range versions {
			raw := mustJSON(t, versionOf(t, office, "client", clientID, int(v["version"].(float64))))
			for _, value := range []string{lastName, "Teststraße 1"} {
				if strings.Contains(string(raw), value) {
					t.Fatalf("version %v of the anonymised client still holds %q: %s", v["version"], value, raw)
				}
			}
		}
	})

	// Story: aenderungsprotokoll: Paralleler Commit
	t.Run("Paralleler Commit", func(t *testing.T) {
		owner := ownerPool(t)
		ctx := context.Background()
		first := createStoryClient(t, office, newStoryClient())["id"].(string)
		second := createStoryClient(t, office, newStoryClient())["id"].(string)
		mine := []string{first, second}
		// Both updates are version 2; their sequence numbers follow the order of the writes.
		slow, err := owner.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = slow.Rollback(ctx) }()
		fast, err := owner.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = fast.Rollback(ctx) }()
		if _, err := slow.Exec(ctx, `UPDATE clients SET notes = 'langsam' WHERE id = $1`, first); err != nil {
			t.Fatal(err)
		}
		if _, err := fast.Exec(ctx, `UPDATE clients SET notes = 'schnell' WHERE id = $1`, second); err != nil {
			t.Fatal(err)
		}
		// The later write commits first.
		if err := fast.Commit(ctx); err != nil {
			t.Fatal(err)
		}

		// The reader of the design keeps the oldest running transaction as its cursor.
		cursor := "0"
		seen := map[string]int{}
		read := func() {
			t.Helper()
			tx, err := owner.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback(ctx) }()
			var next string
			if err := tx.QueryRow(ctx, `SELECT pg_snapshot_xmin(pg_current_snapshot())::text`).Scan(&next); err != nil {
				t.Fatal(err)
			}
			rows, err := tx.Query(ctx, `SELECT entity_id::text FROM entity_changes
				WHERE entity_id = ANY($1::uuid[]) AND version = 2 AND tx_id >= $2::xid8 AND tx_id < $3::xid8`, mine, cursor, next)
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			for rows.Next() {
				var id string
				if err := rows.Scan(&id); err != nil {
					t.Fatal(err)
				}
				seen[id]++
			}
			cursor = next
		}
		read()
		if seen[second] != 0 {
			t.Fatalf("the reader delivered %v while an older transaction was still open", seen)
		}
		if err := slow.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(10 * time.Second)
		for seen[first] == 0 || seen[second] == 0 {
			if time.Now().After(deadline) {
				t.Fatalf("the reader never delivered both entries: %v", seen)
			}
			read()
			time.Sleep(50 * time.Millisecond)
		}
		for i := 0; i < 3; i++ {
			read()
		}
		if seen[first] != 1 || seen[second] != 1 {
			t.Fatalf("deliveries per entry = %v, want each exactly once", seen)
		}
	})

	// Story: aenderungsprotokoll: Fahrtbezeichnung verallgemeinert
	t.Run("Fahrtbezeichnung verallgemeinert", func(t *testing.T) {
		owner := ownerPool(t)
		ctx := context.Background()
		f := newFeldFixture(t, office, feldSpot{51.22, 6.78}, feldSpot{51.20, 6.75})
		const address = "Karl Kunde, Hauptstr. 7, 40210 Düsseldorf"
		var trip string
		// A trip from 1900 is the only one a retention of a hundred years reaches.
		if err := owner.QueryRow(ctx, `INSERT INTO trips (tenant_id, employee_id, trip_date, from_label, to_label, distance_km, rate_cents, amount_cents)
			VALUES ($1,$2,'1900-01-01',$3,$3,4.2,30,126) RETURNING id::text`, me["tenantId"], f.employeeID, address).Scan(&trip); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_, _ = owner.Exec(ctx, `DELETE FROM trips WHERE id = $1`, trip)
			deleteHistory(t, owner, trip)
		})
		holdsAddress := func() bool {
			var n int
			if err := owner.QueryRow(ctx, `SELECT count(*) FROM entity_changes WHERE entity = 'trip' AND entity_id = $1
				AND (after::text LIKE '%Hauptstr. 7%' OR before::text LIKE '%Hauptstr. 7%')`, trip).Scan(&n); err != nil {
				t.Fatal(err)
			}
			return n > 0
		}
		if !holdsAddress() {
			t.Fatal("the history of the trip does not hold its address before the retention run")
		}

		purgeHistory(t, 36500)

		var from string
		if err := owner.QueryRow(ctx, `SELECT from_label FROM trips WHERE id = $1`, trip).Scan(&from); err != nil || from != "Kunde" {
			t.Fatalf("label of the trip after the retention run = %q (%v), want Kunde", from, err)
		}
		if holdsAddress() {
			t.Fatal("a history entry of the trip still holds the original address")
		}
	})
}

func uuidOf(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(), `SELECT gen_random_uuid()::text`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func deleteHistory(t *testing.T, owner *pgxpool.Pool, ids ...string) {
	t.Helper()
	if _, err := owner.Exec(context.Background(), `DELETE FROM entity_changes WHERE entity_id = ANY($1::uuid[])`, ids); err != nil {
		t.Errorf("clean up the history: %v", err)
	}
}

// keptHistory lists which of the records still have a history entry.
func keptHistory(t *testing.T, owner *pgxpool.Pool, ids ...string) []string {
	t.Helper()
	rows, err := owner.Query(context.Background(), `SELECT DISTINCT entity_id::text FROM entity_changes WHERE entity_id = ANY($1::uuid[]) ORDER BY 1`, ids)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var kept []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		kept = append(kept, id)
	}
	return kept
}

// purgeHistory runs the retention job as the service does. No retention for
// locations (0) leaves the coordinates of the other stories alone.
func purgeHistory(t *testing.T, locationDays int) {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Fatal("DATABASE_URL is not set; the retention story runs the job against the database")
	}
	app, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if _, err := retention.Purge(context.Background(), app, time.Now(), locationDays); err != nil {
		t.Fatalf("retention run: %v", err)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
