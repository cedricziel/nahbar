package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"log/slog"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/db"
)

// Token prefixes make leaked secrets recognisable to secret scanners.
const (
	accessTokenPrefix  = "nat_"
	refreshTokenPrefix = "nrt_"
	authCodePrefix     = "noc_"
)

// OAuth scope vocabulary. Every grant carries the user's full role, so there
// is one scope; offline_access is accepted because clients send it when the
// metadata lists it. Refresh tokens follow the registered grant types, not the scope.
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

// oauthRoleAllowed applies OAUTH_ALLOWED_ROLES to a login's role keys: nil
// allows every login, otherwise one of its roles must be on the list.
func (s *Server) oauthRoleAllowed(roleKeys []string) bool {
	if s.cfg.OAuthAllowedRoles == nil {
		return true
	}
	return slices.ContainsFunc(roleKeys, func(key string) bool { return slices.Contains(s.cfg.OAuthAllowedRoles, key) })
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

// authenticateOAuth resolves an OAuth access token for /mcp. The lookup checks
// expiry, revocation, the audience and that the user may still sign in, and
// returns the user's current roles, so role changes apply at once. It answers
// the request itself and returns false when access is denied.
func (s *Server) authenticateOAuth(w http.ResponseWriter, r *http.Request, token string) (*Caller, bool) {
	var grantID string
	var roleKeys []string
	claims := &Caller{}
	err := s.db.QueryRow(r.Context(), `
		SELECT grant_id::text, tenant_id::text, user_id::text, name, email, role_keys, team, tenant_name, employee_id, client_id
		FROM lookup_oauth_token_roles($1, $2)`, hashOpaqueToken(token), s.mcpResource()).
		Scan(&grantID, &claims.TenantID, &claims.UserID, &claims.Name, &claims.Email, &roleKeys, &claims.Team,
			&claims.TenantName, &claims.EmployeeID, &claims.ClientID)
	if err != nil || !s.oauthRoleAllowed(roleKeys) {
		s.unauthorizedMCP(w, "invalid or expired access token", true)
		return nil, false
	}
	if ok, retry := s.limiter.Allow("oauth:" + grantID); !ok {
		failRateLimited(w, retry, "rate limit exceeded")
		return nil, false
	}
	claims.OAuthGrantID = grantID
	s.touchOAuthGrant(r.Context(), claims.TenantID, grantID)
	return claims, true
}

// oauthJob is the actor of the OAuth endpoints, which no signed-in user calls.
func oauthJob(tenantID string) db.Actor {
	return db.Actor{TenantID: tenantID, Channel: "system", Job: "OAuth"}
}

// touchOAuthGrant records the grant's last use, at most once a minute. A
// failure is logged and never fails the request.
func (s *Server) touchOAuthGrant(ctx context.Context, tenantID, grantID string) {
	err := s.withTenantTx(ctx, oauthJob(tenantID), func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE oauth_grants SET last_used_at = now()
			WHERE id = $1 AND (last_used_at IS NULL OR last_used_at < now() - interval '1 minute')`, grantID)
		return err
	})
	if err != nil {
		slog.Warn("could not record oauth grant use", "grantId", grantID, "error", err)
	}
}
