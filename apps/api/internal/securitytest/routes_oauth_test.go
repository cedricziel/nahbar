package securitytest

// OAuth routes of the MCP authorization server. The public ones authenticate
// through their own parameters, cookies and tokens; TestOAuth* in oauth_test.go
// (security build tag) probes them.
func init() {
	routes = append(routes,
		route{Method: "GET", Pattern: "/.well-known/oauth-protected-resource", Public: true},
		route{Method: "GET", Pattern: "/.well-known/oauth-protected-resource/mcp", Public: true},
		route{Method: "GET", Pattern: "/.well-known/oauth-authorization-server", Public: true},
		route{Method: "GET", Pattern: "/.well-known/oauth-authorization-server/mcp", Public: true},
		route{Method: "GET", Pattern: "/.well-known/openid-configuration", Public: true},
		route{Method: "GET", Pattern: "/.well-known/openid-configuration/mcp", Public: true},
	)
}
func init() {
	routes = append(routes,
		route{Method: "POST", Pattern: "/oauth/register", Public: true},
	)
}
func init() {
	routes = append(routes,
		route{Method: "GET", Pattern: "/oauth/authorize", Public: true},
		route{Method: "POST", Pattern: "/oauth/authorize", Public: true},
	)
}
func init() {
	routes = append(routes,
		route{Method: "POST", Pattern: "/oauth/token", Public: true},
		route{Method: "POST", Pattern: "/oauth/revoke", Public: true},
	)
}
func init() {
	routes = append(routes,
		route{Method: "GET", Pattern: "/api/v1/oauth/grants"},
		route{Method: "DELETE", Pattern: "/api/v1/oauth/grants/{id}", Kind: "oauthGrant"},
	)
}
