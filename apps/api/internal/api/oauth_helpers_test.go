package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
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
