package api

import (
	"github.com/golang-jwt/jwt/v5"
	"html"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/config"
)

func TestAuthorizeShowsLoginPageWithStrictHeaders(t *testing.T) {
	e := oauthEnv(t, nil)
	_, challenge := pkcePair()
	id := e.newClient(t, "Mein Assistent")
	rec := e.send("GET", "/oauth/authorize?"+authzQuery(id, challenge).Encode(), nil)
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	body := rec.Body.String()
	for _, want := range []string{`lang="de"`, "Mein Assistent", "client.example", `name="password"`, "code_challenge=" + challenge} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Contains(strings.ToLower(body), "<script") {
		t.Error("the page must not contain scripts")
	}
	csp := rec.Header().Get("Content-Security-Policy")
	for _, want := range []string{"default-src 'none'", "frame-ancestors 'none'", "base-uri 'none'", "form-action 'self'"} {
		if !strings.Contains(csp, want) {
			t.Errorf("CSP %q lacks %q", csp, want)
		}
	}
	if strings.Contains(csp, "unsafe-inline") || strings.Contains(csp, "script-src") {
		t.Errorf("CSP %q is too permissive", csp)
	}
	if rec.Header().Get("X-Frame-Options") != "DENY" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("missing framing or caching headers")
	}
	cookie := csrfOf(t, rec)
	// testBase is https, so the cookie takes the __Host- prefix: Secure, Path=/, no Domain.
	if cookie.Name != "__Host-nahbar_oauth_csrf" || !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || cookie.Path != "/" || cookie.Domain != "" {
		t.Errorf("CSRF cookie: %+v", cookie)
	}
}

func TestCSRFCookieKeepsAPlainNameOverLocalHTTP(t *testing.T) {
	e := oauthEnv(t, func(c *config.Config) { c.PublicBaseURL = "http://localhost:8080" })
	_, challenge := pkcePair()
	id := e.newClient(t, "Mein Assistent")
	q := authzQuery(id, challenge)
	q.Set("resource", "http://localhost:8080/mcp")
	cookie := csrfOf(t, e.send("GET", "/oauth/authorize?"+q.Encode(), nil))
	if cookie.Name != "nahbar_oauth_csrf" || cookie.Secure || !cookie.HttpOnly {
		t.Errorf("CSRF cookie over http: %+v", cookie)
	}
}

// Story: mcp-schnittstelle: Fremde Weiterleitungs-URI
func TestAuthorizeNeverRedirectsForBadClientOrRedirectURI(t *testing.T) {
	e := oauthEnv(t, nil)
	_, challenge := pkcePair()
	id := e.newClient(t, "Mein Assistent")
	unknown := authzQuery("00000000-0000-0000-0000-000000000000", challenge)
	notUUID := authzQuery("nope", challenge)
	foreign := authzQuery(id, challenge)
	foreign.Set("redirect_uri", "https://evil.example/callback")
	prefix := authzQuery(id, challenge)
	prefix.Set("redirect_uri", testRedirect+"/extra")
	missing := authzQuery(id, challenge)
	missing.Del("redirect_uri")
	for name, q := range map[string]url.Values{"unknown client": unknown, "malformed client": notUUID, "foreign redirect": foreign, "prefix of redirect": prefix, "no redirect": missing} {
		rec := e.send("GET", "/oauth/authorize?"+q.Encode(), nil)
		if rec.Code != 400 || rec.Header().Get("Location") != "" {
			t.Errorf("%s: status %d, Location %q; want an error page", name, rec.Code, rec.Header().Get("Location"))
		}
		if !strings.Contains(rec.Body.String(), "Verbindung nicht möglich") {
			t.Errorf("%s: not an error page: %s", name, rec.Body)
		}
		if strings.Contains(rec.Body.String(), "evil.example") {
			t.Errorf("%s: the error page echoes request data", name)
		}
	}
}

// Story: mcp-schnittstelle: Fehlende PKCE-Angaben
// Story: mcp-schnittstelle: Falsche Ressource
func TestAuthorizeReportsParameterErrorsToTheVerifiedRedirect(t *testing.T) {
	e := oauthEnv(t, nil)
	_, challenge := pkcePair()
	id := e.newClient(t, "Mein Assistent")
	mutate := func(f func(url.Values)) url.Values { q := authzQuery(id, challenge); f(q); return q }
	cases := map[string]struct {
		q    url.Values
		code string
	}{
		"no challenge":    {mutate(func(q url.Values) { q.Del("code_challenge") }), "invalid_request"},
		"plain method":    {mutate(func(q url.Values) { q.Set("code_challenge_method", "plain") }), "invalid_request"},
		"no method":       {mutate(func(q url.Values) { q.Del("code_challenge_method") }), "invalid_request"},
		"short challenge": {mutate(func(q url.Values) { q.Set("code_challenge", "abc") }), "invalid_request"},
		"wrong resource":  {mutate(func(q url.Values) { q.Set("resource", "https://other.example/mcp") }), "invalid_target"},
		"second resource": {mutate(func(q url.Values) { q.Add("resource", testBase+"/api/v1") }), "invalid_target"},
		"implicit":        {mutate(func(q url.Values) { q.Set("response_type", "token") }), "unsupported_response_type"},
	}
	for name, tc := range cases {
		rec := e.send("GET", "/oauth/authorize?"+tc.q.Encode(), nil)
		loc, err := url.Parse(rec.Header().Get("Location"))
		if rec.Code != 303 || err != nil || loc.Scheme+"://"+loc.Host+loc.Path != testRedirect {
			t.Errorf("%s: status %d, Location %q", name, rec.Code, rec.Header().Get("Location"))
			continue
		}
		got := loc.Query()
		if got.Get("error") != tc.code || got.Get("state") != "st4te" || got.Get("iss") != testBase || got.Get("code") != "" {
			t.Errorf("%s: redirect query %v, want error %s", name, got, tc.code)
		}
	}
}

func TestAuthorizeEscapesTheClientName(t *testing.T) {
	e := oauthEnv(t, nil)
	_, challenge := pkcePair()
	id := e.newClient(t, `<script>alert(1)</script>"><img src=x>`)
	rec := e.send("GET", "/oauth/authorize?"+authzQuery(id, challenge).Encode(), nil)
	if strings.Contains(rec.Body.String(), "<script>") || strings.Contains(rec.Body.String(), "<img") {
		t.Fatalf("client name not escaped: %s", rec.Body)
	}
}

// Story: mcp-schnittstelle: Anmeldung eines gesperrten Benutzers
func TestLoginStepRefusesBadCredentialsAndUnsafeRequests(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	_, challenge := pkcePair()
	id := e.newClient(t, "Mein Assistent")
	q := authzQuery(id, challenge)
	get := e.send("GET", "/oauth/authorize?"+q.Encode(), nil)
	cookie := csrfOf(t, get)
	email := "office@" + fx.Slug + ".test"

	if rec := e.loginStep(q, cookie, email, "wrong-password"); rec.Code != 401 || strings.Contains(rec.Body.String(), `name="ticket"`) {
		t.Errorf("wrong password: %d", rec.Code)
	}
	e.exec(t, `UPDATE users SET active=false WHERE tenant_id=$1 AND role='office'`, fx.ID)
	if rec := e.loginStep(q, cookie, email, testPassword); rec.Code != 401 || strings.Contains(rec.Body.String(), `name="ticket"`) {
		t.Errorf("blocked user: %d", rec.Code)
	}
	e.exec(t, `UPDATE users SET active=true WHERE tenant_id=$1 AND role='office'`, fx.ID)
	e.exec(t, `UPDATE employees SET start_date = current_date - 30, exit_date = current_date - 1 WHERE id=(SELECT employee_id FROM users WHERE tenant_id=$1 AND role='field')`, fx.ID)
	if rec := e.loginStep(q, cookie, "field@"+fx.Slug+".test", testPassword); rec.Code != 401 || strings.Contains(rec.Body.String(), `name="ticket"`) {
		t.Errorf("departed employee: %d", rec.Code)
	}

	if rec := e.loginStep(q, cookie, email, testPassword, withHeader("Sec-Fetch-Site", "cross-site")); rec.Code != 403 {
		t.Errorf("cross-site post: %d", rec.Code)
	}
	form := url.Values{"step": {"login"}, "csrf": {"forged"}, "email": {email}, "password": {testPassword}}
	if rec := e.postForm("/oauth/authorize?"+q.Encode(), form, withCookie(cookie)); rec.Code != 400 {
		t.Errorf("mismatching CSRF value: %d", rec.Code)
	}
	if rec := e.postForm("/oauth/authorize?"+q.Encode(), form); rec.Code != 400 {
		t.Errorf("missing CSRF cookie: %d", rec.Code)
	}
	if rec := e.loginStep(q, cookie, email, testPassword); rec.Code != 200 || !strings.Contains(rec.Body.String(), `name="ticket"`) {
		t.Errorf("correct credentials: %d %s", rec.Code, rec.Body)
	}
}

func TestLoginStepRevalidatesTheRequest(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	_, challenge := pkcePair()
	id := e.newClient(t, "Mein Assistent")
	cookie := csrfOf(t, e.send("GET", "/oauth/authorize?"+authzQuery(id, challenge).Encode(), nil))
	tampered := authzQuery(id, challenge)
	tampered.Set("redirect_uri", "https://evil.example/callback")
	rec := e.loginStep(tampered, cookie, "office@"+fx.Slug+".test", testPassword)
	if rec.Code != 400 || rec.Header().Get("Location") != "" || strings.Contains(rec.Body.String(), `name="ticket"`) {
		t.Fatalf("tampered hidden fields: %d %q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestLoginStepIsLockedAfterRepeatedFailures(t *testing.T) {
	e := oauthEnv(t, func(c *config.Config) { c.LoginMaxFailures = 2; c.LoginWindowMinutes = 15 })
	fx := e.newTenant(t)
	_, challenge := pkcePair()
	id := e.newClient(t, "Mein Assistent")
	q := authzQuery(id, challenge)
	cookie := csrfOf(t, e.send("GET", "/oauth/authorize?"+q.Encode(), nil))
	email := "office@" + fx.Slug + ".test"
	for i := 0; i < 2; i++ {
		if rec := e.loginStep(q, cookie, email, "wrong"); rec.Code != 401 {
			t.Fatalf("attempt %d: %d", i, rec.Code)
		}
	}
	rec := e.loginStep(q, cookie, email, testPassword)
	if rec.Code != 429 || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("locked login: %d, Retry-After %q", rec.Code, rec.Header().Get("Retry-After"))
	}
}

// Story: mcp-schnittstelle: Rolle nicht zugelassen
func TestLoginStepHonoursTheRolePolicy(t *testing.T) {
	e := oauthEnv(t, func(c *config.Config) { c.OAuthAllowedRoles = []string{"buero", "pdl"} })
	fx := e.newTenant(t)
	_, challenge := pkcePair()
	id := e.newClient(t, "Mein Assistent")
	q := authzQuery(id, challenge)
	cookie := csrfOf(t, e.send("GET", "/oauth/authorize?"+q.Encode(), nil))
	if rec := e.loginStep(q, cookie, "field@"+fx.Slug+".test", testPassword); rec.Code != 403 || strings.Contains(rec.Body.String(), `name="ticket"`) {
		t.Errorf("field user: %d", rec.Code)
	}
	if rec := e.loginStep(q, cookie, "pdl@"+fx.Slug+".test", testPassword); rec.Code != 200 {
		t.Errorf("pdl user: %d", rec.Code)
	}
}

func TestConsentPageNamesClientHostAndRole(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	_, challenge := pkcePair()
	id := e.newClient(t, "Mein Assistent")
	q := authzQuery(id, challenge)
	cookie := csrfOf(t, e.send("GET", "/oauth/authorize?"+q.Encode(), nil))
	rec := e.loginStep(q, cookie, "pdl@"+fx.Slug+".test", testPassword)
	body := rec.Body.String()
	for _, want := range []string{"Mein Assistent", "nicht geprüft", "client.example", "Pflegedienstleitung", fx.Slug, "Zugriff erlauben", "Abbrechen"} {
		if !strings.Contains(body, want) {
			t.Errorf("consent page lacks %q", want)
		}
	}
	// The browser must be allowed to follow the redirect to the client's callback.
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "form-action 'self' https://client.example") {
		t.Errorf("consent CSP %q must allow the client's origin as form target", csp)
	}
}

// Story: mcp-schnittstelle: Erfolgreiche Autorisierung
// Story: mcp-schnittstelle: Einwilligung protokollieren
func TestConsentCreatesGrantAndCodeWithoutStoringTheCode(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	_, challenge := pkcePair()
	id := e.newClient(t, "Mein Assistent")
	code, state := e.authorize(t, fx, "office", id, challenge)
	if !strings.HasPrefix(code, "noc_") || state != "st4te" {
		t.Fatalf("code %q state %q", code, state)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM oauth_codes WHERE code_hash=$1 AND tenant_id=$2 AND redirect_uri=$3 AND code_challenge=$4 AND used_at IS NULL AND expires_at <= now() + interval '61 seconds'`,
		hashOpaqueToken(code), fx.ID, testRedirect, challenge); n != "1" {
		t.Fatalf("code row not as expected: %s", n)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM oauth_codes WHERE code_hash=$1`, code); n != "0" {
		t.Fatal("the plaintext code was stored")
	}
	if got := e.scalar(t, `SELECT g.resource || '|' || (g.activated_at IS NULL)::text FROM oauth_grants g JOIN oauth_codes c ON c.grant_id=g.id WHERE c.code_hash=$1`, hashOpaqueToken(code)); got != testBase+"/mcp|true" {
		t.Fatalf("grant = %q", got)
	}
	audit := e.scalar(t, `SELECT coalesce(oauth_grant_id::text,'') || '|' || role || '|' || coalesce(after::text,'') || '|' || coalesce(user_id::text,'') FROM audit_log WHERE tenant_id=$1 AND action='oauth.consent'`, fx.ID)
	user := e.scalar(t, `SELECT id::text FROM users WHERE tenant_id=$1 AND role='office'`, fx.ID)
	if !strings.HasSuffix(audit, "|"+user) || !strings.Contains(audit, "|buero|") || strings.Contains(audit, code) || !strings.Contains(audit, "Mein Assistent") {
		t.Fatalf("audit entry %q", audit)
	}
}

// Story: mcp-schnittstelle: Verweigerung
func TestConsentDenialRedirectsWithAccessDeniedAndCreatesNothing(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	_, challenge := pkcePair()
	id := e.newClient(t, "Mein Assistent")
	q := authzQuery(id, challenge)
	cookie := csrfOf(t, e.send("GET", "/oauth/authorize?"+q.Encode(), nil))
	ticket := ticketRe.FindStringSubmatch(e.loginStep(q, cookie, "office@"+fx.Slug+".test", testPassword).Body.String())[1]
	rec := e.consentStep(ticket, cookie, "deny")
	loc, _ := url.Parse(rec.Header().Get("Location"))
	if rec.Code != 303 || loc.Query().Get("error") != "access_denied" || loc.Query().Get("state") != "st4te" || loc.Query().Get("code") != "" {
		t.Fatalf("denial: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM oauth_grants WHERE tenant_id=$1`, fx.ID); n != "0" {
		t.Fatalf("a denial created %s grants", n)
	}
}

// Story: mcp-schnittstelle: Fremdseitige Formularübermittlung
func TestConsentRejectsForgedStaleAndForeignTickets(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	_, challenge := pkcePair()
	id := e.newClient(t, "Mein Assistent")
	q := authzQuery(id, challenge)
	cookie := csrfOf(t, e.send("GET", "/oauth/authorize?"+q.Encode(), nil))
	ticket := ticketRe.FindStringSubmatch(e.loginStep(q, cookie, "office@"+fx.Slug+".test", testPassword).Body.String())[1]
	ticket = strings.ReplaceAll(ticket, "&#43;", "+")

	body, sig, _ := strings.Cut(ticket, ".")
	cases := map[string]string{
		"altered payload": "x" + body + "." + sig,
		"altered tag":     body + "." + sig[:len(sig)-2] + "AA",
		"no tag":          body,
		"empty":           "",
	}
	for name, bad := range cases {
		if rec := e.consentStep(bad, cookie, "allow"); rec.Code != 400 || rec.Header().Get("Location") != "" {
			t.Errorf("%s: %d", name, rec.Code)
		}
	}

	// A ticket is bound to the browser that logged in.
	otherBrowser := csrfOf(t, e.send("GET", "/oauth/authorize?"+q.Encode(), nil))
	if rec := e.consentStep(ticket, otherBrowser, "allow"); rec.Code != 400 {
		t.Errorf("ticket used with another browser's CSRF value: %d", rec.Code)
	}
	noCookie := url.Values{"step": {"consent"}, "csrf": {cookie.Value}, "ticket": {ticket}, "decision": {"allow"}}
	if rec := e.postForm("/oauth/authorize", noCookie); rec.Code != 400 || rec.Header().Get("Location") != "" {
		t.Errorf("consent without the CSRF cookie: %d", rec.Code)
	}

	// A ticket with a lapsed expiry, correctly signed, is refused.
	s := New(config.Config{JWTSecret: testSecret, PublicBaseURL: testBase}, nil)
	expired, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, consentTicket{
		ClientID: id, RedirectURI: testRedirect, CSRF: cookie.Value,
		RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Second))},
	}).SignedString(s.ticketKey)
	if rec := e.consentStep(expired, cookie, "allow"); rec.Code != 400 {
		t.Errorf("expired ticket: %d", rec.Code)
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM oauth_grants WHERE tenant_id=$1`, fx.ID); n != "0" {
		t.Fatalf("refused tickets created %s grants", n)
	}
}

func TestConsentIsRefusedWhenTheUserChangedMeanwhile(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	_, challenge := pkcePair()
	id := e.newClient(t, "Mein Assistent")
	q := authzQuery(id, challenge)
	for name, change := range map[string]string{
		"blocked":      `UPDATE users SET active=false WHERE tenant_id=$1 AND role='office'`,
		"role changed": `UPDATE users SET role='teamlead' WHERE tenant_id=$1 AND role='office'`,
	} {
		cookie := csrfOf(t, e.send("GET", "/oauth/authorize?"+q.Encode(), nil))
		ticket := ticketRe.FindStringSubmatch(e.loginStep(q, cookie, "office@"+fx.Slug+".test", testPassword).Body.String())[1]
		e.exec(t, change, fx.ID)
		if rec := e.consentStep(ticket, cookie, "allow"); rec.Code != 403 || rec.Header().Get("Location") != "" {
			t.Errorf("%s: %d", name, rec.Code)
		}
		e.exec(t, `UPDATE users SET active=true, role='office' WHERE tenant_id=$1 AND email=$2`, fx.ID, "office@"+fx.Slug+".test")
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM oauth_grants WHERE tenant_id=$1`, fx.ID); n != "0" {
		t.Fatalf("%s grants were created", n)
	}
}

func TestLoginStillWorksForTheApp(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	e.expect(t, 200, "POST", "/api/v1/auth/login", "", map[string]string{"email": "office@" + fx.Slug + ".test", "password": testPassword})
	e.expect(t, 401, "POST", "/api/v1/auth/login", "", map[string]string{"email": "office@" + fx.Slug + ".test", "password": "nope"})
}

// Story: mcp-schnittstelle: Ticket doppelt verwendet
func TestConsentTicketWorksOnce(t *testing.T) {
	e := oauthEnv(t, nil)
	fx := e.newTenant(t)
	_, challenge := pkcePair()
	id := e.newClient(t, "Mein Assistent")
	q := authzQuery(id, challenge)
	cookie := csrfOf(t, e.send("GET", "/oauth/authorize?"+q.Encode(), nil))
	ticket := html.UnescapeString(ticketRe.FindStringSubmatch(e.loginStep(q, cookie, "office@"+fx.Slug+".test", testPassword).Body.String())[1])

	if rec := e.consentStep(ticket, cookie, "allow"); rec.Code != 303 || !strings.Contains(rec.Header().Get("Location"), "code=") {
		t.Fatalf("first use: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	rec := e.consentStep(ticket, cookie, "allow")
	if rec.Code != 400 || rec.Header().Get("Location") != "" {
		t.Fatalf("replayed ticket: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM oauth_grants WHERE tenant_id=$1`, fx.ID); n != "1" {
		t.Fatalf("a replayed ticket created %s grants", n)
	}
}
