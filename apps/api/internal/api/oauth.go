package api

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Token prefixes make leaked secrets recognisable to secret scanners.
const (
	accessTokenPrefix  = "nat_"
	refreshTokenPrefix = "nrt_"
	authCodePrefix     = "noc_"
)

// OAuth scope vocabulary. Every grant carries the user's full role, so there
// is one scope; offline_access is accepted because clients send it when the
// metadata lists it, and refresh tokens are always issued.
const (
	oauthScopeMCP     = "mcp"
	oauthScopeOffline = "offline_access"
)

// newOpaqueToken returns a random secret with the given prefix and the hash
// that is stored in its place.
func newOpaqueToken(prefix string) (token, hash string, err error) {
	random, err := randomURLToken(32)
	if err != nil {
		return "", "", err
	}
	token = prefix + random
	return token, hashOpaqueToken(token), nil
}

// randomURLToken returns n random bytes as unpadded base64url.
func randomURLToken(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashOpaqueToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// publicBase is the externally reachable origin: OAuth issuer and base of
// every endpoint URL. It comes from configuration, never from request headers.
func (s *Server) publicBase() string {
	return strings.TrimRight(s.cfg.PublicBaseURL, "/")
}

// mcpResource is the RFC 8707 resource identifier of the MCP endpoint and the
// audience of every access token.
func (s *Server) mcpResource() string { return s.publicBase() + "/mcp" }

// resourceMatches reports whether a client-supplied resource indicator names
// the MCP endpoint. The server has one resource, so the origin and a trailing
// slash are accepted as aliases: clients derive the indicator from the URL the
// user typed, and the token is bound to mcpResource either way.
func (s *Server) resourceMatches(resource string) bool {
	base := s.publicBase()
	return slices.Contains([]string{base, base + "/", s.mcpResource(), s.mcpResource() + "/"}, resource)
}

// oauthRoleAllowed applies OAUTH_ALLOWED_ROLES; nil allows every role.
func (s *Server) oauthRoleAllowed(role string) bool {
	return s.cfg.OAuthAllowedRoles == nil || slices.Contains(s.cfg.OAuthAllowedRoles, role)
}

// resourceMetadataURL is where /mcp points clients that need to authorize.
func (s *Server) resourceMetadataURL() string {
	return s.publicBase() + "/.well-known/oauth-protected-resource"
}

func (s *Server) protectedResourceMetadata(w http.ResponseWriter, _ *http.Request) {
	metadataCacheHeaders(w)
	writeJSON(w, http.StatusOK, map[string]any{
		"resource":                 s.mcpResource(),
		"authorization_servers":    []string{s.publicBase()},
		"bearer_methods_supported": []string{"header"},
		"scopes_supported":         []string{oauthScopeMCP},
		"resource_name":            "Nahbar MCP",
	})
}

func (s *Server) authorizationServerMetadata(w http.ResponseWriter, _ *http.Request) {
	base := s.publicBase()
	metadataCacheHeaders(w)
	writeJSON(w, http.StatusOK, map[string]any{
		"issuer":                                         base,
		"authorization_endpoint":                         base + "/oauth/authorize",
		"token_endpoint":                                 base + "/oauth/token",
		"registration_endpoint":                          base + "/oauth/register",
		"revocation_endpoint":                            base + "/oauth/revoke",
		"response_types_supported":                       []string{"code"},
		"response_modes_supported":                       []string{"query"},
		"grant_types_supported":                          []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":               []string{"S256"},
		"token_endpoint_auth_methods_supported":          []string{"none"},
		"revocation_endpoint_auth_methods_supported":     []string{"none"},
		"scopes_supported":                               []string{oauthScopeMCP, oauthScopeOffline},
		"authorization_response_iss_parameter_supported": true,
	})
}

// metadataCacheHeaders lets clients and proxies reuse discovery documents for
// a few minutes; they change only with PUBLIC_BASE_URL.
func metadataCacheHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "public, max-age=300")
}

// unauthorizedMCP answers 401 with the challenge MCP clients use to find the
// authorization server (RFC 9728, RFC 6750). invalidToken is true when a token
// was presented and rejected, false when none was sent.
func (s *Server) unauthorizedMCP(w http.ResponseWriter, message string, invalidToken bool) {
	challenge := `Bearer realm="nahbar-mcp"`
	if invalidToken {
		challenge += `, error="invalid_token"`
	}
	challenge += `, resource_metadata="` + s.resourceMetadataURL() + `"`
	w.Header().Set("WWW-Authenticate", challenge)
	fail(w, http.StatusUnauthorized, message)
}

// oauthError answers an OAuth endpoint error as RFC 6749 section 5.2 shapes it.
// Every OAuth JSON response is uncacheable, since bodies can carry secrets.
func oauthError(w http.ResponseWriter, status int, code, description string) {
	oauthJSON(w, status, map[string]string{"error": code, "error_description": description})
}

func oauthJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	writeJSON(w, status, body)
}

func retryAfterSeconds(d time.Duration) string {
	return strconv.Itoa(int(math.Ceil(d.Seconds())))
}
