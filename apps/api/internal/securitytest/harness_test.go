//go:build security

package securitytest

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"matthias/api/internal/oauthtest"
	"matthias/api/internal/testtarget"
)

// The suite logs in as the demo users of two seeded tenants. Tenant A is the
// first demo tenant, tenant B the one named by SECURITY_TENANT_B_SLUG.
//
//	SECURITY_BASE_URL=http://127.0.0.1:8080 go test -tags security ./internal/securitytest/
func baseURL(t *testing.T) string {
	t.Helper()
	u, err := testtarget.Local(os.Getenv("SECURITY_BASE_URL"))
	if err != nil {
		t.Fatalf("SECURITY_BASE_URL: %v", err)
	}
	return u
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func accounts() (a, b map[string]string) {
	slug := envOr("SECURITY_TENANT_B_SLUG", "nahbar-essen")
	a = map[string]string{
		"office": "demo@matthias.de", "pdl": "pdl@matthias.de", "teamlead": "team@matthias.de",
		"field": "feld@matthias.de", "client": "kunde@matthias.de",
	}
	b = map[string]string{}
	for _, role := range []string{"office", "pdl", "teamlead", "field"} {
		b[role] = role + "@" + slug + ".de"
	}
	b["client"] = "kunde@" + slug + ".de"
	return a, b
}

var httpClient = &http.Client{Timeout: 30 * time.Second}

type session struct {
	base, token, email         string
	role, tenantID, tenantName string
	employeeID, clientID, team string
}

type response struct {
	status int
	body   []byte
}

func (r response) json(t *testing.T) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(r.body, &out); err != nil {
		t.Fatalf("decode %q: %v", r.body, err)
	}
	return out
}

func (r response) items(t *testing.T) []map[string]any {
	t.Helper()
	var out struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(r.body, &out); err != nil {
		t.Fatalf("decode items %q: %v", r.body, err)
	}
	return out.Items
}

// rawSend performs one request; send wraps it for tests, TestMain uses it as is.
func rawSend(base, token, method, path string, body any) (response, error) {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return response{}, err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, base+path, reader)
	if err != nil {
		return response{}, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := httpClient.Do(req)
	if err != nil {
		return response{}, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	return response{status: res.StatusCode, body: raw}, err
}

func send(t *testing.T, base, token, method, path string, body any) response {
	t.Helper()
	res, err := rawSend(base, token, method, path, body)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	return res
}

// denied reports whether status refuses access without saying more: 403 or 404.
func denied(status int) bool { return status == http.StatusForbidden || status == http.StatusNotFound }

func (s *session) do(t *testing.T, method, path string, body any) response {
	t.Helper()
	return send(t, s.base, s.token, method, path, body)
}

// get returns the decoded body of a GET that must succeed.
func (s *session) get(t *testing.T, path string) response {
	t.Helper()
	res := s.do(t, "GET", path, nil)
	if res.status != http.StatusOK {
		t.Fatalf("%s GET %s: status %d: %s", s.role, path, res.status, res.body)
	}
	return res
}

var legacyRoles = map[string]string{
	"buero": "office", "pdl": "pdl", "teamleitung": "teamlead", "betreuungskraft": "field", "kunde": "client",
}

func login(t *testing.T, base, email string) *session {
	t.Helper()
	res := send(t, base, "", "POST", "/api/v1/auth/login",
		map[string]string{"email": email, "password": envOr("SECURITY_PASSWORD", "demo1234")})
	if res.status != http.StatusOK {
		return nil
	}
	var out struct {
		Token string `json:"token"`
		User  struct {
			TenantID   string `json:"tenantId"`
			TenantName string `json:"tenantName"`
			Roles      []struct {
				Key string `json:"key"`
			} `json:"roles"`
			Team       string  `json:"team"`
			EmployeeID *string `json:"employeeId"`
			ClientID   *string `json:"clientId"`
		} `json:"user"`
	}
	if err := json.Unmarshal(res.body, &out); err != nil {
		t.Fatal(err)
	}
	s := &session{
		base: base, token: out.Token, email: email, tenantID: out.User.TenantID,
		tenantName: out.User.TenantName, team: out.User.Team,
	}
	// The suite names sessions by the legacy role of their system role.
	if len(out.User.Roles) > 0 {
		s.role = legacyRoles[out.User.Roles[0].Key]
	}
	if out.User.EmployeeID != nil {
		s.employeeID = *out.User.EmployeeID
	}
	if out.User.ClientID != nil {
		s.clientID = *out.User.ClientID
	}
	return s
}

// tenantFx holds the sessions of one tenant and the IDs of its objects by
// resource kind, as seen by its office user.
type tenantFx struct {
	users map[string]*session
	ids   map[string][]string
	// objects keeps one sample object per kind for building request bodies.
	objects map[string]map[string]any
	// oauth is the connected MCP app of the office user, so the OAuth grant
	// family has an object to probe.
	oauth *oauthFx
}

type oauthFx struct {
	client   *oauthtest.Client
	clientID string
	tokens   oauthtest.Tokens
}

func (f *tenantFx) office() *session { return f.users["office"] }

// user returns the session for role, skipping the test when the stack has no
// such demo user (e.g. an older seed without a client user).
func (f *tenantFx) user(t *testing.T, role string) *session {
	t.Helper()
	s := f.users[role]
	if s == nil {
		t.Skipf("no %s user could log in", role)
	}
	return s
}

func (f *tenantFx) first(t *testing.T, kind string) string {
	t.Helper()
	if len(f.ids[kind]) == 0 {
		t.Skipf("tenant has no %s", kind)
	}
	return f.ids[kind][0]
}

// allIDs lists every collected object ID of the tenant. A message counts by its
// own id, its room is listed as one.
func (f *tenantFx) allIDs() []string {
	var out []string
	for _, ids := range f.ids {
		for _, id := range ids {
			out = append(out, id[strings.Index(id, "/")+1:])
		}
	}
	return out
}

var listsByKind = map[string]string{
	"client":          "/api/v1/clients?status=all",
	"employee":        "/api/v1/employees",
	"serviceType":     "/api/v1/service-types",
	"payer":           "/api/v1/payers",
	"assignment":      "/api/v1/assignments",
	"visit":           "/api/v1/visits?limit=2000",
	"absence":         "/api/v1/absences",
	"invoice":         "/api/v1/invoices",
	"trip":            "/api/v1/trips",
	"travelStatement": "/api/v1/travel-statements",
	"workDay":         "/api/v1/work-days",
	"apiKey":          "/api/v1/api-keys",
	"webhook":         "/api/v1/webhooks",
	"user":            "/api/v1/users",
	"oauthGrant":      "/api/v1/oauth/grants?scope=tenant",
	"chatRoom":        "/api/v1/chat/rooms",
}

func loadTenant(t *testing.T, base string, emails map[string]string) *tenantFx {
	t.Helper()
	f := &tenantFx{users: map[string]*session{}, ids: map[string][]string{}, objects: map[string]map[string]any{}}
	for role, email := range emails {
		if s := login(t, base, email); s != nil {
			if s.role != role {
				t.Fatalf("%s logged in with role %s, want %s", email, s.role, role)
			}
			f.users[role] = s
		}
	}
	if f.office() == nil {
		t.Fatalf("office user %s could not log in", emails["office"])
	}
	for kind, path := range listsByKind {
		for i, item := range f.office().get(t, path).items(t) {
			if i == 0 {
				f.objects[kind] = item
			}
			f.ids[kind] = append(f.ids[kind], item["id"].(string))
		}
	}
	for _, room := range f.office().get(t, listsByKind["chatRoom"]).items(t) {
		if room["isMember"] != true {
			continue
		}
		for _, entry := range f.office().get(t, chatMessagesPath(room["id"].(string))).items(t) {
			if entry["type"] == "message" {
				f.ids["chatMessage"] = append(f.ids["chatMessage"], room["id"].(string)+"/"+entry["id"].(string))
			}
		}
	}
	return f
}

func chatMessagesPath(room string) string { return "/api/v1/chat/rooms/" + room + "/messages" }

var (
	fxOnce sync.Once
	fxA    *tenantFx
	fxB    *tenantFx
	fxErr  string
)

// tenants logs in once per test binary and returns both tenants. Each gets an
// API key and a webhook subscription so those families have an object to probe.
func tenants(t *testing.T) (a, b *tenantFx) {
	t.Helper()
	fxOnce.Do(func() {
		base := baseURL(t)
		accA, accB := accounts()
		fxA, fxB = loadTenant(t, base, accA), loadTenant(t, base, accB)
		if fxA.office().tenantID == fxB.office().tenantID {
			fxErr = "tenant A and tenant B are the same tenant"
			return
		}
		for _, f := range []*tenantFx{fxA, fxB} {
			key := f.office().do(t, "POST", "/api/v1/api-keys", map[string]any{"name": "security-suite probe", "expiresInDays": 1})
			if key.status != http.StatusCreated {
				fxErr = "could not create a probe API key: " + string(key.body)
				return
			}
			f.ids["apiKey"] = append(f.ids["apiKey"], key.json(t)["id"].(string))
			hook := f.office().do(t, "POST", "/api/v1/webhooks", map[string]any{
				"url": "https://security-probe.invalid/hook", "eventTypes": []string{"invoice.issued"}})
			if hook.status != http.StatusCreated {
				fxErr = "could not create a probe webhook: " + string(hook.body)
				return
			}
			f.ids["webhook"] = append(f.ids["webhook"], hook.json(t)["id"].(string))
			if msg := connectOAuth(t, f); msg != "" {
				fxErr = msg
				return
			}
		}
	})
	if fxErr != "" {
		t.Fatal(fxErr)
	}
	if fxA == nil {
		t.Fatal("fixture setup failed")
	}
	return fxA, fxB
}

func TestMain(m *testing.M) {
	code := m.Run()
	// Remove the probe keys, webhooks and grants; the office tokens are still valid.
	for _, f := range []*tenantFx{fxA, fxB} {
		if f == nil {
			continue
		}
		for _, id := range f.ids["apiKey"] {
			_, _ = rawSend(f.office().base, f.office().token, "DELETE", "/api/v1/api-keys/"+id, nil)
		}
		for _, id := range f.ids["webhook"] {
			_, _ = rawSend(f.office().base, f.office().token, "DELETE", "/api/v1/webhooks/"+id, nil)
		}
		for _, id := range f.ids["oauthGrant"] {
			_, _ = rawSend(f.office().base, f.office().token, "DELETE", "/api/v1/oauth/grants/"+id, nil)
		}
	}
	os.Exit(code)
}

// connectOAuth connects an MCP app for the tenant's office user and records
// its grant. The suite has no mailbox, so it signs in with the demo password.
func connectOAuth(t *testing.T, f *tenantFx) string {
	t.Helper()
	office := f.office()
	client, err := oauthtest.New(office.base)
	if err != nil {
		return "OAuth discovery: " + err.Error()
	}
	email := office.email
	clientID, tokens, err := client.Connect("security-suite probe", email, envOr("SECURITY_PASSWORD", "demo1234"))
	if err != nil {
		return "could not connect a probe OAuth app: " + err.Error()
	}
	f.oauth = &oauthFx{client: client, clientID: clientID, tokens: tokens}
	for _, g := range office.get(t, "/api/v1/oauth/grants").items(t) {
		if g["clientId"] == clientID {
			f.ids["oauthGrant"] = append(f.ids["oauthGrant"], g["id"].(string))
		}
	}
	if len(f.ids["oauthGrant"]) == 0 {
		return "the probe OAuth app has no grant in the list"
	}
	return ""
}

func is2xx(status int) bool { return status >= 200 && status < 300 }

// leaks reports which of the foreign IDs or the foreign tenant name appear in body.
func leaks(body []byte, foreign *tenantFx) []string {
	var found []string
	text := string(body)
	if name := foreign.office().tenantName; name != "" && strings.Contains(text, name) {
		found = append(found, "tenant name "+name)
	}
	for _, id := range foreign.allIDs() {
		if strings.Contains(text, id) {
			found = append(found, id)
		}
	}
	return found
}
