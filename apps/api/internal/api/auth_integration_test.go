package api

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"matthias/api/internal/auth"
)

func TestLogin(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	email := "office@" + fx.Slug + ".test"

	out := e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})
	user := out["user"].(map[string]any)
	if out["token"] == "" || user["role"] != "office" || user["tenantId"] != fx.ID {
		t.Fatalf("unexpected login response: %v", out)
	}

	e.expect(t, 401, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": "wrong"})
	e.expect(t, 401, "POST", "/api/v1/auth/login", "", map[string]string{"email": "nobody@" + fx.Slug + ".test", "password": testPassword})
	e.expect(t, 400, "POST", "/api/v1/auth/login", "", map[string]string{"email": email})

	e.exec(t, `UPDATE users SET active=false WHERE email=$1`, email)
	e.expect(t, 401, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})
}

func TestTokenValidation(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	claims := auth.Claims{UserID: "u", TenantID: fx.ID, Role: "office"}
	sign := func(secret string, ttl time.Duration) string {
		tok, err := auth.NewToken(secret, claims, ttl)
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	unsigned, err := jwt.NewWithClaims(jwt.SigningMethodNone, auth.Claims{TenantID: fx.ID, Role: "office"}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}

	for name, token := range map[string]string{
		"missing":      "",
		"garbage":      "not-a-jwt",
		"expired":      sign(testSecret, -time.Minute),
		"wrong secret": sign("another-secret-another-secret-12", time.Hour),
		"alg none":     unsigned,
	} {
		t.Run(name, func(t *testing.T) { e.expect(t, 401, "GET", "/api/v1/me", token, nil) })
	}
	e.expect(t, 200, "GET", "/api/v1/me", fx.Tokens["office"], nil)
	e.expect(t, 200, "GET", "/api/v1/me", sign(testSecret, time.Hour), nil)
}

// The login endpoint has no throttling yet (task 3.3 still lists a rate limit),
// so brute-force attempts are never rejected with 429.
func TestLoginRateLimit(t *testing.T) {
	t.Skip("login rate limit is not implemented")
}
