package api

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"matthias/api/internal/config"
)

// oauthEnv runs the router with a public base URL, so metadata, issuer and
// resource match what the OAuth tests assert.
func oauthEnv(t *testing.T, tweak func(*config.Config)) *itEnv {
	t.Helper()
	return newEnvWith(t, func(c *config.Config) {
		c.PublicBaseURL = testBase
		if tweak != nil {
			tweak(c)
		}
	})
}

type reqOpt func(*http.Request)

func withRemote(addr string) reqOpt    { return func(r *http.Request) { r.RemoteAddr = addr } }
func withHeader(k, v string) reqOpt    { return func(r *http.Request) { r.Header.Set(k, v) } }
func withCookie(c *http.Cookie) reqOpt { return func(r *http.Request) { r.AddCookie(c) } }

// send performs a request against the router and returns the raw recorder.
func (e *itEnv) send(method, target string, body io.Reader, opts ...reqOpt) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, body)
	for _, opt := range opts {
		opt(req)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

func (e *itEnv) postJSON(path string, body any, opts ...reqOpt) *httptest.ResponseRecorder {
	raw, _ := json.Marshal(body)
	return e.send("POST", path, strings.NewReader(string(raw)), append(opts, withHeader("Content-Type", "application/json"))...)
}

func (e *itEnv) postForm(path string, form url.Values, opts ...reqOpt) *httptest.ResponseRecorder {
	return e.send("POST", path, strings.NewReader(form.Encode()), append(opts, withHeader("Content-Type", "application/x-www-form-urlencoded"))...)
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("body %q is not a JSON object: %v", rec.Body.String(), err)
	}
	return out
}

const testRedirect = "https://client.example/callback"

// pkcePair returns a verifier and its S256 challenge.
func pkcePair() (verifier, challenge string) {
	verifier = "verifier-0123456789-0123456789-0123456789-abcdefghij"
	sum := sha256.Sum256([]byte(verifier))
	return verifier, base64.RawURLEncoding.EncodeToString(sum[:])
}

// newClient registers a client directly and removes it again after the test.
func (e *itEnv) newClient(t *testing.T, name string, redirects ...string) string {
	t.Helper()
	if len(redirects) == 0 {
		redirects = []string{testRedirect}
	}
	id := e.scalar(t, `INSERT INTO oauth_clients (client_name, redirect_uris) VALUES ($1,$2) RETURNING id::text`, name, redirects)
	t.Cleanup(func() { _, _ = e.owner.Exec(context.Background(), `DELETE FROM oauth_clients WHERE id=$1`, id) })
	return id
}

// authzQuery is a valid authorization request for clientID.
func authzQuery(clientID, challenge string) url.Values {
	return url.Values{
		"client_id": {clientID}, "redirect_uri": {testRedirect}, "response_type": {"code"}, "state": {"st4te"},
		"code_challenge": {challenge}, "code_challenge_method": {"S256"}, "resource": {testBase + "/mcp"},
	}
}

func csrfOf(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if strings.HasSuffix(c.Name, csrfCookieName) {
			return c
		}
	}
	t.Fatal("no CSRF cookie set")
	return nil
}

var ticketRe = regexp.MustCompile(`name="ticket" value="([^"]+)"`)

// login posts the login step with the given credentials.
func (e *itEnv) loginStep(q url.Values, cookie *http.Cookie, email, password string, opts ...reqOpt) *httptest.ResponseRecorder {
	form := url.Values{"step": {"login"}, "csrf": {cookie.Value}, "email": {email}, "password": {password}}
	return e.postForm("/oauth/authorize?"+q.Encode(), form, append(opts, withCookie(cookie))...)
}

func (e *itEnv) consentStep(ticket string, cookie *http.Cookie, decision string, opts ...reqOpt) *httptest.ResponseRecorder {
	return e.postForm("/oauth/authorize", url.Values{
		"step": {"consent"}, "csrf": {cookie.Value}, "ticket": {ticket}, "decision": {decision},
	}, append(opts, withCookie(cookie))...)
}

// authorize walks login and consent for the tenant's user of the given role
// and returns the authorization code the client would receive.
func (e *itEnv) authorize(t *testing.T, fx tenantFx, role, clientID, challenge string) (code, state string) {
	t.Helper()
	q := authzQuery(clientID, challenge)
	rec := e.send("GET", "/oauth/authorize?"+q.Encode(), nil)
	if rec.Code != 200 {
		t.Fatalf("authorize GET: %d %s", rec.Code, rec.Body)
	}
	cookie := csrfOf(t, rec)
	rec = e.loginStep(q, cookie, role+"@"+fx.Slug+".test", testPassword)
	m := ticketRe.FindStringSubmatch(rec.Body.String())
	if rec.Code != 200 || m == nil {
		t.Fatalf("login step: %d %s", rec.Code, rec.Body)
	}
	rec = e.consentStep(html.UnescapeString(m[1]), cookie, "allow")
	if rec.Code != 303 {
		t.Fatalf("consent step: %d %s", rec.Code, rec.Body)
	}
	loc, err := url.Parse(rec.Header().Get("Location"))
	if err != nil || loc.Query().Get("code") == "" {
		t.Fatalf("no code in %q", rec.Header().Get("Location"))
	}
	if loc.Query().Get("iss") != testBase {
		t.Fatalf("redirect lacks the issuer: %q", rec.Header().Get("Location"))
	}
	return loc.Query().Get("code"), loc.Query().Get("state")
}

// tokenForm is a valid authorization_code request for clientID.
func tokenForm(clientID, code, verifier string) url.Values {
	return url.Values{
		"grant_type": {"authorization_code"}, "client_id": {clientID}, "code": {code},
		"redirect_uri": {testRedirect}, "code_verifier": {verifier}, "resource": {testBase + "/mcp"},
	}
}

func refreshForm(clientID, refresh string) url.Values {
	return url.Values{"grant_type": {"refresh_token"}, "client_id": {clientID}, "refresh_token": {refresh}}
}

// connect runs the whole authorization for the tenant's user of role and
// returns the client id and the first token response.
func (e *itEnv) connect(t *testing.T, fx tenantFx, role string) (clientID string, tokens map[string]any) {
	t.Helper()
	verifier, challenge := pkcePair()
	clientID = e.newClient(t, "Mein Assistent")
	code, _ := e.authorize(t, fx, role, clientID, challenge)
	rec := e.postForm("/oauth/token", tokenForm(clientID, code, verifier))
	if rec.Code != 200 {
		t.Fatalf("token exchange: %d %s", rec.Code, rec.Body)
	}
	return clientID, decodeBody(t, rec)
}

// accessValid reports whether the MCP lookup accepts an access token.
func (e *itEnv) accessValid(t *testing.T, token string) bool {
	t.Helper()
	var id string
	err := e.app.QueryRow(context.Background(), `SELECT grant_id::text FROM lookup_oauth_token_roles($1,$2)`,
		hashOpaqueToken(token), testBase+"/mcp").Scan(&id)
	return err == nil
}

func oauthErrorOf(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if got := decodeBody(t, rec); rec.Code != status || got["error"] != code {
		t.Fatalf("want %d %s, got %d %v", status, code, rec.Code, got)
	}
}
