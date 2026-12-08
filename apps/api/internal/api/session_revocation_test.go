package api

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/auth"
	"matthias/api/internal/config"
	"matthias/api/internal/zone"
)

const unknownUserID = "00000000-0000-4000-8000-000000000000"

var mcpPing = map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}

// sign issues a token for an arbitrary user, bypassing the login.
func (e *itEnv) sign(t *testing.T, userID, tenantID string) string {
	t.Helper()
	tok, err := auth.NewToken(testSecret, auth.Claims{UserID: userID, TenantID: tenantID}, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func TestBlockingALoginRevokesItsTokensAndKeys(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	token := fx.Tokens["field"]
	email := "field@" + fx.Slug + ".test"
	key := e.expect(t, 201, "POST", "/api/v1/api-keys", fx.Tokens["office"], map[string]any{"name": "probe"})["key"].(string)
	officeEmail := "office@" + fx.Slug + ".test"
	e.expect(t, 200, "POST", "/mcp", key, mcpPing)

	e.exec(t, `UPDATE users SET active=false WHERE lower(email) IN (lower($1), lower($2))`, email, officeEmail)

	e.expect(t, 401, "GET", "/api/v1/me", token, nil)
	e.expect(t, 401, "POST", "/mcp", token, mcpPing)
	e.expect(t, 401, "POST", "/mcp", key, mcpPing)
	e.expect(t, 401, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})
}

func TestEmployeesCannotSignInAfterTheirExitDate(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	email := "field@" + fx.Slug + ".test"
	token := fx.Tokens["field"]

	e.exec(t, `UPDATE employees SET start_date='2020-01-01', exit_date=(now() AT TIME ZONE '`+zone.Name()+`')::date WHERE id=$1`, fx.EmployeeID)
	e.expect(t, 200, "GET", "/api/v1/me", token, nil)

	e.exec(t, `UPDATE employees SET exit_date=(now() AT TIME ZONE '`+zone.Name()+`')::date - 1 WHERE id=$1`, fx.EmployeeID)
	e.expect(t, 401, "GET", "/api/v1/me", token, nil)
	e.expect(t, 401, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})
}

// The exit date ends at midnight of the service zone (TZ), not of a zone the
// SQL fixes for itself. Two zones 25 hours apart never share a calendar day,
// so at any wall-clock time at least one of them differs from Europe/Berlin
// and from UTC; CI runs with TZ unset, which is UTC.
func TestExitDateEndsAtMidnightOfTheServiceZone(t *testing.T) {
	for _, name := range []string{"Pacific/Kiritimati", "Pacific/Pago_Pago"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("TZ", name)
			e := newEnvWith(t, func(c *config.Config) { c.PublicBaseURL = "https://nahbar.example" })
			fx := e.newTenant(t)
			sender := &recordingDeliverySender{}
			e.srv.delivery = sender
			email := "field@" + fx.Slug + ".test"
			token := fx.Tokens["field"]
			today := `(now() AT TIME ZONE '` + name + `')::date`

			e.exec(t, `UPDATE employees SET start_date='2020-01-01', exit_date=`+today+` WHERE id=$1`, fx.EmployeeID)
			e.expect(t, 200, "GET", "/api/v1/me", token, nil)
			e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})
			e.expect(t, 202, "POST", forgotPasswordPath, "", map[string]string{"email": email, "channel": "email"})
			e.srv.passwordResets.jobs.Wait()
			if len(sender.messages) != 1 {
				t.Fatalf("got %d reset deliveries on the exit date, want 1", len(sender.messages))
			}

			e.exec(t, `UPDATE employees SET exit_date=`+today+` - 1 WHERE id=$1`, fx.EmployeeID)
			e.expect(t, 401, "GET", "/api/v1/me", token, nil)
			e.expect(t, 401, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})
		})
	}
}

func TestBumpingTheTokenVersionRevokesEarlierTokens(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	email := "teamlead@" + fx.Slug + ".test"
	old := fx.Tokens["teamlead"]

	e.exec(t, `UPDATE users SET token_version = token_version + 1 WHERE email=$1`, email)

	e.expect(t, 401, "GET", "/api/v1/me", old, nil)
	fresh := e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})["token"].(string)
	e.expect(t, 200, "GET", "/api/v1/me", fresh, nil)

	// Any change of role, state or password bumps the version by itself.
	e.exec(t, `UPDATE users SET role='field' WHERE email=$1`, email)
	e.expect(t, 401, "GET", "/api/v1/me", fresh, nil)
}

func TestTokensOfUnknownUsersAreRejected(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.newTenant(t)
	officeID := e.scalar(t, `SELECT id::text FROM users WHERE email=$1`, "office@"+fx.Slug+".test")

	e.expect(t, 401, "GET", "/api/v1/me", e.sign(t, unknownUserID, fx.ID), nil)
	// A user ID is only valid together with its own tenant.
	e.expect(t, 401, "GET", "/api/v1/me", e.sign(t, officeID, other.ID), nil)
}

func TestUsersAreTenantIsolated(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	other := e.newTenant(t)
	e.inTenant(t, fx.ID, func(tx pgx.Tx) {
		var n int
		if err := tx.QueryRow(t.Context(), `SELECT count(*) FROM users WHERE tenant_id=$1`, other.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("tenant %s sees %d users of another tenant", fx.ID, n)
		}
		if _, err := tx.Exec(t.Context(), `INSERT INTO users (tenant_id, email, name, role) VALUES ($1,'x@x.test','X','office')`, other.ID); err == nil {
			t.Fatal("inserting a user into another tenant succeeded")
		}
		if _, err := tx.Exec(t.Context(), `UPDATE users SET tenant_id=$1`, other.ID); err == nil {
			t.Fatal("moving users to another tenant succeeded")
		}
	})
}
