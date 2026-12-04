package api

import (
	"context"
	"github.com/jackc/pgx/v5"
	"testing"
	"time"
)

// oauthFixture creates a client and an activated grant with an access token
// for the tenant's office user and returns the grant id and the token.
func (e *itEnv) oauthFixture(t *testing.T, fx tenantFx, resource string) (grantID, token string) {
	t.Helper()
	clientID := e.scalar(t, `INSERT INTO oauth_clients (client_name, redirect_uris) VALUES ('Test','{https://client.example/cb}') RETURNING id::text`)
	t.Cleanup(func() { _, _ = e.owner.Exec(context.Background(), `DELETE FROM oauth_clients WHERE id=$1`, clientID) })
	userID := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office'`, fx.ID)
	grantID = e.scalar(t, `INSERT INTO oauth_grants (tenant_id, user_id, client_id, resource, activated_at)
		VALUES ($1,$2,$3,$4,now()) RETURNING id::text`, fx.ID, userID, clientID, resource)
	token, hash, err := newOpaqueToken(accessTokenPrefix)
	if err != nil {
		t.Fatal(err)
	}
	e.exec(t, `INSERT INTO oauth_tokens (tenant_id, grant_id, kind, token_hash, expires_at)
		VALUES ($1,$2,'access',$3,$4)`, fx.ID, grantID, hash, time.Now().Add(time.Hour))
	return grantID, token
}

func TestOAuthTablesAreTenantIsolated(t *testing.T) {
	e := newEnv(t)
	a, b := e.newTenant(t), e.newTenant(t)
	grantA, _ := e.oauthFixture(t, a, "r")
	for _, table := range []string{"oauth_grants", "oauth_codes", "oauth_tokens"} {
		e.inTenant(t, b.ID, func(tx pgx.Tx) {
			var n int
			if err := tx.QueryRow(context.Background(), `SELECT count(*) FROM `+table+` WHERE tenant_id=$1`, a.ID).Scan(&n); err != nil || n != 0 {
				t.Fatalf("tenant B sees %d rows of %s of tenant A (err %v)", n, table, err)
			}
		})
	}
	e.inTenant(t, a.ID, func(tx pgx.Tx) {
		var n int
		if err := tx.QueryRow(context.Background(), `SELECT count(*) FROM oauth_grants WHERE id=$1`, grantA).Scan(&n); err != nil || n != 1 {
			t.Fatalf("tenant A cannot see its own grant: %d %v", n, err)
		}
	})
}

func TestLookupOAuthTokenChecksAudienceExpiryRevocationAndUser(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	const resource = "https://nahbar.example/mcp"
	grantID, token := e.oauthFixture(t, fx, resource)
	hash := hashOpaqueToken(token)

	lookup := func(res string) bool {
		var id string
		err := e.app.QueryRow(context.Background(),
			`SELECT grant_id::text FROM lookup_oauth_token($1,$2)`, hash, res).Scan(&id)
		return err == nil && id == grantID
	}
	if !lookup(resource) {
		t.Fatal("a valid token must resolve")
	}
	if lookup("https://other.example/mcp") {
		t.Fatal("a token must not resolve for another audience")
	}

	e.exec(t, `UPDATE oauth_tokens SET expires_at = now() - interval '1 second' WHERE token_hash=$1`, hash)
	if lookup(resource) {
		t.Fatal("an expired token must not resolve")
	}
	e.exec(t, `UPDATE oauth_tokens SET expires_at = now() + interval '1 hour' WHERE token_hash=$1`, hash)

	e.exec(t, `UPDATE users SET active=false WHERE tenant_id=$1 AND role='office'`, fx.ID)
	if lookup(resource) {
		t.Fatal("a blocked user's token must not resolve")
	}
	e.exec(t, `UPDATE users SET active=true WHERE tenant_id=$1 AND role='office'`, fx.ID)

	e.exec(t, `UPDATE oauth_grants SET revoked_at=now() WHERE id=$1`, grantID)
	if lookup(resource) {
		t.Fatal("a revoked grant's token must not resolve")
	}
}

func TestOAuthTokenTenantResolvesCodesAndTokens(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	grantID, token := e.oauthFixture(t, fx, "r")
	e.exec(t, `INSERT INTO oauth_codes (tenant_id, grant_id, code_hash, redirect_uri, code_challenge, expires_at)
		VALUES ($1,$2,'codehash','https://client.example/cb','c', now() + interval '1 minute')`, fx.ID, grantID)
	for _, hash := range []string{hashOpaqueToken(token), "codehash"} {
		var tenant *string
		if err := e.app.QueryRow(context.Background(), `SELECT oauth_token_tenant($1)::text`, hash).Scan(&tenant); err != nil || tenant == nil || *tenant != fx.ID {
			t.Fatalf("oauth_token_tenant(%s) = %v, %v", hash, tenant, err)
		}
	}
	var tenant *string
	if err := e.app.QueryRow(context.Background(), `SELECT oauth_token_tenant('unknown')::text`).Scan(&tenant); err != nil || tenant != nil {
		t.Fatalf("unknown hash resolved to %v (%v)", tenant, err)
	}
}
