package api

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"matthias/api/internal/config"
)

func registration(overrides map[string]any) map[string]any {
	body := map[string]any{
		"client_name":                "Mein Assistent",
		"redirect_uris":              []string{"https://client.example/callback"},
		"token_endpoint_auth_method": "none",
	}
	for k, v := range overrides {
		body[k] = v
	}
	return body
}

// Story: mcp-schnittstelle: Gültige Registrierung
func TestRegisterPublicClient(t *testing.T) {
	e := oauthEnv(t, nil)
	rec := e.postJSON("/oauth/register", registration(map[string]any{
		"grant_types": []string{"authorization_code", "refresh_token"}, "response_types": []string{"code"},
		"client_uri": "https://client.example", "logo_uri": "https://client.example/logo.png", "unknown": 1,
	}))
	if rec.Code != 201 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control = %q", rec.Header().Get("Cache-Control"))
	}
	out := decodeBody(t, rec)
	id, _ := out["client_id"].(string)
	if id == "" || out["token_endpoint_auth_method"] != "none" || out["client_name"] != "Mein Assistent" {
		t.Fatalf("response %v", out)
	}
	if _, ok := out["client_secret"]; ok {
		t.Fatal("a public client must not receive a secret")
	}
	t.Cleanup(func() { _, _ = e.owner.Exec(context.Background(), `DELETE FROM oauth_clients WHERE id=$1`, id) })
	if got := e.scalar(t, `SELECT redirect_uris[1] FROM oauth_clients WHERE id=$1`, id); got != "https://client.example/callback" {
		t.Fatalf("stored redirect URI %q", got)
	}
}

func TestRegisterAcceptsLoopbackWithAnyPort(t *testing.T) {
	e := oauthEnv(t, nil)
	rec := e.postJSON("/oauth/register", registration(map[string]any{"redirect_uris": []string{
		"http://127.0.0.1:53124/callback", "http://localhost/callback", "http://[::1]:8080/cb", "http://localhost:3000/cb",
	}}))
	if rec.Code != 201 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	id := decodeBody(t, rec)["client_id"].(string)
	t.Cleanup(func() { _, _ = e.owner.Exec(context.Background(), `DELETE FROM oauth_clients WHERE id=$1`, id) })
}

// Story: mcp-schnittstelle: Unsichere Weiterleitungs-URI
// Story: mcp-schnittstelle: Vertraulicher Client
func TestRegisterRejectsInvalidMetadata(t *testing.T) {
	e := oauthEnv(t, nil)
	long := strings.Repeat("a", 600)
	cases := []struct {
		name string
		body map[string]any
		code string
	}{
		{"plain http on a public host", registration(map[string]any{"redirect_uris": []string{"http://example.com/cb"}}), "invalid_redirect_uri"},
		{"http on a lookalike of localhost", registration(map[string]any{"redirect_uris": []string{"http://localhost.evil.example/cb"}}), "invalid_redirect_uri"},
		{"custom scheme", registration(map[string]any{"redirect_uris": []string{"claude://callback"}}), "invalid_redirect_uri"},
		{"javascript scheme", registration(map[string]any{"redirect_uris": []string{"javascript:alert(1)"}}), "invalid_redirect_uri"},
		{"fragment", registration(map[string]any{"redirect_uris": []string{"https://client.example/cb#x"}}), "invalid_redirect_uri"},
		{"credentials", registration(map[string]any{"redirect_uris": []string{"https://user:pw@client.example/cb"}}), "invalid_redirect_uri"},
		{"relative", registration(map[string]any{"redirect_uris": []string{"/cb"}}), "invalid_redirect_uri"},
		{"too long", registration(map[string]any{"redirect_uris": []string{"https://client.example/" + long}}), "invalid_redirect_uri"},
		{"none given", registration(map[string]any{"redirect_uris": []string{}}), "invalid_redirect_uri"},
		{"too many", registration(map[string]any{"redirect_uris": []string{"https://a.example/1", "https://a.example/2", "https://a.example/3", "https://a.example/4", "https://a.example/5", "https://a.example/6"}}), "invalid_redirect_uri"},
		{"confidential client", registration(map[string]any{"token_endpoint_auth_method": "client_secret_basic"}), "invalid_client_metadata"},
		{"client credentials grant", registration(map[string]any{"grant_types": []string{"client_credentials"}}), "invalid_client_metadata"},
		{"implicit response", registration(map[string]any{"response_types": []string{"token"}}), "invalid_client_metadata"},
		{"name too long", registration(map[string]any{"client_name": strings.Repeat("n", 101)}), "invalid_client_metadata"},
		{"name with control character", registration(map[string]any{"client_name": "bad\x00name"}), "invalid_client_metadata"},
		{"insecure client uri", registration(map[string]any{"client_uri": "http://client.example"}), "invalid_client_metadata"},
	}
	for _, tc := range cases {
		rec := e.postJSON("/oauth/register", tc.body)
		out := decodeBody(t, rec)
		if rec.Code != 400 || out["error"] != tc.code {
			t.Errorf("%s: status %d, body %v, want 400 %s", tc.name, rec.Code, out, tc.code)
		}
	}
	if n := e.scalar(t, `SELECT count(*)::text FROM oauth_clients WHERE client_name IN ('Mein Assistent') AND created_at > now() - interval '1 minute'`); n != "0" {
		t.Errorf("rejected registrations left %s clients behind", n)
	}
}

func TestRegisterRejectsMalformedAndOversizedBodies(t *testing.T) {
	e := oauthEnv(t, nil)
	if rec := e.send("POST", "/oauth/register", strings.NewReader("not json")); rec.Code != 400 || decodeBody(t, rec)["error"] != "invalid_client_metadata" {
		t.Fatalf("malformed: %d %s", rec.Code, rec.Body)
	}
	huge := `{"client_name":"` + strings.Repeat("x", 20<<10) + `","redirect_uris":["https://a.example/cb"]}`
	if rec := e.send("POST", "/oauth/register", strings.NewReader(huge)); rec.Code != 400 {
		t.Fatalf("oversized body: %d", rec.Code)
	}
}

// Story: mcp-schnittstelle: Registrierungsflut
func TestRegisterIsRateLimitedPerAddress(t *testing.T) {
	e := oauthEnv(t, func(c *config.Config) { c.OAuthRegisterRateLimitPerMinute = 2 })
	var ids []string
	t.Cleanup(func() {
		for _, id := range ids {
			_, _ = e.owner.Exec(context.Background(), `DELETE FROM oauth_clients WHERE id=$1`, id)
		}
	})
	for i := 0; i < 2; i++ {
		rec := e.postJSON("/oauth/register", registration(nil), withRemote("203.0.113.7:1000"))
		if rec.Code != 201 {
			t.Fatalf("registration %d: %d %s", i, rec.Code, rec.Body)
		}
		ids = append(ids, decodeBody(t, rec)["client_id"].(string))
	}
	rec := e.postJSON("/oauth/register", registration(nil), withRemote("203.0.113.7:1000"))
	if rec.Code != 429 || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("third registration: %d, Retry-After %q", rec.Code, rec.Header().Get("Retry-After"))
	}
	other := e.postJSON("/oauth/register", registration(nil), withRemote("203.0.113.8:1000"))
	if other.Code != 201 {
		t.Fatalf("another address must keep its own budget: %d", other.Code)
	}
	ids = append(ids, decodeBody(t, other)["client_id"].(string))
}

// Story: mcp-schnittstelle: Doppelgänger-Host
func TestRegisterStoresRedirectHostsAsPunycode(t *testing.T) {
	e := oauthEnv(t, nil)
	// The first "a" of "chаtgpt" is Cyrillic U+0430.
	rec := e.postJSON("/oauth/register", registration(map[string]any{"redirect_uris": []string{"https://chаtgpt.com/callback", "https://Client.Example:8443/cb"}}))
	if rec.Code != 201 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	out := decodeBody(t, rec)
	id := out["client_id"].(string)
	t.Cleanup(func() { _, _ = e.owner.Exec(context.Background(), `DELETE FROM oauth_clients WHERE id=$1`, id) })
	want := []any{"https://xn--chtgpt-4nf.com/callback", "https://client.example:8443/cb"}
	if got := out["redirect_uris"].([]any); got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("redirect_uris = %v, want %v", got, want)
	}
	if got := e.scalar(t, `SELECT redirect_uris[1] FROM oauth_clients WHERE id=$1`, id); got != want[0] {
		t.Fatalf("stored %q, want %q", got, want[0])
	}
}

// Story: mcp-schnittstelle: Doppelgänger-Host
func TestRegisterRejectsLookalikeAndMalformedHosts(t *testing.T) {
	e := oauthEnv(t, nil)
	for name, uri := range map[string]string{
		"semicolon":       "https://a;b.example/cb",
		"comma":           "https://a,b.example/cb",
		"quote":           `https://a"b.example/cb`,
		"angle bracket":   "https://a<b.example/cb",
		"underscore":      "https://a_b.example/cb",
		"leading hyphen":  "https://-a.example/cb",
		"empty label":     "https://a..example/cb",
		"bidi override":   "https://a‮b.example/cb",
		"zero width":      "https://a​b.example/cb",
		"fullwidth dot":   "https://example。com/cb",
		"invalid idna":    "https://xn--a.example/cb",
		"long label":      "https://" + strings.Repeat("a", 64) + ".example/cb",
		"bad ip literal":  "https://999.1.1.1/cb",
		"non-ascii zone":  "https://[fe80::1%25eth0]/cb",
		"trailing dot ip": "https://1.2.3.4./cb",
	} {
		rec := e.postJSON("/oauth/register", registration(map[string]any{"redirect_uris": []string{uri}}))
		if out := decodeBody(t, rec); rec.Code != 400 || out["error"] != "invalid_redirect_uri" {
			t.Errorf("%s (%q): status %d, body %v", name, uri, rec.Code, out)
		}
	}
}

// Story: mcp-schnittstelle: Unsichtbare Zeichen im Namen
func TestRegisterRejectsInvisibleCharactersInTheClientName(t *testing.T) {
	e := oauthEnv(t, nil)
	for name, clientName := range map[string]string{
		"right-to-left override": "Nahbar‮ Admin",
		"zero width space":       "Nah​bar",
		"private use":            "Nahbar",
		"line separator":         "Nahbar Admin",
		"no-break space":         "Nahbar Admin",
		"newline":                "Nahbar\nAdmin",
	} {
		rec := e.postJSON("/oauth/register", registration(map[string]any{"client_name": clientName}))
		if out := decodeBody(t, rec); rec.Code != 400 || out["error"] != "invalid_client_metadata" {
			t.Errorf("%s: status %d, body %v", name, rec.Code, out)
		}
	}
	// Ordinary non-ASCII names stay welcome.
	rec := e.postJSON("/oauth/register", registration(map[string]any{"client_name": "Pflege-Assistent für Büro 🙂"}))
	if rec.Code != 201 {
		t.Fatalf("a plain Unicode name: %d %s", rec.Code, rec.Body)
	}
	id := decodeBody(t, rec)["client_id"].(string)
	t.Cleanup(func() { _, _ = e.owner.Exec(context.Background(), `DELETE FROM oauth_clients WHERE id=$1`, id) })
}

// Story: mcp-schnittstelle: Registrierungsflut
func TestRegisterBudgetCoversAnIPv6PrefixAndAllAddressesTogether(t *testing.T) {
	e := oauthEnv(t, func(c *config.Config) { c.OAuthRegisterRateLimitPerMinute = 2 })
	var ids []string
	t.Cleanup(func() {
		for _, id := range ids {
			_, _ = e.owner.Exec(context.Background(), `DELETE FROM oauth_clients WHERE id=$1`, id)
		}
	})
	register := func(addr string) int {
		rec := e.postJSON("/oauth/register", registration(nil), withRemote(addr))
		if rec.Code == 201 {
			ids = append(ids, decodeBody(t, rec)["client_id"].(string))
		}
		return rec.Code
	}
	// Every address of one /64 belongs to one customer, so they share a budget.
	for i, addr := range []string{"[2001:db8:1:2::1]:1", "[2001:db8:1:2:ffff::9]:1"} {
		if code := register(addr); code != 201 {
			t.Fatalf("registration %d: %d", i, code)
		}
	}
	if code := register("[2001:db8:1:2:abcd::7]:1"); code != 429 {
		t.Fatalf("a third address of the same /64: %d, want 429", code)
	}
	if code := register("[2001:db8:1:3::1]:1"); code != 201 {
		t.Fatalf("another /64 keeps its own budget: %d", code)
	}

	// The global cap (ten times the per-address budget) stops a spread-out flood.
	e = oauthEnv(t, func(c *config.Config) { c.OAuthRegisterRateLimitPerMinute = 1 })
	var statuses []int
	for i := 0; i < 12; i++ {
		statuses = append(statuses, register("203.0.113."+strconv.Itoa(i+1)+":1"))
	}
	if statuses[9] != 201 || statuses[10] != 429 || statuses[11] != 429 {
		t.Fatalf("statuses %v: want ten registrations, then the global cap", statuses)
	}
}
