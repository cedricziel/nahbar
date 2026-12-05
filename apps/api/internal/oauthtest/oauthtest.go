// Package oauthtest is a small OAuth client for the tests that run against a
// live API: dynamic registration, the authorization page with login and
// consent, token exchange, refresh, revocation and MCP calls. It plays the
// part of an MCP client such as ChatGPT or Claude, so the tests exercise the
// same HTTP surface they do. It lives in a normal package so the security and
// end-to-end suites, which carry different build tags, can share it.
package oauthtest

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// RedirectURI is the callback the test client registers. Nothing listens
// there; the client only reads the Location header of the redirect to it.
const RedirectURI = "https://client.example/callback"

// Client talks to the API at Base. It does not follow redirects and keeps
// cookies, as a browser would for the authorization page.
type Client struct {
	Base string
	HTTP *http.Client
	Meta Metadata
}

// Metadata holds what discovery returned. The endpoint paths are used against
// Base, so the suites work when the API advertises a public URL they cannot reach.
type Metadata struct {
	Issuer, Resource                                   string
	AuthorizePath, TokenPath, RegisterPath, RevokePath string
}

// Response is a recorded HTTP response.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// JSON decodes the body as an object. Anything else comes back as a map with
// the raw text under "_undecodable", so assertions on its fields fail visibly.
func (r Response) JSON() map[string]any {
	var out map[string]any
	if err := json.Unmarshal(r.Body, &out); err != nil {
		return map[string]any{"_undecodable": string(r.Body)}
	}
	return out
}

// New discovers the protected resource and its authorization server.
func New(base string) (*Client, error) {
	jar, _ := cookiejar.New(nil)
	c := &Client{Base: strings.TrimRight(base, "/"), HTTP: &http.Client{
		Timeout: 30 * time.Second, Jar: jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
	resource, err := c.Do("GET", "/.well-known/oauth-protected-resource", nil, "")
	if err != nil || resource.Status != 200 {
		return nil, fmt.Errorf("protected resource metadata: %v %d", err, resource.Status)
	}
	servers, _ := resource.JSON()["authorization_servers"].([]any)
	if len(servers) != 1 {
		return nil, errors.New("protected resource metadata names no single authorization server")
	}
	c.Meta.Resource, _ = resource.JSON()["resource"].(string)
	meta, err := c.Do("GET", "/.well-known/oauth-authorization-server", nil, "")
	if err != nil || meta.Status != 200 {
		return nil, fmt.Errorf("authorization server metadata: %v %d", err, meta.Status)
	}
	doc := meta.JSON()
	path := func(key string) string {
		raw, _ := doc[key].(string)
		u, _ := url.Parse(raw)
		if u == nil {
			return ""
		}
		return u.Path
	}
	c.Meta.Issuer, _ = doc["issuer"].(string)
	c.Meta.AuthorizePath, c.Meta.TokenPath = path("authorization_endpoint"), path("token_endpoint")
	c.Meta.RegisterPath, c.Meta.RevokePath = path("registration_endpoint"), path("revocation_endpoint")
	return c, nil
}

// Do performs one request. body is sent as given; contentType may be empty.
func (c *Client) Do(method, path string, body []byte, contentType string, headers ...string) (Response, error) {
	req, err := http.NewRequest(method, c.Base+path, bytes.NewReader(body))
	if err != nil {
		return Response{}, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return Response{}, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	return Response{Status: res.StatusCode, Header: res.Header, Body: raw}, err
}

// PostForm posts url-encoded values.
func (c *Client) PostForm(path string, form url.Values, headers ...string) (Response, error) {
	return c.Do("POST", path, []byte(form.Encode()), "application/x-www-form-urlencoded", headers...)
}

// Register performs dynamic client registration and returns the client id.
func (c *Client) Register(name string, redirectURIs ...string) (string, Response, error) {
	if len(redirectURIs) == 0 {
		redirectURIs = []string{RedirectURI}
	}
	raw, _ := json.Marshal(map[string]any{
		"client_name": name, "redirect_uris": redirectURIs, "token_endpoint_auth_method": "none",
		"grant_types": []string{"authorization_code", "refresh_token"}, "response_types": []string{"code"},
	})
	res, err := c.Do("POST", c.Meta.RegisterPath, raw, "application/json")
	if err != nil || res.Status != 201 {
		return "", res, fmt.Errorf("registration: %v %d %s", err, res.Status, res.Body)
	}
	id, _ := res.JSON()["client_id"].(string)
	return id, res, nil
}

// Authz is one authorization request with its PKCE pair.
type Authz struct {
	ClientID, RedirectURI, State, Verifier, Challenge, Resource string
}

// NewAuthz returns a request for clientID with a fresh PKCE pair and state.
func (c *Client) NewAuthz(clientID string) Authz {
	verifier := randomString(48)
	sum := sha256.Sum256([]byte(verifier))
	return Authz{
		ClientID: clientID, RedirectURI: RedirectURI, State: randomString(12), Verifier: verifier,
		Challenge: base64.RawURLEncoding.EncodeToString(sum[:]), Resource: c.Meta.Resource,
	}
}

func randomString(n int) string {
	raw := make([]byte, n)
	_, _ = rand.Read(raw)
	return base64.RawURLEncoding.EncodeToString(raw)[:n]
}

// Query is the authorization request as query parameters.
func (a Authz) Query() url.Values {
	return url.Values{
		"client_id": {a.ClientID}, "redirect_uri": {a.RedirectURI}, "response_type": {"code"}, "state": {a.State},
		"code_challenge": {a.Challenge}, "code_challenge_method": {"S256"}, "resource": {a.Resource},
	}
}

var (
	formActionRe = regexp.MustCompile(`<form method="post" action="([^"]+)"`)
	ticketRe     = regexp.MustCompile(`name="ticket" value="([^"]+)"`)
)

// OpenAuthorize requests the authorization page with the given parameters.
func (c *Client) OpenAuthorize(q url.Values) (Response, error) {
	return c.Do("GET", c.Meta.AuthorizePath+"?"+q.Encode(), nil, "")
}

// ToolsStatus sends tools/list with token and returns the HTTP status.
func (c *Client) ToolsStatus(token string) (int, error) {
	res, err := c.MCP(token, "tools/list", nil)
	return res.Status, err
}

// Authorize walks the authorization page like a browser: open it, log in,
// consent. It returns the authorization code from the final redirect. When the
// server answers with an error instead, the error includes the status and the
// Location or page text, which the negative tests inspect.
func (c *Client) Authorize(a Authz, email, password string) (string, error) {
	page, err := c.OpenAuthorize(a.Query())
	if err != nil {
		return "", err
	}
	if page.Status != 200 {
		return "", &AuthzError{Step: "open", Response: page}
	}
	csrf := c.csrf()
	action := formActionRe.FindSubmatch(page.Body)
	if csrf == "" || action == nil {
		return "", errors.New("the login page has no CSRF cookie or form")
	}
	login, err := c.PostForm(html.UnescapeString(string(action[1])), url.Values{
		"step": {"login"}, "csrf": {csrf}, "email": {email}, "password": {password},
	})
	if err != nil {
		return "", err
	}
	ticket := ticketRe.FindSubmatch(login.Body)
	if login.Status != 200 || ticket == nil {
		return "", &AuthzError{Step: "login", Response: login}
	}
	consent, err := c.PostForm(c.Meta.AuthorizePath, url.Values{
		"step": {"consent"}, "csrf": {csrf}, "ticket": {html.UnescapeString(string(ticket[1]))}, "decision": {"allow"},
	})
	if err != nil {
		return "", err
	}
	loc, _ := url.Parse(consent.Header.Get("Location"))
	if consent.Status != http.StatusSeeOther || loc == nil || loc.Query().Get("code") == "" {
		return "", &AuthzError{Step: "consent", Response: consent}
	}
	if got := loc.Query().Get("state"); got != a.State {
		return "", fmt.Errorf("state not returned unchanged: %q", got)
	}
	if got := loc.Query().Get("iss"); got != c.Meta.Issuer {
		return "", fmt.Errorf("iss = %q, want %q", got, c.Meta.Issuer)
	}
	return loc.Query().Get("code"), nil
}

func (c *Client) csrf() string {
	u, _ := url.Parse(c.Base + "/oauth/authorize")
	for _, cookie := range c.HTTP.Jar.Cookies(u) {
		if strings.HasSuffix(cookie.Name, "nahbar_oauth_csrf") {
			return cookie.Value
		}
	}
	return ""
}

// AuthzError is a refused step of the authorization page.
type AuthzError struct {
	Step     string
	Response Response
}

func (e *AuthzError) Error() string {
	return fmt.Sprintf("authorization %s step: status %d, Location %q", e.Step, e.Response.Status, e.Response.Header.Get("Location"))
}

// Tokens is a successful token response.
type Tokens struct {
	Access, Refresh string
	ExpiresIn       int
}

// ParseTokens reads a token response and fails on anything but a full success.
func ParseTokens(res Response) (Tokens, error) {
	out := res.JSON()
	t := Tokens{}
	t.Access, _ = out["access_token"].(string)
	t.Refresh, _ = out["refresh_token"].(string)
	if n, ok := out["expires_in"].(float64); ok {
		t.ExpiresIn = int(n)
	}
	if res.Status != 200 || t.Access == "" || t.Refresh == "" || out["token_type"] != "Bearer" {
		return t, fmt.Errorf("token response: %d %s", res.Status, res.Body)
	}
	return t, nil
}

// Exchange redeems an authorization code.
func (c *Client) Exchange(a Authz, code string) (Response, error) {
	return c.PostForm(c.Meta.TokenPath, url.Values{
		"grant_type": {"authorization_code"}, "client_id": {a.ClientID}, "code": {code},
		"redirect_uri": {a.RedirectURI}, "code_verifier": {a.Verifier}, "resource": {a.Resource},
	})
}

// Refresh redeems a refresh token.
func (c *Client) Refresh(clientID, refresh string) (Response, error) {
	return c.PostForm(c.Meta.TokenPath, url.Values{"grant_type": {"refresh_token"}, "client_id": {clientID}, "refresh_token": {refresh}})
}

// Revoke posts RFC 7009 revocation.
func (c *Client) Revoke(clientID, token string) (Response, error) {
	return c.PostForm(c.Meta.RevokePath, url.Values{"token": {token}, "client_id": {clientID}})
}

// Connect registers a client and runs the whole flow for a user.
func (c *Client) Connect(name, email, password string) (clientID string, tokens Tokens, err error) {
	if clientID, _, err = c.Register(name); err != nil {
		return "", tokens, err
	}
	tokens, err = c.ConnectAs(clientID, email, password)
	return clientID, tokens, err
}

// ConnectAs runs the whole flow for a user with an already registered client.
// Registrations are rate limited per address, so suites register once and
// connect as often as they need.
func (c *Client) ConnectAs(clientID, email, password string) (Tokens, error) {
	a := c.NewAuthz(clientID)
	code, err := c.Authorize(a, email, password)
	if err != nil {
		return Tokens{}, err
	}
	res, err := c.Exchange(a, code)
	if err != nil {
		return Tokens{}, err
	}
	return ParseTokens(res)
}

// MCP sends one JSON-RPC request to /mcp with an access token.
func (c *Client) MCP(token, method string, params any) (Response, error) {
	raw, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	return c.Do("POST", "/mcp", raw, "application/json", "Authorization", "Bearer "+token)
}
