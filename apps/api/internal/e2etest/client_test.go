//go:build e2e

package e2etest

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"matthias/api/internal/testtarget"
)

var httpClient = &http.Client{Timeout: 30 * time.Second}

func baseURL(t *testing.T) string {
	t.Helper()
	u, err := testtarget.Local(os.Getenv("E2E_BASE_URL"))
	if err != nil {
		t.Fatalf("E2E_BASE_URL: %v", err)
	}
	return u
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

type response struct {
	status int
	header http.Header
	body   []byte
}

// decode unmarshals the body into out and fails the test on malformed JSON.
func (r response) decode(t *testing.T, out any) {
	t.Helper()
	if err := json.Unmarshal(r.body, out); err != nil {
		t.Fatalf("decode %q: %v", r.body, err)
	}
}

func (r response) object(t *testing.T) map[string]any {
	t.Helper()
	var out map[string]any
	r.decode(t, &out)
	return out
}

func (r response) items(t *testing.T) []map[string]any {
	t.Helper()
	var out struct {
		Items []map[string]any `json:"items"`
	}
	r.decode(t, &out)
	return out.Items
}

type session struct {
	base, token, email string
	employeeID         string
}

func login(t *testing.T, base, email string) *session {
	t.Helper()
	s := &session{base: base, email: email}
	res := s.send(t, "POST", "/api/v1/auth/login",
		map[string]string{"email": email, "password": envOr("E2E_PASSWORD", "demo1234")}, nil)
	if res.status != http.StatusOK {
		t.Fatalf("login %s: status %d: %s", email, res.status, res.body)
	}
	var out struct {
		Token string `json:"token"`
		User  struct {
			EmployeeID *string `json:"employeeId"`
		} `json:"user"`
	}
	res.decode(t, &out)
	s.token = out.Token
	if out.User.EmployeeID != nil {
		s.employeeID = *out.User.EmployeeID
	}
	return s
}

func (s *session) send(t *testing.T, method, path string, body any, header map[string]string) response {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, s.base+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if s.token != "" {
		req.Header.Set("Authorization", "Bearer "+s.token)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	res, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("%s %s: read body: %v", method, path, err)
	}
	return response{status: res.StatusCode, header: res.Header, body: raw}
}

// must sends a request and fails the test unless the answer has the wanted status.
func (s *session) must(t *testing.T, want int, method, path string, body any) response {
	t.Helper()
	res := s.send(t, method, path, body, nil)
	if res.status != want {
		t.Fatalf("%s %s %s: status %d, want %d: %s", s.email, method, path, res.status, want, res.body)
	}
	return res
}

// mustDocument fetches a download and checks its content type and leading bytes.
func (s *session) mustDocument(t *testing.T, path, contentType, prefix string) {
	t.Helper()
	res := s.must(t, http.StatusOK, "GET", path, nil)
	if got := res.header.Get("Content-Type"); !strings.HasPrefix(got, contentType) {
		t.Fatalf("GET %s: content type %q, want %q", path, got, contentType)
	}
	if !bytes.HasPrefix(res.body, []byte(prefix)) {
		t.Fatalf("GET %s: body starts with %q, want %q", path, res.body[:min(len(res.body), 16)], prefix)
	}
}

// pending skips a story test whose scenario is specified but not built yet.
// `make score` counts the scenario as open until the call is removed.
func pending(t *testing.T, why string) {
	t.Helper()
	t.Skip("pending: " + why)
}
