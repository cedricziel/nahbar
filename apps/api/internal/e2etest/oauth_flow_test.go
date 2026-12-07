//go:build e2e

package e2etest

import (
	"net/http"
	"strings"
	"testing"

	"matthias/api/internal/oauthtest"
)

// TestOAuthConnectsAnMCPApp walks what a chat assistant does when a user adds
// Nahbar as a connector: discover, register, send the user through login and
// consent, call the MCP endpoint, keep the session alive with the refresh
// token, and finally lose access when the user disconnects the app.
func TestOAuthConnectsAnMCPApp(t *testing.T) {
	base := baseURL(t)
	office := login(t, base, envOr("E2E_OFFICE_EMAIL", "demo@matthias.de"))
	client, err := oauthtest.New(base)
	if err != nil {
		t.Fatal(err)
	}
	tools := func(token string) int {
		status, err := client.ToolsStatus(token)
		if err != nil {
			t.Fatal(err)
		}
		return status
	}

	clientID, first, err := client.Connect("E2E Assistent", office.email, envOr("E2E_PASSWORD", "demo1234"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, g := range office.send(t, "GET", "/api/v1/oauth/grants", nil, nil).items(t) {
			if g["clientId"] == clientID {
				office.send(t, "DELETE", "/api/v1/oauth/grants/"+g["id"].(string), nil, nil)
			}
		}
	})
	if first.ExpiresIn <= 0 {
		t.Errorf("expires_in = %d, want a positive lifetime", first.ExpiresIn)
	}
	if got := tools(first.Access); got != http.StatusOK {
		t.Fatalf("tools/list with the access token: status %d", got)
	}
	whoami, err := client.MCP(first.Access, "tools/call", map[string]any{"name": "whoami", "arguments": map[string]any{}})
	if err != nil || whoami.Status != http.StatusOK || !strings.Contains(string(whoami.Body), `"roles":"Admin"`) {
		t.Errorf("whoami as the office user: %v %d %s", err, whoami.Status, whoami.Body)
	}

	// The app shows up in the user's list with a client name and redirect host.
	var grant map[string]any
	for _, g := range office.must(t, http.StatusOK, "GET", "/api/v1/oauth/grants", nil).items(t) {
		if g["clientId"] == clientID {
			grant = g
		}
	}
	if grant == nil || grant["clientName"] != "E2E Assistent" || grant["redirectHost"] != "client.example" {
		t.Fatalf("connected app in the grant list: %v", grant)
	}

	// Refresh rotates both tokens; the spent refresh token is dead.
	res, err := client.Refresh(clientID, first.Refresh)
	if err != nil {
		t.Fatal(err)
	}
	second, err := oauthtest.ParseTokens(res)
	if err != nil {
		t.Fatal(err)
	}
	if got := tools(second.Access); got != http.StatusOK {
		t.Errorf("tools/list with the refreshed access token: status %d", got)
	}
	if spent, _ := client.Refresh(clientID, first.Refresh); spent.Status != http.StatusBadRequest {
		t.Errorf("a spent refresh token: status %d, want 400", spent.Status)
	}
	// That reuse attempt ended the grant, so sign in again for the revocation path.
	if got := tools(second.Access); got != http.StatusUnauthorized {
		t.Errorf("access token after refresh reuse: status %d, want 401", got)
	}

	third, err := client.ConnectAs(clientID, office.email, envOr("E2E_PASSWORD", "demo1234"))
	if err != nil {
		t.Fatal(err)
	}
	if res, _ := client.Revoke(clientID, third.Refresh); res.Status != http.StatusOK {
		t.Fatalf("revoke: status %d", res.Status)
	}
	if got := tools(third.Access); got != http.StatusUnauthorized {
		t.Errorf("access token after revocation: status %d, want 401", got)
	}
}
