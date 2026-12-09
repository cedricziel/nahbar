package api

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"matthias/api/internal/config"
)

// The web server in front of the API is nginx (deploy/hive/nginx.conf). Its
// part of the scenario is proved by deploy/hive/test/nginx-trust.sh against a
// real nginx container in CI; this test pins the configuration that script
// depends on and checks the API side with the address nginx hands over.
//
// Story: mcp-schnittstelle: Weiterleitungs-Header aus dem LAN
func TestForwardedHeaderFromTheLANDoesNotReachTheAllowList(t *testing.T) {
	conf, err := os.ReadFile("../../../../deploy/hive/nginx.conf")
	if err != nil {
		t.Fatal(err)
	}
	text := string(conf)
	if got := regexp.MustCompile(`(?m)^\s*set_real_ip_from\s+(\S+);`).FindAllStringSubmatch(text, -1); len(got) != 1 || got[0][1] != "${TRUSTED_PROXY_CIDR}" {
		t.Fatalf("nginx trusts %v, want only the configured proxy ${TRUSTED_PROXY_CIDR}", got)
	}
	for _, directive := range []string{"real_ip_header X-Forwarded-For;", "proxy_set_header X-Real-IP $remote_addr;"} {
		if !strings.Contains(text, directive) {
			t.Fatalf("nginx.conf lacks %q", directive)
		}
	}
	compose, err := os.ReadFile("../../../../deploy/hive/docker-compose.yml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(compose), "CLIENT_IP_HEADER: X-Real-IP") {
		t.Fatal("the API does not read the address nginx hands over in X-Real-IP")
	}

	e := newEnvWith(t, func(c *config.Config) { c.ClientIPHeader = "X-Real-IP" })
	fx := e.newTenant(t)
	_, key := e.newKey(t, fx.Tokens["office"], map[string]any{"allowedCidrs": []string{"203.0.113.0/24"}})
	ping := `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	call := func(realIP string, opts ...reqOpt) int {
		opts = append(opts, withRemote("172.18.0.5:4711"), withHeader("Authorization", "Bearer "+key), withHeader("X-Real-IP", realIP))
		return e.send("POST", "/mcp", strings.NewReader(ping), opts...).Code
	}
	// A LAN host sends an allowed address in X-Forwarded-For; nginx ignores it
	// and reports the host's own address, which the allow-list refuses.
	if got := call("192.168.1.50", withHeader("X-Forwarded-For", "203.0.113.9")); got != 403 {
		t.Fatalf("LAN host with a forged X-Forwarded-For: status %d, want 403", got)
	}
	// The trusted proxy's forwarded address, as nginx reports it, passes.
	if got := call("203.0.113.9"); got != 200 {
		t.Fatalf("address from the trusted proxy: status %d, want 200", got)
	}
}
