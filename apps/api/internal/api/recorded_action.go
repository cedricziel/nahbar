package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"
)

// An action is one business event in audit_log. A handler names it with
// Server.audit; the routing writes it. The request collects its actions in an
// actionBuffer and writes them in the request's transaction when the answer is
// about to be sent, or not at all when the request fails.

const actionBufferKey ctxKey = "actions"

type bufferedAction struct {
	claims                   *Caller
	action, entity, entityID string
	before, after            []byte
}

type actionBuffer struct {
	mu                  sync.Mutex
	actions             []bufferedAction
	flushedBeforeCommit bool
	// replayed marks a request that only repeated an earlier answer and changed nothing.
	replayed bool
}

func (b *actionBuffer) add(a bufferedAction) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.actions = append(b.actions, a)
}

func (b *actionBuffer) len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.actions)
}

// truncate drops the actions added after the buffer held n, for work that was rolled back.
func (b *actionBuffer) truncate(n int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.actions = b.actions[:n]
}

func (b *actionBuffer) take() []bufferedAction {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.actions
	b.actions = nil
	return out
}

func actionBufferFrom(ctx context.Context) *actionBuffer {
	b, _ := ctx.Value(actionBufferKey).(*actionBuffer)
	return b
}

// markReplayed tells the routing that the request changed nothing, so it needs no default action.
func markReplayed(ctx context.Context) {
	if b := actionBufferFrom(ctx); b != nil {
		b.mu.Lock()
		b.replayed = true
		b.mu.Unlock()
	}
}

func newBufferedAction(c *Caller, action, entity, entityID string, before, after any) bufferedAction {
	b, _ := json.Marshal(before)
	a, _ := json.Marshal(after)
	return bufferedAction{claims: c, action: action, entity: entity, entityID: entityID, before: b, after: a}
}

// write inserts the action into audit_log. A failed write panics with
// auditFailure; see tenantTx.
func (a bufferedAction) write(ctx context.Context, q Querier) {
	if err := a.insert(ctx, q); err != nil {
		panic(auditFailure{err})
	}
}

func (a bufferedAction) insert(ctx context.Context, q Querier) error {
	_, err := q.Exec(ctx, `
		INSERT INTO audit_log (tenant_id, user_id, api_key_id, oauth_grant_id, role, action, entity, entity_id, before, after)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		a.claims.TenantID, a.claims.UserID, nilIfEmpty(a.claims.APIKeyID), nilIfEmpty(a.claims.OAuthGrantID),
		nilIfEmpty(a.claims.roleKeys()), a.action, a.entity, nilIfEmpty(a.entityID), nullJSON(a.before), nullJSON(a.after))
	return err
}

func writesData(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}

// firstUUIDParam is the first path parameter of the request that is a UUID.
func firstUUIDParam(r *http.Request) string {
	if rc := chi.RouteContext(r.Context()); rc != nil {
		for _, v := range rc.URLParams.Values {
			if mustUUID(v) {
				return v
			}
		}
	}
	return ""
}

// defaultAction is what a writing request leaves when its handler names no
// action: the route's permission as the action, the module as the entity and
// the first id of the path.
func defaultAction(r *http.Request, spec routeSpec) bufferedAction {
	action := spec.Permission
	if action == "" {
		action = spec.Module + "." + strings.ToLower(spec.Method)
	}
	return newBufferedAction(claimsFrom(r.Context()), action, spec.Module, firstUUIDParam(r), nil,
		map[string]string{"method": spec.Method, "route": spec.Pattern})
}

// recordAction collects the actions of a route's handler and writes them, in
// the request's transaction, just before the answer goes out. A request that
// ends with an error writes none; its transaction is rolled back. A request
// that writes data and named no action gets the default action unless the
// route records per tool call (spec.Dispatch).
func (s *Server) recordAction(spec routeSpec) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			buf := &actionBuffer{}
			r = r.WithContext(context.WithValue(r.Context(), actionBufferKey, buf))
			flush := func(allowDefault bool) {
				actions := buf.take()
				if allowDefault && len(actions) == 0 && writesData(r.Method) && !spec.Dispatch && !spec.Private && !buf.replayed && !buf.flushedBeforeCommit && claimsFrom(r.Context()) != nil {
					actions = append(actions, defaultAction(r, spec))
				}
				q := s.q(r)
				for _, a := range actions {
					a.write(r.Context(), q)
				}
			}
			rw := &flushingWriter{ResponseWriter: w, beforeHeader: func(status int) {
				if status < http.StatusBadRequest {
					flush(true)
				}
			}}
			next.ServeHTTP(rw, r)
			if !rw.sent {
				// A handler that ran out of time answers nothing; the Timeout
				// middleware then answers 504, which a 200 here would pre-empt.
				if !errors.Is(r.Context().Err(), context.DeadlineExceeded) {
					rw.WriteHeader(http.StatusOK)
				}
			} else if rw.status < http.StatusBadRequest {
				flush(false) // actions named after the first byte went out
			}
		})
	}
}

// flushingWriter calls beforeHeader once with the status, before the first
// header or body byte reaches the client, so a failing write can still turn
// the answer into an error.
type flushingWriter struct {
	http.ResponseWriter
	beforeHeader func(status int)
	sent         bool
	status       int
}

func (w *flushingWriter) WriteHeader(status int) {
	if !w.sent {
		w.sent, w.status = true, status
		w.beforeHeader(status)
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *flushingWriter) Write(b []byte) (int, error) {
	if !w.sent {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func (w *flushingWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
