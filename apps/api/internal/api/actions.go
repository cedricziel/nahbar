package api

import (
	"context"
	"encoding/json"
	"net/http"

	"matthias/api/internal/auth"
)

// actionEnv is what a business action needs from its caller. The REST handlers
// and the MCP tools both run the same actions through it, so they apply the same
// rules and write the same audit entries.
type actionEnv struct {
	Ctx    context.Context
	Q      Querier
	Claims *auth.Claims
}

func (s *Server) env(r *http.Request) actionEnv {
	return actionEnv{Ctx: r.Context(), Q: s.q(r), Claims: claimsFrom(r.Context())}
}

func (tc *ToolContext) env() actionEnv {
	return actionEnv{Ctx: tc.Ctx, Q: tc.Q, Claims: tc.Claims}
}

// audit records a business event with the actor, channel and request the
// transaction carries. A failed write panics with auditFailure; see tenantTx.
func (e actionEnv) audit(action, entity, entityID string, before, after any) {
	if e.Claims == nil {
		return
	}
	b, _ := json.Marshal(before)
	a, _ := json.Marshal(after)
	if _, err := e.Q.Exec(e.Ctx, `
		INSERT INTO audit_log (tenant_id, user_id, api_key_id, oauth_grant_id, role, action, entity, entity_id, before, after)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		e.Claims.TenantID, e.Claims.UserID, nilIfEmpty(e.Claims.APIKeyID), nilIfEmpty(e.Claims.OAuthGrantID), nilIfEmpty(e.Claims.Role), action, entity, nilIfEmpty(entityID), nullJSON(b), nullJSON(a)); err != nil {
		panic(auditFailure{err})
	}
}

// actionError is a refusal of a business action. Message is the English text
// of a plain failure, the key into userMessages; Body replaces it with the
// complete answer when the refusal carries a reason, fields or conflicts. A Body
// with its own "message" is sent as is, otherwise its German "error" doubles as
// "message".
type actionError struct {
	Status  int
	Message string
	Body    map[string]any
}

func refuse(status int, message string) *actionError {
	return &actionError{Status: status, Message: message}
}

// Error is the German text a tool shows to its caller.
func (e *actionError) Error() string {
	if text, ok := e.Body["message"].(string); ok {
		return text
	}
	if text, ok := e.Body["error"].(string); ok {
		return text
	}
	if text := userMessages[e.Message].text; text != "" {
		return text
	}
	return e.Message
}

// Reason is the stable code of a refusal the caller may react to.
func (e *actionError) Reason() string {
	if reason, ok := e.Body["reason"].(string); ok {
		return reason
	}
	return userMessages[e.Message].reason
}

func (e *actionError) write(w http.ResponseWriter) {
	if e.Body != nil {
		if _, ok := e.Body["message"]; ok {
			writeJSON(w, e.Status, e.Body)
		} else {
			writeGerman(w, e.Status, e.Body)
		}
		return
	}
	fail(w, e.Status, e.Message)
}

// conflictRefusal is the 409 for a visit or series that collides with the plan.
func conflictRefusal(conflicts, warnings []string) *actionError {
	return &actionError{Status: http.StatusConflict, Body: map[string]any{
		"error": conflicts[0], "conflicts": conflicts, "warnings": warnings}}
}
