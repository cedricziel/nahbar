package api

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"matthias/api/internal/auth"
	"matthias/api/internal/config"
)

// Story: mandanten-und-zugriff: Erfolgreiche Anmeldung
// Story: mandanten-und-zugriff: Falsches Passwort
func TestLogin(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	email := "office@" + fx.Slug + ".test"

	out := e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})
	user := out["user"].(map[string]any)
	if out["token"] == "" || user["roles"].([]any)[0].(map[string]any)["key"] != "buero" || user["tenantId"] != fx.ID {
		t.Fatalf("unexpected login response: %v", out)
	}

	e.expect(t, 401, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": "wrong"})
	e.expect(t, 401, "POST", "/api/v1/auth/login", "", map[string]string{"email": "nobody@" + fx.Slug + ".test", "password": testPassword})
	e.expect(t, 400, "POST", "/api/v1/auth/login", "", map[string]string{"email": email})

	e.exec(t, `UPDATE users SET active=false WHERE email=$1`, email)
	e.expect(t, 401, "POST", "/api/v1/auth/login", "", map[string]string{"email": email, "password": testPassword})
}

// Story: mandanten-und-zugriff: Abgelaufenes Token
func TestTokenValidation(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	officeID := e.scalar(t, `SELECT id::text FROM users WHERE email=$1`, "office@"+fx.Slug+".test")
	version, _ := strconv.Atoi(e.scalar(t, `SELECT token_version::text FROM users WHERE id=$1`, officeID))
	claims := auth.Claims{UserID: officeID, TenantID: fx.ID, TokenVersion: version}
	sign := func(secret string, ttl time.Duration) string {
		tok, err := auth.NewToken(secret, claims, ttl)
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	unsigned, err := jwt.NewWithClaims(jwt.SigningMethodNone, auth.Claims{TenantID: fx.ID}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	// A token of the version that carried the role, signed with the plain secret.
	previous, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"uid": officeID, "tid": fx.ID, "role": "office", "tv": 1, "iss": auth.Issuer, "sub": officeID,
		"exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatal(err)
	}

	for name, token := range map[string]string{
		"missing":      "",
		"garbage":      "not-a-jwt",
		"expired":      sign(testSecret, -time.Minute),
		"wrong secret": sign("another-secret-another-secret-12", time.Hour),
		"alg none":     unsigned,
		"previous":     previous,
	} {
		t.Run(name, func(t *testing.T) { e.expect(t, 401, "GET", "/api/v1/me", token, nil) })
	}
	e.expect(t, 200, "GET", "/api/v1/me", fx.Tokens["office"], nil)
	e.expect(t, 200, "GET", "/api/v1/me", sign(testSecret, time.Hour), nil)
}

// loginFrom posts a login as if it came from ip (via the trusted proxy header)
// and returns the status and the Retry-After header.
func (e *itEnv) loginFrom(t *testing.T, ip, email, password string) (int, string) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"email": email, "password": password})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("X-Real-IP", ip)
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec.Code, rec.Header().Get("Retry-After")
}

// Story: mandanten-und-zugriff: Zu viele Fehlversuche
func TestLoginRateLimit(t *testing.T) {
	const maxFailures = 3
	e := newEnvWith(t, func(c *config.Config) {
		c.LoginMaxFailures = maxFailures
		c.LoginWindowMinutes = 15
		c.ClientIPHeader = "X-Real-IP"
	})
	fx := e.newTenant(t)
	office := "office@" + fx.Slug + ".test"
	field := "field@" + fx.Slug + ".test"
	fail := func(ip, email string) {
		t.Helper()
		if code, _ := e.loginFrom(t, ip, email, "wrong"); code != 401 {
			t.Fatalf("failed login from %s: status %d, want 401", ip, code)
		}
	}

	t.Run("per email: repeated failures block even the right password", func(t *testing.T) {
		for i := 0; i < maxFailures; i++ {
			fail("198.51.100.1"+itoa(i), office) // spread over IPs so only the email counts
		}
		code, retry := e.loginFrom(t, "198.51.100.99", office, testPassword)
		if code != 429 {
			t.Fatalf("status %d, want 429", code)
		}
		if seconds, err := strconv.Atoi(retry); err != nil || seconds < 1 || seconds > 15*60 {
			t.Fatalf("Retry-After %q, want 1..900 seconds", retry)
		}
		// Other accounts are unaffected.
		if code, _ := e.loginFrom(t, "198.51.100.99", field, testPassword); code != 200 {
			t.Fatalf("other email blocked: status %d", code)
		}
	})

	t.Run("per IP: one address cannot spray many accounts", func(t *testing.T) {
		for i := 0; i < maxFailures; i++ {
			fail("203.0.113.7", "nobody"+itoa(i)+"@"+fx.Slug+".test")
		}
		if code, _ := e.loginFrom(t, "203.0.113.7", "teamlead@"+fx.Slug+".test", testPassword); code != 429 {
			t.Fatalf("status %d, want 429", code)
		}
		if code, _ := e.loginFrom(t, "203.0.113.8", "teamlead@"+fx.Slug+".test", testPassword); code != 200 {
			t.Fatalf("other IP blocked: status %d", code)
		}
	})

	t.Run("a successful login clears the email counter", func(t *testing.T) {
		email := "pdl@" + fx.Slug + ".test"
		for i := 0; i < maxFailures-1; i++ {
			fail("192.0.2.50", email)
		}
		if code, _ := e.loginFrom(t, "192.0.2.50", email, testPassword); code != 200 {
			t.Fatalf("status %d, want 200", code)
		}
		for i := 0; i < maxFailures-1; i++ {
			fail("192.0.2.51", email)
		}
		if code, _ := e.loginFrom(t, "192.0.2.51", email, testPassword); code != 200 {
			t.Fatalf("counter was not cleared: status %d", code)
		}
	})

	t.Run("parallel guesses cannot overshoot the budget", func(t *testing.T) {
		email := "client@" + fx.Slug + ".test"
		const burst = 4 * maxFailures
		var wg sync.WaitGroup
		var rejected, denied atomic.Int32
		for i := 0; i < burst; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				switch code, _ := e.loginFrom(t, "192.0.2.70", email, "wrong"); code {
				case 401:
					rejected.Add(1)
				case 429:
					denied.Add(1)
				}
			}()
		}
		wg.Wait()
		if rejected.Load() != maxFailures || denied.Load() != burst-maxFailures {
			t.Fatalf("%d password checks and %d rejections out of %d parallel logins, want %d and %d",
				rejected.Load(), denied.Load(), burst, maxFailures, burst-maxFailures)
		}
	})

	t.Run("malformed requests do not count", func(t *testing.T) {
		for i := 0; i < maxFailures+2; i++ {
			e.expect(t, 400, "POST", "/api/v1/auth/login", "", map[string]string{"email": "teamlead@" + fx.Slug + ".test"})
		}
		if code, _ := e.loginFrom(t, "192.0.2.60", "teamlead@"+fx.Slug+".test", testPassword); code != 200 {
			t.Fatalf("status %d, want 200", code)
		}
	})
}

func TestLoginRateLimitIsOffWithoutConfig(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	for i := 0; i < 25; i++ {
		e.expect(t, 401, "POST", "/api/v1/auth/login", "", map[string]string{"email": "office@" + fx.Slug + ".test", "password": "wrong"})
	}
	e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": "office@" + fx.Slug + ".test", "password": testPassword})
}
