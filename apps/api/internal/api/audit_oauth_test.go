package api

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/auth"
	"matthias/api/internal/config"
)

func TestAuditRecordsTheOAuthGrant(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	grantID, _ := e.oauthFixture(t, fx, "r")
	s := New(config.Config{JWTSecret: testSecret}, e.app)
	userID := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office'`, fx.ID)
	e.inTenant(t, fx.ID, func(tx pgx.Tx) {
		claims := callerAs("office", auth.Claims{TenantID: fx.ID, UserID: userID, OAuthGrantID: grantID})
		s.auditAs(context.Background(), tx, claims, "oauth.test", "oauth_grant", grantID, nil, map[string]any{"k": "v"})
		var got string
		if err := tx.QueryRow(context.Background(), `SELECT oauth_grant_id::text || '|' || role || '|' || coalesce(api_key_id::text,'') FROM audit_log WHERE action='oauth.test'`).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != grantID+"|buero|" {
			t.Fatalf("audit row %q", got)
		}
	})
}
