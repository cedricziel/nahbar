package retention

import (
	"context"
	"testing"
)

func TestPurgeOAuthRemovesDeadCredentialsAndKeepsWhatReuseDetectionNeeds(t *testing.T) {
	e := newEnv(t)
	tn := e.newTenant(t)
	user := e.scalar(t, `INSERT INTO users (tenant_id, name, email, password_hash, role)
		VALUES ($1,'Erika','erika@'||$1||'.test','x','office') RETURNING id::text`, tn.id)
	client := e.scalar(t, `INSERT INTO oauth_clients (client_name, redirect_uris, last_used_at) VALUES ('Retention',ARRAY['https://a.example/cb'], now()) RETURNING id::text`)
	t.Cleanup(func() { _, _ = e.owner.Exec(context.Background(), `DELETE FROM oauth_clients WHERE id=$1`, client) })

	grant := func(created, activated string) string {
		return e.scalar(t, `INSERT INTO oauth_grants (tenant_id, user_id, client_id, resource, created_at, activated_at)
			VALUES ($1,$2,$3,'https://nahbar.example/mcp', now() - $4::interval, now() - nullif($5, '')::interval)
			RETURNING id::text`, tn.id, user, client, created, activated)
	}
	token := func(grantID, kind, expires string, used bool) string {
		return e.scalar(t, `INSERT INTO oauth_tokens (tenant_id, grant_id, kind, token_hash, expires_at, used_at)
			VALUES ($1,$2,$3,md5(random()::text), now() + $4::interval, CASE WHEN $5 THEN now() END) RETURNING id::text`,
			tn.id, grantID, kind, expires, used)
	}
	live := grant("10 days", "10 days")
	expiredAccess := token(live, "access", "-1 minute", false)
	liveAccess := token(live, "access", "30 minutes", false)
	expiredRefresh := token(live, "refresh", "-1 day", true)
	usedRefresh := token(live, "refresh", "5 days", true)
	liveRefresh := token(live, "refresh", "20 days", false)
	oldCode := e.scalar(t, `INSERT INTO oauth_codes (tenant_id, grant_id, code_hash, redirect_uri, code_challenge, expires_at)
		VALUES ($1,$2,md5(random()::text),'https://a.example/cb','c', now() - interval '2 hours') RETURNING id::text`, tn.id, live)
	abandoned := grant("2 days", "")
	fresh := grant("1 hour", "")
	tooOld := grant("91 days", "91 days")

	res, err := PurgeOAuth(context.Background(), e.app, now)
	if err != nil {
		t.Fatal(err)
	}
	if res.Tokens < 2 || res.Codes < 1 || res.Grants < 2 {
		t.Errorf("counts %+v", res)
	}
	exists := func(table, id string) bool {
		return e.scalar(t, `SELECT EXISTS(SELECT 1 FROM `+table+` WHERE id=$1)::text`, id) == "true"
	}
	for name, tc := range map[string]struct {
		table, id string
		kept      bool
	}{
		"expired access token":                {"oauth_tokens", expiredAccess, false},
		"live access token":                   {"oauth_tokens", liveAccess, true},
		"expired refresh token":               {"oauth_tokens", expiredRefresh, false},
		"rotated refresh token before expiry": {"oauth_tokens", usedRefresh, true},
		"live refresh token":                  {"oauth_tokens", liveRefresh, true},
		"expired code":                        {"oauth_codes", oldCode, false},
		"live grant":                          {"oauth_grants", live, true},
		"grant nobody redeemed":               {"oauth_grants", abandoned, false},
		"grant still being authorised":        {"oauth_grants", fresh, true},
		"grant past its lifetime":             {"oauth_grants", tooOld, false},
	} {
		if got := exists(tc.table, tc.id); got != tc.kept {
			t.Errorf("%s: exists=%v, want %v", name, got, tc.kept)
		}
	}
}

func TestPurgeOAuthRemovesClientsNobodyUsed(t *testing.T) {
	e := newEnv(t)
	insert := func(age string, used bool) string {
		id := e.scalar(t, `INSERT INTO oauth_clients (client_name, redirect_uris, created_at, last_used_at)
			VALUES ('Retention clients',ARRAY['https://a.example/cb'], now() - $1::interval, CASE WHEN $2 THEN now() - $1::interval END)
			RETURNING id::text`, age, used)
		t.Cleanup(func() { _, _ = e.owner.Exec(context.Background(), `DELETE FROM oauth_clients WHERE id=$1`, id) })
		return id
	}
	unused, young, usedOnce := insert("2 days", false), insert("1 hour", false), insert("200 days", true)

	res, err := PurgeOAuth(context.Background(), e.app, now)
	if err != nil {
		t.Fatal(err)
	}
	if res.Clients < 1 {
		t.Errorf("counts %+v", res)
	}
	exists := func(id string) bool {
		return e.scalar(t, `SELECT EXISTS(SELECT 1 FROM oauth_clients WHERE id=$1)::text`, id) == "true"
	}
	if exists(unused) {
		t.Error("a client never used and older than a day was kept")
	}
	if !exists(young) || !exists(usedOnce) {
		t.Error("a young or used client was deleted")
	}
}
