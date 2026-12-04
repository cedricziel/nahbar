package api

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"testing"

	"matthias/api/internal/config"
)

const newPassword = "Wolke-Tasse-Baum"

// addLink stores a password link for the user with email and returns its secret.
func (e *itEnv) addLink(t *testing.T, tenantID, email, purpose, validFor string) string {
	t.Helper()
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	secret := hex.EncodeToString(b)
	e.exec(t, `INSERT INTO password_tokens (tenant_id, user_id, purpose, token_hash, expires_at)
		SELECT $1, id, $3, $4, now() + $5::interval FROM users WHERE email=$2`,
		tenantID, email, purpose, hashAPIKey(secret), validFor)
	return secret
}

func (e *itEnv) login(t *testing.T, email, password string) int {
	t.Helper()
	status, _ := e.call(t, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": password})
	return status
}

func TestSetPasswordWithALink(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	email := "field@" + fx.Slug + ".test"
	link := e.addLink(t, fx.ID, email, "reset", "72 hours")

	e.expect(t, 400, "POST", "/api/v1/auth/set-password", "", map[string]string{"token": link, "password": "Passwort123"})
	e.expect(t, 204, "POST", "/api/v1/auth/set-password", "", map[string]string{"token": link, "password": newPassword})

	if got := e.login(t, email, newPassword); got != 200 {
		t.Fatalf("login with the new password: status %d", got)
	}
	if got := e.login(t, email, testPassword); got != 401 {
		t.Fatalf("login with the old password: status %d, want 401", got)
	}
	e.expect(t, 401, "GET", "/api/v1/me", fx.Tokens["field"], nil)

	used := e.expect(t, 400, "POST", "/api/v1/auth/set-password", "", map[string]string{"token": link, "password": "Anderes-Passwort-1"})
	unknown := e.expect(t, 400, "POST", "/api/v1/auth/set-password", "", map[string]string{"token": "unknown", "password": "Anderes-Passwort-1"})
	if used["error"] != unknown["error"] {
		t.Errorf("a used link answers %q, an unknown one %q", used["error"], unknown["error"])
	}

	audit := e.scalar(t, `SELECT action || ' ' || after::text FROM audit_log
		WHERE tenant_id=$1 AND entity='user' AND entity_id=(SELECT id FROM users WHERE email=$2)`, fx.ID, email)
	if audit != `set_password {"purpose": "reset"}` {
		t.Errorf("audit entry %q", audit)
	}
}

func TestDeadLinksCannotSetAPassword(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	email := "client@" + fx.Slug + ".test"
	expired := e.addLink(t, fx.ID, email, "invite", "-1 minute")
	blocked := e.addLink(t, fx.ID, email, "invite", "1 hour")
	e.exec(t, `UPDATE users SET active=false WHERE email=$1`, email)

	for name, link := range map[string]string{"expired": expired, "blocked user": blocked} {
		out := e.expect(t, 400, "POST", "/api/v1/auth/set-password", "", map[string]string{"token": link, "password": newPassword})
		if out["error"] != "invalid or expired link" {
			t.Errorf("%s: error %q", name, out["error"])
		}
	}
	e.exec(t, `UPDATE users SET active=true WHERE email=$1`, email)
	if got := e.login(t, email, testPassword); got != 200 {
		t.Fatalf("the password changed through a dead link: login status %d", got)
	}
}

func TestSetPasswordIsRateLimited(t *testing.T) {
	e := newEnvWith(t, func(c *config.Config) { c.LoginMaxFailures, c.LoginWindowMinutes = 2, 15 })
	body := map[string]string{"token": "guess", "password": newPassword}
	e.expect(t, 400, "POST", "/api/v1/auth/set-password", "", body)
	e.expect(t, 400, "POST", "/api/v1/auth/set-password", "", body)
	status, _ := e.call(t, "POST", "/api/v1/auth/set-password", "", body)
	if status != 429 {
		t.Fatalf("third guess: status %d, want 429", status)
	}
}

func TestChangeOwnPassword(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	email := "client@" + fx.Slug + ".test"
	old := fx.Tokens["client"]

	e.expect(t, 400, "POST", "/api/v1/auth/password", old, map[string]string{"currentPassword": "wrong-password", "newPassword": newPassword})
	e.expect(t, 400, "POST", "/api/v1/auth/password", old, map[string]string{"currentPassword": testPassword, "newPassword": "zu-kurz"})
	out := e.expect(t, 200, "POST", "/api/v1/auth/password", old, map[string]string{"currentPassword": testPassword, "newPassword": newPassword})

	e.expect(t, 401, "GET", "/api/v1/me", old, nil)
	e.expect(t, 200, "GET", "/api/v1/me", out["token"].(string), nil)
	if got := e.login(t, email, newPassword); got != 200 {
		t.Fatalf("login with the new password: status %d", got)
	}
	if got := e.login(t, email, testPassword); got != 401 {
		t.Fatalf("login with the old password: status %d, want 401", got)
	}
	audit := e.scalar(t, `SELECT string_agg(action || coalesce(after::text, ''), ',') FROM audit_log WHERE tenant_id=$1 AND entity='user'`, fx.ID)
	if audit != "change_password" {
		t.Errorf("audit entries %q", audit)
	}
	if strings.Contains(audit, newPassword) {
		t.Error("the audit trail contains the password")
	}
}

func TestChangeOwnPasswordIsRateLimited(t *testing.T) {
	e := newEnvWith(t, func(c *config.Config) { c.LoginMaxFailures, c.LoginWindowMinutes = 2, 15 })
	fx := e.newTenant(t)
	body := map[string]string{"currentPassword": "wrong-password", "newPassword": newPassword}
	e.expect(t, 400, "POST", "/api/v1/auth/password", fx.Tokens["office"], body)
	e.expect(t, 400, "POST", "/api/v1/auth/password", fx.Tokens["office"], body)
	e.expect(t, 429, "POST", "/api/v1/auth/password", fx.Tokens["office"],
		map[string]string{"currentPassword": testPassword, "newPassword": newPassword})
}
