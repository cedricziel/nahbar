package api

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"matthias/api/internal/auth"
	"matthias/api/internal/retention"
)

const (
	accessTokenTTL  = time.Hour
	refreshTokenTTL = 30 * 24 * time.Hour
	maxTokenForm    = 16 << 10

	// maxGrantLifetime bounds a grant from its consent, however often its
	// refresh token is rotated: after that the user connects the app again.
	maxGrantLifetime = retention.OAuthGrantDays * 24 * time.Hour
)

// oauthFailure is an RFC 6749 error to send after the transaction has ended.
// Reuse detection must commit the revocation and still answer with an error,
// so handlers return the failure as a value instead of aborting the transaction.
type oauthFailure struct {
	status      int
	code        string
	description string
}

func invalidGrant(description string) *oauthFailure {
	return &oauthFailure{http.StatusBadRequest, "invalid_grant", description}
}

// token is the OAuth token endpoint (RFC 6749 section 3.2) for public clients.
func (s *Server) token(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxTokenForm)
	if err := r.ParseForm(); err != nil {
		oauthError(w, http.StatusBadRequest, "invalid_request", "the body must be application/x-www-form-urlencoded")
		return
	}
	form := r.PostForm
	client, ok := s.loadOAuthClient(r.Context(), form.Get("client_id"))
	if !ok {
		w.Header().Set("WWW-Authenticate", `Basic realm="nahbar-oauth", charset="UTF-8"`)
		oauthError(w, http.StatusUnauthorized, "invalid_client", "client_id is missing or unknown")
		return
	}
	if resources := form["resource"]; len(resources) > 0 && !s.resourceMatches(resources[0]) {
		oauthError(w, http.StatusBadRequest, "invalid_target", "resource does not identify this MCP server")
		return
	}
	var (
		resp    map[string]any
		failure *oauthFailure
		err     error
	)
	switch form.Get("grant_type") {
	case "authorization_code":
		resp, failure, err = s.exchangeCode(r.Context(), form)
	case "refresh_token":
		if !slices.Contains(client.GrantTypes, "refresh_token") {
			failure = &oauthFailure{http.StatusBadRequest, "unauthorized_client", "the client did not register the refresh_token grant type"}
			break
		}
		resp, failure, err = s.exchangeRefreshToken(r.Context(), form)
	case "":
		failure = &oauthFailure{http.StatusBadRequest, "invalid_request", "grant_type is required"}
	default:
		failure = &oauthFailure{http.StatusBadRequest, "unsupported_grant_type", "grant_type must be authorization_code or refresh_token"}
	}
	switch {
	case err != nil:
		oauthError(w, http.StatusInternalServerError, "server_error", "could not issue tokens")
	case failure != nil:
		oauthError(w, failure.status, failure.code, failure.description)
	default:
		oauthJSON(w, http.StatusOK, resp)
	}
}

// tenantOfToken resolves the tenant of a code or token hash through the
// SECURITY DEFINER lookup, which is the only way to find it before a tenant
// context exists. It reports false for unknown hashes.
func (s *Server) tenantOfToken(ctx context.Context, hash string) (string, bool) {
	var tenantID *string
	if err := s.db.QueryRow(ctx, `SELECT oauth_token_tenant($1)::text`, hash).Scan(&tenantID); err != nil || tenantID == nil {
		return "", false
	}
	return *tenantID, true
}

func (s *Server) exchangeCode(ctx context.Context, form url.Values) (map[string]any, *oauthFailure, error) {
	code, verifier, redirectURI, clientID := form.Get("code"), form.Get("code_verifier"), form.Get("redirect_uri"), form.Get("client_id")
	if code == "" || redirectURI == "" || verifier == "" {
		return nil, &oauthFailure{http.StatusBadRequest, "invalid_request", "code, redirect_uri and code_verifier are required"}, nil
	}
	hash := hashOpaqueToken(code)
	tenantID, ok := s.tenantOfToken(ctx, hash)
	if !ok {
		return nil, invalidGrant("the code is unknown or expired"), nil
	}

	var (
		resp    map[string]any
		failure *oauthFailure
	)
	err := s.withTenantTx(ctx, oauthJob(tenantID), func(tx pgx.Tx) error {
		var (
			codeID, grantID, storedRedirect, challenge, grantClient, userID string
			expires, grantCreated                                           time.Time
			used, revoked                                                   *time.Time
			grantTypes                                                      []string
		)
		err := tx.QueryRow(ctx, `
			SELECT c.id::text, c.grant_id::text, c.redirect_uri, c.code_challenge, c.expires_at, c.used_at,
			       g.client_id::text, g.user_id::text, g.revoked_at, g.created_at, cl.grant_types
			FROM oauth_codes c JOIN oauth_grants g ON g.id = c.grant_id JOIN oauth_clients cl ON cl.id = g.client_id
			WHERE c.code_hash = $1 FOR UPDATE OF c`, hash).
			Scan(&codeID, &grantID, &storedRedirect, &challenge, &expires, &used, &grantClient, &userID, &revoked, &grantCreated, &grantTypes)
		if err != nil {
			failure = invalidGrant("the code is unknown or expired")
			return nil
		}
		if used != nil {
			// A second redemption means the code leaked: everything issued from it goes.
			s.revokeGrant(ctx, tx, grantActor(tenantID, userID, grantID), grantID, "code_reuse")
			failure = invalidGrant("the code was already used")
			return nil
		}
		switch {
		case revoked != nil || time.Now().After(expires):
			failure = invalidGrant("the code is unknown or expired")
		case !equalStrings(grantClient, clientID) || !equalStrings(storedRedirect, redirectURI):
			failure = invalidGrant("the code was issued for another client or redirect URI")
		case !pkceMatches(challenge, verifier):
			failure = invalidGrant("code_verifier does not match the code_challenge")
		}
		if failure != nil {
			return nil
		}
		claims, err := s.oauthUserClaims(ctx, tx, tenantID, userID, grantID)
		if err != nil {
			failure = invalidGrant("the user may no longer connect apps")
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE oauth_codes SET used_at = now() WHERE id = $1`, codeID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE oauth_grants SET activated_at = now(), last_used_at = now() WHERE id = $1`, grantID); err != nil {
			return err
		}
		if resp, err = s.issueTokens(ctx, tx, tenantID, grantID, grantCreated.Add(maxGrantLifetime), slices.Contains(grantTypes, "refresh_token")); err != nil {
			return err
		}
		s.auditAs(ctx, tx, claims, "oauth.token", "oauth_grant", grantID, nil, map[string]any{"grantType": "authorization_code", "clientId": grantClient})
		return nil
	})
	return resp, failure, err
}

func (s *Server) exchangeRefreshToken(ctx context.Context, form url.Values) (map[string]any, *oauthFailure, error) {
	refresh, clientID := form.Get("refresh_token"), form.Get("client_id")
	if refresh == "" {
		return nil, &oauthFailure{http.StatusBadRequest, "invalid_request", "refresh_token is required"}, nil
	}
	hash := hashOpaqueToken(refresh)
	tenantID, ok := s.tenantOfToken(ctx, hash)
	if !ok {
		return nil, invalidGrant("the refresh token is unknown or expired"), nil
	}

	var (
		resp    map[string]any
		failure *oauthFailure
	)
	err := s.withTenantTx(ctx, oauthJob(tenantID), func(tx pgx.Tx) error {
		var (
			tokenID, grantID, grantClient, userID string
			expires, grantCreated                 time.Time
			used, revoked                         *time.Time
		)
		err := tx.QueryRow(ctx, `
			SELECT t.id::text, t.grant_id::text, t.expires_at, t.used_at, g.client_id::text, g.user_id::text, g.revoked_at, g.created_at
			FROM oauth_tokens t JOIN oauth_grants g ON g.id = t.grant_id
			WHERE t.token_hash = $1 AND t.kind = 'refresh' FOR UPDATE OF t`, hash).
			Scan(&tokenID, &grantID, &expires, &used, &grantClient, &userID, &revoked, &grantCreated)
		if err != nil {
			failure = invalidGrant("the refresh token is unknown or expired")
			return nil
		}
		if !equalStrings(grantClient, clientID) {
			failure = invalidGrant("the refresh token was issued to another client")
			return nil
		}
		if used != nil {
			// A rotated token came back: the family is compromised (RFC 9700 4.14).
			s.revokeGrant(ctx, tx, grantActor(tenantID, userID, grantID), grantID, "refresh_reuse")
			failure = invalidGrant("the refresh token was already used")
			return nil
		}
		grantEnd := grantCreated.Add(maxGrantLifetime)
		if revoked != nil || time.Now().After(expires) {
			failure = invalidGrant("the refresh token is unknown or expired")
			return nil
		}
		if time.Now().After(grantEnd) {
			failure = invalidGrant("the grant reached its maximum lifetime, connect the app again")
			return nil
		}
		claims, err := s.oauthUserClaims(ctx, tx, tenantID, userID, grantID)
		if err != nil {
			failure = invalidGrant("the user may no longer connect apps")
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE oauth_tokens SET used_at = now() WHERE id = $1`, tokenID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE oauth_grants SET last_used_at = now() WHERE id = $1`, grantID); err != nil {
			return err
		}
		if resp, err = s.issueTokens(ctx, tx, tenantID, grantID, grantEnd, true); err != nil {
			return err
		}
		s.auditAs(ctx, tx, claims, "oauth.refresh", "oauth_grant", grantID, nil, map[string]any{"clientId": grantClient})
		return nil
	})
	return resp, failure, err
}

// issueTokens stores a fresh access token, and a refresh token when the client
// registered for one, and returns the RFC 6749 token response. Neither token
// outlives grantEnd, the end of the grant's maximum lifetime.
func (s *Server) issueTokens(ctx context.Context, tx pgx.Tx, tenantID, grantID string, grantEnd time.Time, withRefresh bool) (map[string]any, error) {
	now := time.Now()
	store := func(kind, prefix string, ttl time.Duration) (string, error) {
		token, hash, err := newOpaqueToken(prefix)
		if err != nil {
			return "", err
		}
		expires := now.Add(ttl)
		if expires.After(grantEnd) {
			expires = grantEnd
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO oauth_tokens (tenant_id, grant_id, kind, token_hash, expires_at) VALUES ($1,$2,$3,$4,$5)`,
			tenantID, grantID, kind, hash, expires)
		return token, err
	}
	access, err := store("access", accessTokenPrefix, accessTokenTTL)
	if err != nil {
		return nil, err
	}
	resp := map[string]any{
		"access_token": access, "token_type": "Bearer", "expires_in": int(min(accessTokenTTL, time.Until(grantEnd)).Seconds()),
		"scope": oauthScopeMCP,
	}
	if withRefresh {
		if resp["refresh_token"], err = store("refresh", refreshTokenPrefix, refreshTokenTTL); err != nil {
			return nil, err
		}
	}
	return resp, nil
}

var errOAuthRoleNotAllowed = errors.New("the role may not connect apps")

// oauthUserClaims rechecks that the grant's user may still sign in and connect
// apps, and returns the claims to audit with.
func (s *Server) oauthUserClaims(ctx context.Context, tx pgx.Tx, tenantID, userID, grantID string) (*Caller, error) {
	roleKeys, err := s.activeUserRoles(ctx, tx, userID, nil)
	if err != nil {
		return nil, err
	}
	if !s.oauthRoleAllowed(roleKeys) {
		return nil, errOAuthRoleNotAllowed
	}
	return oauthActor(userID, tenantID, grantID, roleKeys), nil
}

// revokeGrant ends a grant: it can no longer refresh, and its tokens stop
// working at once. The row stays so the audit trail can still name it. actor is
// who ended it. Errors are not returned because every caller is already on a
// refusal path or has nothing to undo.
func (s *Server) revokeGrant(ctx context.Context, q Querier, actor *Caller, grantID, reason string) {
	_, _ = q.Exec(ctx, `UPDATE oauth_grants SET revoked_at = now(), revoked_reason = $2 WHERE id = $1 AND revoked_at IS NULL`, grantID, reason)
	_, _ = q.Exec(ctx, `DELETE FROM oauth_tokens WHERE grant_id = $1`, grantID)
	_, _ = q.Exec(ctx, `DELETE FROM oauth_codes WHERE grant_id = $1`, grantID)
	s.auditAs(ctx, q, actor, "oauth.revoke", "oauth_grant", grantID, nil, map[string]any{"reason": reason})
}

// grantActor is the audit identity for token endpoint events, where the grant's
// own user acts through the client.
func grantActor(tenantID, userID, grantID string) *Caller {
	return &Caller{Claims: auth.Claims{UserID: userID, TenantID: tenantID, OAuthGrantID: grantID}}
}

func equalStrings(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

// pkceMatches checks an S256 code_verifier against the stored challenge in
// constant time.
func pkceMatches(challenge, verifier string) bool {
	if !pkceValue.MatchString(verifier) {
		return false
	}
	sum := sha256.Sum256([]byte(verifier))
	return equalStrings(challenge, base64.RawURLEncoding.EncodeToString(sum[:]))
}

// revoke is the RFC 7009 revocation endpoint. Whoever holds a token may end
// its grant, so a revoked access token takes the refresh token with it and
// the other way round. Unknown tokens, and tokens of another client, answer
// 200 as well: the endpoint must not reveal which tokens exist.
func (s *Server) revoke(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxTokenForm)
	if err := r.ParseForm(); err != nil || r.PostForm.Get("token") == "" {
		oauthError(w, http.StatusBadRequest, "invalid_request", "token is required")
		return
	}
	hash := hashOpaqueToken(r.PostForm.Get("token"))
	if tenantID, ok := s.tenantOfToken(r.Context(), hash); ok {
		clientID := r.PostForm.Get("client_id")
		err := s.withTenantTx(r.Context(), oauthJob(tenantID), func(tx pgx.Tx) error {
			var grantID, grantClient, userID string
			if err := tx.QueryRow(r.Context(), `
				SELECT g.id::text, g.client_id::text, g.user_id::text
				FROM oauth_tokens t JOIN oauth_grants g ON g.id = t.grant_id
				WHERE t.token_hash = $1`, hash).Scan(&grantID, &grantClient, &userID); err != nil {
				return nil // a code, or a token that just vanished
			}
			if clientID == "" || equalStrings(grantClient, clientID) {
				s.revokeGrant(r.Context(), tx, grantActor(tenantID, userID, grantID), grantID, "revoked_by_client")
			}
			return nil
		})
		if err != nil {
			oauthError(w, http.StatusInternalServerError, "server_error", "could not revoke the token")
			return
		}
	}
	oauthJSON(w, http.StatusOK, map[string]any{})
}
