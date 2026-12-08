package retention

import (
	"context"
	"testing"
)

// newestChange is the channel and actor name of the newest history entry of an
// entity type in the tenant.
func (e *env) newestChange(t *testing.T, tn tenant, entity string) (channel, actor string) {
	t.Helper()
	got := e.scalar(t, `SELECT channel || '|' || coalesce(actor_name, '') FROM entity_changes
		WHERE tenant_id=$1 AND entity=$2 ORDER BY seq DESC LIMIT 1`, tn.id, entity)
	for i := range got {
		if got[i] == '|' {
			return got[:i], got[i+1:]
		}
	}
	t.Fatalf("malformed %q", got)
	return "", ""
}

// Every job that changes tracked rows names itself in the history.
func TestJobsNameThemselvesInTheHistory(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	// Story: implizite-protokollierung: Aufbewahrungslauf
	t.Run("location purge", func(t *testing.T) {
		tn := e.newTenant(t)
		trip := e.geotaggedTrip(t, tn, days(200))
		if _, err := Purge(ctx, e.app, now, 90); err != nil {
			t.Fatal(err)
		}
		if got := e.scalar(t, `SELECT (from_lat IS NULL AND from_lng IS NULL AND to_lat IS NULL AND to_lng IS NULL)::text FROM trips WHERE id=$1`, trip); got != "true" {
			t.Fatal("the run did not remove the coordinates")
		}
		if ch, actor := e.newestChange(t, tn, "trip"); ch != "system" || actor != "Aufbewahrung" {
			t.Fatalf("recorded as %s/%q, want system/Aufbewahrung", ch, actor)
		}
	})
	t.Run("oauth cleanup", func(t *testing.T) {
		tn := e.newTenant(t)
		user := e.scalar(t, `INSERT INTO users (tenant_id, name, email, password_hash, role)
			VALUES ($1,'Erika','erika@'||$1||'.test','x','office') RETURNING id::text`, tn.id)
		client := e.scalar(t, `INSERT INTO oauth_clients (client_name, redirect_uris, last_used_at) VALUES ('Actor',ARRAY['https://a.example/cb'], now()) RETURNING id::text`)
		t.Cleanup(func() { _, _ = e.owner.Exec(ctx, `DELETE FROM oauth_clients WHERE id=$1`, client) })
		e.scalar(t, `INSERT INTO oauth_grants (tenant_id, user_id, client_id, resource, created_at, activated_at)
			VALUES ($1,$2,$3,'https://nahbar.example/mcp', now() - interval '91 days', now() - interval '91 days') RETURNING id::text`, tn.id, user, client)
		if _, err := PurgeOAuth(ctx, e.app, now); err != nil {
			t.Fatal(err)
		}
		if ch, actor := e.newestChange(t, tn, "oauth_grant"); ch != "system" || actor != "OAuth-Bereinigung" {
			t.Fatalf("recorded as %s/%q, want system/OAuth-Bereinigung", ch, actor)
		}
	})
	t.Run("erasure", func(t *testing.T) {
		tn := e.newTenant(t)
		e.archivedClient(t, tn, 12)
		if _, err := Erase(ctx, e.app, now); err != nil {
			t.Fatal(err)
		}
		if ch, actor := e.newestChange(t, tn, "client"); ch != "system" || actor != "Löschung" {
			t.Fatalf("recorded as %s/%q, want system/Löschung", ch, actor)
		}
	})
}
