package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"matthias/api/internal/retention"
)

// listOAuthGrants lists the apps connected to the caller's account. Office and
// pdl may ask for every grant of the tenant with ?scope=tenant, like they
// manage every API key.
func (s *Server) listOAuthGrants(w http.ResponseWriter, r *http.Request) {
	claims := claimsFrom(r.Context())
	wholeTenant := r.URL.Query().Get("scope") == "tenant"
	if wholeTenant && !can(claims, "zugaenge.verwalten") {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return
	}
	rows, err := s.q(r).Query(r.Context(), `
		SELECT g.id::text, g.client_id::text, c.client_name, c.redirect_uris[1], g.user_id::text, u.name, u.role,
		       ARRAY(SELECT ur.role_key FROM user_roles ur WHERE ur.user_id = u.id ORDER BY ur.role_key),
		       g.activated_at, g.last_used_at,
		       LEAST((SELECT max(t.expires_at) FROM oauth_tokens t WHERE t.grant_id = g.id AND t.kind = 'refresh' AND t.used_at IS NULL),
		             g.created_at + make_interval(days => $4))
		FROM oauth_grants g
		JOIN oauth_clients c ON c.id = g.client_id
		JOIN users u ON u.id = g.user_id
		WHERE g.tenant_id = $1 AND g.activated_at IS NOT NULL AND g.revoked_at IS NULL
		  AND g.created_at > now() - make_interval(days => $4)
		  AND ($2 OR g.user_id = $3)
		ORDER BY g.activated_at DESC`, claims.TenantID, wholeTenant, claims.UserID, retention.OAuthGrantDays)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load connected apps")
		return
	}
	defer rows.Close()
	out := make([]map[string]any, 0, 10)
	for rows.Next() {
		var id, clientID, clientName, redirect, userID, userName, role string
		var roleKeys []string
		var connected time.Time
		var lastUsed, expires *time.Time
		if err := rows.Scan(&id, &clientID, &clientName, &redirect, &userID, &userName, &role, &roleKeys, &connected, &lastUsed, &expires); err != nil {
			fail(w, http.StatusInternalServerError, "could not read connected app")
			return
		}
		out = append(out, map[string]any{
			"id": id, "clientId": clientID, "clientName": clientName, "redirectHost": hostOf(redirect),
			"userId": userID, "userName": userName, "userRole": role, "userRoles": roleKeys,
			"connectedAt": connected, "lastUsedAt": lastUsed, "expiresAt": expires,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

// deleteOAuthGrant revokes a grant: its owner may, and so may office and pdl
// for the whole tenant. A grant the caller may not see answers 404.
func (s *Server) deleteOAuthGrant(w http.ResponseWriter, r *http.Request) {
	claims := claimsFrom(r.Context())
	id := chi.URLParam(r, "id")
	if !mustUUID(id) {
		fail(w, http.StatusNotFound, "connected app not found")
		return
	}
	var ownerID string
	err := s.q(r).QueryRow(r.Context(), `
		SELECT user_id::text FROM oauth_grants WHERE tenant_id = $1 AND id = $2 AND activated_at IS NOT NULL AND revoked_at IS NULL`,
		claims.TenantID, id).Scan(&ownerID)
	if err != nil || (ownerID != claims.UserID && !can(claims, "zugaenge.verwalten")) {
		fail(w, http.StatusNotFound, "connected app not found")
		return
	}
	reason := "revoked_by_user"
	if ownerID != claims.UserID {
		reason = "revoked_by_admin"
	}
	s.revokeGrant(r.Context(), s.q(r), claims, id, reason)
	w.WriteHeader(http.StatusNoContent)
}
