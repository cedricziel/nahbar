package api

import (
	"context"
	"errors"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"matthias/api/internal/accesslog"
)

// The access log gets one entry per request and one per tool call. An entry
// names the caller, the route pattern, the ids the request touched and the
// status. It never holds a query string, a search term, a body, an email or a
// name: the only free values it takes over are UUIDs from path parameters and
// tool arguments. The entries are written by Server.access, outside the
// request's transaction, so a refused or rolled-back request stays on record.

const accessRecordKey ctxKey = "access"

const (
	// maxAccessIDs bounds the ids of one entry; a tool call with a long list of
	// ids would otherwise make one row as long as its argument.
	maxAccessIDs = 20
	// unknownTool stands in for a tool name that no tool has: the name came from
	// the caller and may be anything, a person's name included.
	unknownTool = "(unknown)"
)

// accessRecord is what the layers of a request learn for its access log entry.
// logAccess creates it, the inner middleware fill it, and logAccess reads it
// once the answer is out.
type accessRecord struct {
	mu     sync.Mutex
	caller *Caller
	entity string
	ids    []string
	// unlogged leaves a successful request out of the log, see noteUnlogged.
	unlogged bool
	// tools are the entries of the tool calls; logAccess writes them with the
	// request's own once its transaction has ended and released its connection.
	tools []accesslog.Entry
}

func accessRecordFrom(ctx context.Context) *accessRecord {
	a, _ := ctx.Value(accessRecordKey).(*accessRecord)
	return a
}

// noteCaller tells the access log who made the request.
func noteCaller(ctx context.Context, c *Caller) {
	if a := accessRecordFrom(ctx); a != nil {
		a.mu.Lock()
		a.caller = c
		a.mu.Unlock()
	}
}

// noteAccessIDs replaces the ids the access log names for the request, for a
// route whose handler learns what it touched only from the request's filter.
func noteAccessIDs(ctx context.Context, ids []string) {
	if a := accessRecordFrom(ctx); a != nil {
		a.mu.Lock()
		a.ids = ids
		a.mu.Unlock()
	}
}

// noteUnlogged keeps the request out of the access log unless it fails, for the
// chat's automatic polls and read state: at one poll every five seconds they
// would fill the log with nothing but the fact that a room was left open.
func noteUnlogged(ctx context.Context) {
	if a := accessRecordFrom(ctx); a != nil {
		a.mu.Lock()
		a.unlogged = true
		a.mu.Unlock()
	}
}

// noteRoute names the module a route belongs to and the ids in its path. It runs
// before the module and permission checks, so a refused request keeps them.
func noteRoute(module string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if a := accessRecordFrom(r.Context()); a != nil {
				a.mu.Lock()
				a.entity, a.ids = module, uuidParams(r)
				a.mu.Unlock()
			}
			next.ServeHTTP(w, r)
		})
	}
}

// uuidParams are the path parameters of the request that are UUIDs.
func uuidParams(r *http.Request) []string {
	var ids []string
	if rc := chi.RouteContext(r.Context()); rc != nil {
		for _, v := range rc.URLParams.Values {
			if mustUUID(v) {
				ids = append(ids, v)
			}
		}
	}
	return ids
}

// routePattern is the matched route ("/api/v1/clients/{id}"), never the raw
// path: the path holds ids and, on an unknown route, whatever the caller typed.
func routePattern(r *http.Request) string {
	if rc := chi.RouteContext(r.Context()); rc != nil {
		if p := rc.RoutePattern(); p != "" {
			return p
		}
	}
	return "(unmatched)"
}

// accessEntry fills what every entry shares. A request without a caller is on
// the public channel.
func (s *Server) accessEntry(r *http.Request, c *Caller, status int, started time.Time) accesslog.Entry {
	e := accesslog.Entry{
		At: started, Channel: "public", Method: r.Method, Route: routePattern(r), Status: status,
		DurationMS: int(time.Since(started).Milliseconds()), RequestID: middleware.GetReqID(r.Context()),
	}
	if ip := s.clientIP(r); ip.IsValid() {
		e.ClientIP = ip.String()
	}
	if c != nil {
		e.TenantID, e.UserID, e.APIKeyID = c.TenantID, c.UserID, c.APIKeyID
		e.Role, e.Channel = c.roleKeys(), requestChannel(r, c)
	}
	return e
}

// logAccess records every request below it in the access log, whatever its
// outcome, including one that panics. Health probes and the telemetry relay are
// left out, like they are left out of the traces.
func (s *Server) logAccess(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.access == nil || !traced(r) {
			next.ServeHTTP(w, r)
			return
		}
		started := time.Now()
		rec := &accessRecord{}
		r = r.WithContext(context.WithValue(r.Context(), accessRecordKey, rec))
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		finished := false
		defer func() {
			status := http.StatusInternalServerError
			if finished {
				if status = ww.Status(); status == 0 {
					status = http.StatusOK
				}
			}
			rec.mu.Lock()
			caller, entity, ids, tools, unlogged := rec.caller, rec.entity, rec.ids, rec.tools, rec.unlogged
			rec.mu.Unlock()
			if finished && status == http.StatusOK && ww.BytesWritten() == 0 && errors.Is(r.Context().Err(), context.DeadlineExceeded) {
				status = http.StatusGatewayTimeout // nothing was written and the Timeout middleware answers 504
			}
			if !photoServed(r, status) && (!unlogged || status >= http.StatusBadRequest) {
				e := s.accessEntry(r, caller, status, started)
				e.Entity, e.EntityIDs = entity, ids
				s.access.Record(e)
			}
			for _, tool := range tools {
				s.access.Record(tool)
			}
		}()
		next.ServeHTTP(ww, r)
		finished = true
	})
}

// photoServed is a client photo the app fetched: an avatar in a list is one
// request per client, and opening the client's page is already in the log. A
// refused or failed fetch stays on record.
func photoServed(r *http.Request, status int) bool {
	return r.Method == http.MethodGet && routePattern(r) == clientPhotoRoute &&
		(status == http.StatusOK || status == http.StatusNotModified)
}

// toolUnavailable is findTool's refusal: the tool is not there for this caller.
// Name is set only when the tool exists, so the caller's own words never reach
// the access log.
type toolUnavailable struct {
	Status  int
	Name    string
	message string
}

func (e *toolUnavailable) Error() string { return e.message }

// toolStatus is the HTTP status that stands for how a tool call ended.
func toolStatus(err error) int {
	var refusal *actionError
	var unavailable *toolUnavailable
	switch {
	case err == nil:
		return http.StatusOK
	case errors.As(err, &refusal):
		return refusal.Status
	case errors.As(err, &unavailable):
		return unavailable.Status
	}
	return http.StatusBadRequest
}

// recordToolCall adds the entry of one tool call. The entry repeats the
// request's caller, route and address, and adds the tool and the UUIDs among its
// arguments.
func (s *Server) recordToolCall(r *http.Request, name, entity string, args map[string]any, err error, started time.Time) {
	if s.access == nil {
		return
	}
	e := s.accessEntry(r, claimsFrom(r.Context()), toolStatus(err), started)
	e.Tool, e.Entity, e.EntityIDs = name, entity, uuidArgs(args)
	// The call runs in the request's transaction, which holds a pool connection.
	// A full buffer makes Record write for itself and need a second connection, so
	// the entry waits for logAccess, which runs after the transaction.
	if rec := accessRecordFrom(r.Context()); rec != nil {
		rec.mu.Lock()
		rec.tools = append(rec.tools, e)
		rec.mu.Unlock()
		return
	}
	s.access.Record(e)
}

// uuidArgs are the arguments of a tool call that are UUIDs, or lists of them,
// in the order of the argument names.
func uuidArgs(args map[string]any) []string {
	keys := make([]string, 0, len(args))
	for k := range args {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var ids []string
	add := func(v any) {
		if s, ok := v.(string); ok && mustUUID(s) && len(ids) < maxAccessIDs {
			ids = append(ids, s)
		}
	}
	for _, k := range keys {
		if list, ok := args[k].([]any); ok {
			for _, v := range list {
				add(v)
			}
			continue
		}
		add(args[k])
	}
	return ids
}
