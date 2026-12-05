package api

import (
	"context"
	"net/http"
)

// actionEnv is what a business action needs from its caller. The REST handlers
// and the MCP tools both run the same actions through it, so they apply the same
// rules and write the same audit entries.
type actionEnv struct {
	Ctx    context.Context
	Q      Querier
	Claims *Caller
}

func (s *Server) env(r *http.Request) actionEnv {
	return actionEnv{Ctx: r.Context(), Q: s.q(r), Claims: claimsFrom(r.Context())}
}

func (tc *ToolContext) env() actionEnv {
	return actionEnv{Ctx: tc.Ctx, Q: tc.Q, Claims: tc.Claims}
}

// audit names a business event with the actor, channel and request the
// transaction carries. Inside a request the routing writes it when the answer
// goes out (see recordAction); elsewhere it is written at once. A failed write
// panics with auditFailure; see tenantTx.
func (e actionEnv) audit(action, entity, entityID string, before, after any) {
	if e.Claims == nil {
		return
	}
	a := newBufferedAction(e.Claims, action, entity, entityID, before, after)
	if buf := actionBufferFrom(e.Ctx); buf != nil {
		buf.add(a)
		return
	}
	a.write(e.Ctx, e.Q)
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
