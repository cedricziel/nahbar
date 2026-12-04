package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/config"
)

func TestParseAllowedCIDRs(t *testing.T) {
	got, err := parseAllowedCIDRs([]string{" 10.0.0.0/8 ", "192.168.1.5", "2001:db8::1", "2001:db8::/32", ""})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"10.0.0.0/8", "192.168.1.5/32", "2001:db8::1/128", "2001:db8::/32"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	mapped, err := parseAllowedCIDRs([]string{"::ffff:203.0.113.9", "::ffff:203.0.113.0/120", "::ffff:0:0/96", "::ffff:0:0/95"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"203.0.113.9/32", "203.0.113.0/24", "0.0.0.0/0", "::fffe:0:0/95"}; !slices.Equal(mapped, want) {
		t.Fatalf("mapped IPv4 entries not normalized: got %v, want %v", mapped, want)
	}
	for _, bad := range []string{"10.0.0.0/33", "not-an-ip", "10.0.0.0/8/9"} {
		if _, err := parseAllowedCIDRs([]string{bad}); err == nil {
			t.Fatalf("%q accepted", bad)
		}
	}
}

func TestIPAllowed(t *testing.T) {
	ip := netip.MustParseAddr("203.0.113.9")
	for _, tc := range []struct {
		name  string
		cidrs []string
		addr  netip.Addr
		want  bool
	}{
		{"empty list allows any", nil, ip, true},
		{"empty list allows unknown address", nil, netip.Addr{}, true},
		{"inside range", []string{"203.0.113.0/24"}, ip, true},
		{"outside range", []string{"198.51.100.0/24"}, ip, false},
		{"second entry matches", []string{"198.51.100.0/24", "203.0.113.9/32"}, ip, true},
		{"unknown address denied", []string{"203.0.113.0/24"}, netip.Addr{}, false},
		{"mapped ipv4", []string{"203.0.113.0/24"}, netip.MustParseAddr("::ffff:203.0.113.9"), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ipAllowed(tc.cidrs, tc.addr); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestClientIP(t *testing.T) {
	req := func() *http.Request {
		r := httptest.NewRequest("GET", "/mcp", nil)
		r.RemoteAddr = "203.0.113.9:4711"
		r.Header.Set("X-Real-IP", "198.51.100.7")
		r.Header.Set("True-Client-IP", "10.0.0.1")
		r.Header.Set("X-Forwarded-For", "10.0.0.2, 198.51.100.8")
		return r
	}
	direct := &Server{}
	if got := direct.clientIP(req()); got != netip.MustParseAddr("203.0.113.9") {
		t.Fatalf("without proxy header the TCP peer must win, got %v", got)
	}
	proxied := &Server{cfg: config.Config{ClientIPHeader: "X-Real-IP"}}
	if got := proxied.clientIP(req()); got != netip.MustParseAddr("198.51.100.7") {
		t.Fatalf("configured header ignored, got %v", got)
	}
	forwarded := &Server{cfg: config.Config{ClientIPHeader: "X-Forwarded-For"}}
	if got := forwarded.clientIP(req()); got != netip.MustParseAddr("198.51.100.8") {
		t.Fatalf("last forwarded entry must win, got %v", got)
	}
	missing := &Server{cfg: config.Config{ClientIPHeader: "X-Missing"}}
	if got := missing.clientIP(req()); got.IsValid() {
		t.Fatalf("missing header must yield no address, got %v", got)
	}
}

func TestClientAddrMiddleware(t *testing.T) {
	seen := func(s *Server, header, value string) string {
		var got string
		h := s.clientAddr(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = r.RemoteAddr }))
		r := httptest.NewRequest("GET", "/mcp", nil)
		r.RemoteAddr = "172.18.0.5:4711"
		r.Header.Set("True-Client-IP", "10.9.9.9")
		r.Header.Set("X-Forwarded-For", "10.8.8.8")
		if header != "" {
			r.Header.Set(header, value)
		}
		h.ServeHTTP(httptest.NewRecorder(), r)
		return got
	}
	if got := seen(&Server{}, "", ""); got != "172.18.0.5:4711" {
		t.Fatalf("without CLIENT_IP_HEADER the peer must stay, got %q", got)
	}
	proxied := &Server{cfg: config.Config{ClientIPHeader: "X-Real-IP"}}
	if got := seen(proxied, "X-Real-IP", "198.51.100.7"); got != "198.51.100.7" {
		t.Fatalf("logged address must match the allow-list address, got %q", got)
	}
	if got := seen(proxied, "X-Real-IP", "garbage"); got != "172.18.0.5:4711" {
		t.Fatalf("invalid header must leave the peer, got %q", got)
	}
}

func TestAPIKeyAbuseProtection(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is unset")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	cfg := config.Config{JWTSecret: "test-secret-32-bytes-long-enough", TokenTTLHours: 1, APIKeyRateLimitPerMinute: 3}
	handler := New(cfg, pool).Handler()

	do := func(method, path, token, body, remote string, headers ...string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if remote != "" {
			req.RemoteAddr = remote
		}
		for i := 0; i+1 < len(headers); i += 2 {
			req.Header.Set(headers[i], headers[i+1])
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	decodeBody := func(rec *httptest.ResponseRecorder) map[string]any {
		t.Helper()
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%v: %s", err, rec.Body.String())
		}
		return out
	}
	login := decodeBody(do("POST", "/api/v1/auth/login", "", `{"email":"demo@matthias.de","password":"demo1234"}`, ""))["token"].(string)
	createKey := func(body string) map[string]any {
		t.Helper()
		rec := do("POST", "/api/v1/api-keys", login, body, "")
		if rec.Code != 201 {
			t.Fatalf("create key: %d %s", rec.Code, rec.Body.String())
		}
		out := decodeBody(rec)
		t.Cleanup(func() { do("DELETE", "/api/v1/api-keys/"+out["id"].(string), login, "", "") })
		return out
	}
	ping := `{"jsonrpc":"2.0","id":1,"method":"ping"}`

	if rec := do("POST", "/api/v1/api-keys", login, `{"name":"bad","allowedCidrs":["999.1.1.1/8"]}`, ""); rec.Code != 400 {
		t.Fatalf("invalid CIDR accepted: %d", rec.Code)
	}

	t.Run("rate limit applies per key", func(t *testing.T) {
		busy := createKey(`{"name":"busy"}`)["key"].(string)
		quiet := createKey(`{"name":"quiet"}`)["key"].(string)
		for i := 0; i < 3; i++ {
			if rec := do("POST", "/mcp", busy, ping, ""); rec.Code != 200 {
				t.Fatalf("request %d: %d", i+1, rec.Code)
			}
		}
		rec := do("POST", "/mcp", busy, ping, "")
		if rec.Code != http.StatusTooManyRequests {
			t.Fatalf("limit not enforced: %d %s", rec.Code, rec.Body.String())
		}
		if rec.Header().Get("Retry-After") == "" {
			t.Fatal("429 without Retry-After")
		}
		if rec := do("POST", "/mcp", quiet, ping, ""); rec.Code != 200 {
			t.Fatalf("other key affected: %d", rec.Code)
		}
		for i := 0; i < 5; i++ {
			if rec := do("POST", "/mcp", login, ping, ""); rec.Code != 200 {
				t.Fatalf("JWT limited: %d", rec.Code)
			}
		}
	})

	t.Run("ip allow-list", func(t *testing.T) {
		created := createKey(`{"name":"pinned","allowedCidrs":["203.0.113.0/24","192.0.2.77"]}`)
		if !slices.Equal(toStrings(created["allowedCidrs"]), []string{"203.0.113.0/24", "192.0.2.77/32"}) {
			t.Fatalf("create response: %v", created)
		}
		key := created["key"].(string)
		if rec := do("POST", "/mcp", key, ping, "203.0.113.9:5000"); rec.Code != 200 {
			t.Fatalf("allowed address rejected: %d", rec.Code)
		}
		if rec := do("POST", "/mcp", key, ping, "198.51.100.1:5000"); rec.Code != http.StatusForbidden {
			t.Fatalf("disallowed address: %d", rec.Code)
		}
		if rec := do("POST", "/mcp", key, ping, "198.51.100.1:5000", "X-Real-IP", "203.0.113.9", "True-Client-IP", "203.0.113.9", "X-Forwarded-For", "203.0.113.9"); rec.Code != http.StatusForbidden {
			t.Fatalf("spoofed forwarding headers bypassed the allow-list: %d", rec.Code)
		}
		rec := do("GET", "/api/v1/api-keys", login, "", "")
		var listed struct{ Items []map[string]any }
		if err := json.Unmarshal(rec.Body.Bytes(), &listed); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, it := range listed.Items {
			if it["id"] == created["id"] {
				found = slices.Equal(toStrings(it["allowedCidrs"]), []string{"203.0.113.0/24", "192.0.2.77/32"})
			}
		}
		if !found {
			t.Fatalf("list lacks allowedCidrs: %s", rec.Body.String())
		}
	})
}

func toStrings(v any) []string {
	items, _ := v.([]any)
	out := make([]string, 0, len(items))
	for _, it := range items {
		s, _ := it.(string)
		out = append(out, s)
	}
	return out
}
