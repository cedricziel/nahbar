package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"go.opentelemetry.io/otel/trace"

	"matthias/api/internal/accessdelivery"
	"matthias/api/internal/accesslog"
	"matthias/api/internal/auth"
	"matthias/api/internal/config"
	"matthias/api/internal/db"
	"matthias/api/internal/llm"
	"matthias/api/internal/ratelimit"
	"matthias/api/internal/telemetry"
)

type Querier interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type ctxKey string

const (
	claimsKey       ctxKey = "claims"
	txKey           ctxKey = "tx"
	commitTenantKey ctxKey = "commit-tenant"
)

type Server struct {
	delivery       accessdelivery.Sender
	passwordResets *passwordResetRequests
	cfg            config.Config
	db             *pgxpool.Pool
	limiter        *ratelimit.Limiter
	// loginFailures counts failed logins per client address and per email.
	loginFailures *ratelimit.FailureLimiter
	llm           *llm.Client // nil unless the assistant LLM mode is configured
	// telemetryLimiter caps relayed app exports per client address.
	telemetryLimiter *ratelimit.Limiter
	telemetryRelay   http.Handler
	// registerLimiter caps OAuth client registrations per client address.
	registerLimiter *ratelimit.Limiter
	// registerAllLimiter caps registrations from every address together.
	registerAllLimiter *ratelimit.Limiter
	// ticketKey signs OAuth consent tickets; see ticketKeyFor.
	ticketKey []byte
	// routes records each authenticated route with its module and permission.
	routes []routeSpec
	// access buffers the access log's entries; nil without a database.
	access *accesslog.Writer
}

func New(cfg config.Config, pool *pgxpool.Pool) *Server {
	s := &Server{
		passwordResets: newPasswordResetRequests(),
		cfg:            cfg, db: pool, limiter: ratelimit.New(cfg.APIKeyRateLimitPerMinute, nil),
		loginFailures:    ratelimit.NewFailureLimiter(cfg.LoginMaxFailures, time.Duration(cfg.LoginWindowMinutes)*time.Minute, nil),
		telemetryLimiter: ratelimit.New(cfg.TelemetryRateLimitPerMinute, nil),
		telemetryRelay:   telemetry.NewRelayFromEnv(),
		registerLimiter:  ratelimit.New(cfg.OAuthRegisterRateLimitPerMinute, nil),
		// Ten addresses' worth: spread-out floods hit the global cap, a busy
		// office behind one address does not.
		registerAllLimiter: ratelimit.New(cfg.OAuthRegisterRateLimitPerMinute*10, nil),
		ticketKey:          ticketKeyFor(cfg.JWTSecret),
		delivery: accessdelivery.MultiSender{
			Email: accessdelivery.SMTPConfig{
				Address: cfg.DeliveryEmailAddress, User: cfg.DeliveryEmailUser,
				Password: cfg.DeliveryEmailPassword, From: cfg.DeliveryEmailFrom,
			},
			SMS: accessdelivery.HTTPConfig{
				Endpoint: cfg.DeliverySMSURL, Token: cfg.DeliverySMSToken, From: cfg.DeliverySMSFrom,
			},
			Client: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			}},
		},
	}
	if cfg.AssistantLLMBaseURL != "" && cfg.AssistantLLMModel != "" {
		s.llm = llm.New(cfg.AssistantLLMBaseURL, cfg.AssistantLLMAPIKey, cfg.AssistantLLMModel)
	}
	if pool != nil {
		s.access = accesslog.New(accesslog.PoolSink(pool), accesslog.Options{})
	}
	return s
}

// Close flushes the access log and drains password reset requests after HTTP stops.
func (s *Server) Close(ctx context.Context) error {
	var err error
	if s.access != nil {
		err = s.access.Close(ctx)
	}
	if s.passwordResets == nil {
		return err
	}
	done := make(chan struct{})
	go func() {
		s.passwordResets.jobs.Wait()
		close(done)
	}()
	select {
	case <-done:
		return err
	case <-ctx.Done():
		return errors.Join(err, ctx.Err())
	}
}

// accessLog receives one line per request.
var accessLog = log.New(os.Stdout, "", log.LstdFlags)

// withoutQueryInLog hides the query string from the request logger, which
// prints RequestURI: search terms such as ?query=<client name> are personal
// data and must not end up in the logs. No handler reads RequestURI.
func withoutQueryInLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r2 := *r
		r2.RequestURI = r.URL.Path
		next.ServeHTTP(w, &r2)
	})
}

// traced leaves out health probes and the relay of the app's own telemetry.
func traced(r *http.Request) bool {
	return r.URL.Path != "/healthz" && r.URL.Path != "/readyz" && !strings.HasPrefix(r.URL.Path, "/api/v1/telemetry/")
}

// withRouteName names the span and labels the metrics after the route pattern
// (/api/v1/clients/{id}), never the raw path with its ids.
func withRouteName(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		pattern := chi.RouteContext(r.Context()).RoutePattern()
		if pattern == "" {
			return
		}
		route := semconv.HTTPRoute(pattern)
		span := trace.SpanFromContext(r.Context())
		span.SetName(r.Method + " " + pattern)
		span.SetAttributes(route)
		if labeler, ok := otelhttp.LabelerFromContext(r.Context()); ok {
			labeler.Add(route)
		}
	})
}

// Handler serves the API. Every request except the telemetry relay gets a
// server span and HTTP metrics, named after the matched chi route.
func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()
	r.Use(otelhttp.NewMiddleware("http.server",
		otelhttp.WithFilter(traced),
		// Overrides the recorded query string: search terms are client names.
		otelhttp.WithSpanOptions(trace.WithAttributes(semconv.URLQuery(""))),
	))
	r.Use(withRouteName)
	r.Use(plainRequestID)
	r.Use(middleware.RequestID)
	r.Use(s.clientAddr)
	r.Use(withoutQueryInLog)
	r.Use(middleware.RequestLogger(&middleware.DefaultLogFormatter{Logger: accessLog, NoColor: true}))
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	origins := strings.Split(s.cfg.CORSOrigins, ",")
	if len(origins) == 1 && strings.TrimSpace(origins[0]) == "*" {
		origins = []string{"*"}
	}
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   origins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "Idempotency-Key", "traceparent", "tracestate"},
		ExposedHeaders:   []string{"Content-Disposition", "Retry-After", "X-Unsigned-Statements"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "commit": Commit})
	})
	r.Get("/readyz", s.readyz)
	s.routes = nil
	s.mcpRoutes(moduleRouter{s: s, r: r.With(s.logAccess, s.authenticateAny, s.tenantTx), module: "assistent"})
	// The OAuth endpoints take a password and tokens as form fields; the access
	// log keeps the route and the status, none of the form.
	oauth := r.With(s.logAccess)
	oauth.Post("/oauth/register", s.registerClient)
	oauth.Get("/oauth/authorize", s.authorizeGet)
	oauth.Post("/oauth/authorize", s.authorizeSubmit)
	oauth.Post("/oauth/token", s.token)
	oauth.Post("/oauth/revoke", s.revoke)
	r.Get("/.well-known/oauth-protected-resource", s.protectedResourceMetadata)
	r.Get("/.well-known/oauth-protected-resource/mcp", s.protectedResourceMetadata)
	// Clients derive the path-suffixed name from the MCP URL (RFC 8414). There
	// is no openid-configuration: Nahbar is an OAuth server, not an OpenID provider.
	r.Get("/.well-known/oauth-authorization-server", s.authorizationServerMetadata)
	r.Get("/.well-known/oauth-authorization-server/mcp", s.authorizationServerMetadata)

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(s.logAccess)
		r.Post("/auth/login", s.login)
		r.Post("/auth/forgot-password", s.forgotPassword)
		r.Post("/auth/set-password", s.setPassword)
		// Unauthenticated so the app can report errors before sign-in.
		r.With(s.limitTelemetry).Post("/telemetry/v1/{signal}", s.telemetryRelay.ServeHTTP)

		r.Group(func(r chi.Router) {
			r.Use(s.authenticate)
			r.Use(s.tenantTx)
			s.mountModules(r, "/api/v1")
		})
	})
	return r
}

// withTenantTx runs fn in a transaction in the name of actor, for flows that
// resolve the tenant themselves instead of through tenantTx.
func (s *Server) withTenantTx(ctx context.Context, actor db.Actor, fn func(tx pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := db.WithActor(ctx, tx, actor); err != nil {
			return err
		}
		return fn(tx)
	})
}

func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("check") == "backup" {
		s.backupReady(w)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.db.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "database unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready", "commit": Commit})
}

func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			fail(w, http.StatusUnauthorized, "missing bearer token")
			return
		}
		claims, err := auth.ParseToken(s.cfg.JWTSecret, strings.TrimSpace(strings.TrimPrefix(header, "Bearer ")))
		if err != nil {
			fail(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}
		ctx := context.WithValue(r.Context(), claimsKey, &Caller{Claims: *claims})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) tenantTx(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := claimsFrom(r.Context())
		if claims == nil {
			fail(w, http.StatusUnauthorized, "missing claims")
			return
		}
		tx, err := s.db.Begin(r.Context())
		if err != nil {
			fail(w, http.StatusInternalServerError, "could not start transaction")
			return
		}
		defer func() { _ = tx.Rollback(context.Background()) }()
		// A JWT must have been issued for the user's current token version;
		// blocking a login or changing its role or password bumps it. API-key
		// and OAuth claims were checked by their lookups and carry no issuer.
		// The same statement loads the login's roles, grants and the tenant's
		// modules, so a change applies with the next request. The settings tell
		// the change history who acted and through which channel.
		var access sessionAccess
		if err := db.WithActor(r.Context(), tx, db.Actor{
			TenantID: claims.TenantID, Channel: requestChannel(r, claims), UserID: claims.UserID,
			APIKeyID: claims.APIKeyID, RequestID: middleware.GetReqID(r.Context()),
		}); err != nil {
			fail(w, http.StatusInternalServerError, "could not start transaction")
			return
		}
		if err := tx.QueryRow(r.Context(), `
			SELECT `+sessionAccessColumns+` FROM session_access($1::uuid, $2::uuid) a`,
			claims.UserID, claims.TenantID).
			Scan(access.scanTargets()...); err != nil ||
			(claims.Issuer == auth.Issuer && access.TokenVersion != claims.TokenVersion) {
			fail(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}
		caller := s.callerFor(claims.Claims, access)
		if !deviceSessionValid(r.Context(), tx, caller) {
			fail(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}
		noteCaller(r.Context(), caller)
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		defer abortOnAuditFailure(ww)
		ctx := context.WithValue(context.WithValue(r.Context(), txKey, tx), claimsKey, caller)
		committed := false
		commit := func(ctx context.Context) error {
			err := tx.Commit(ctx)
			committed = err == nil
			return err
		}
		ctx = context.WithValue(ctx, commitTenantKey, commit)
		next.ServeHTTP(ww, r.WithContext(ctx))
		if committed {
			return
		}
		// An error answer leaves no trace: the user was told it failed, so neither
		// its changes nor their history entries may exist. A handler that must keep
		// something despite an error writes it in a transaction of its own.
		if ww.Status() >= http.StatusBadRequest {
			return
		}
		// A handler that ran out of time answered nothing and the client gets a
		// 504, so what it did so far must not stay either.
		if ww.Status() == 0 && errors.Is(r.Context().Err(), context.DeadlineExceeded) {
			return
		}
		if err := commit(context.Background()); err != nil {
			slog.Error("commit failed", "error", err)
		}
	})
}

// requestChannel names how a request reached the API for the change history:
// an API key, the MCP endpoint, a confirmed assistant action or the app.
func requestChannel(r *http.Request, claims *Caller) string {
	switch {
	case claims.APIKeyID != "":
		return "api"
	case r.URL.Path == "/mcp":
		return "mcp"
	case r.URL.Path == "/api/v1/assistant/confirm":
		return "assistant"
	}
	return "app"
}

// auditFailure is what Server.audit panics with when it cannot write its
// entry. The failed statement has already aborted the request transaction, so
// the request cannot succeed; tenantTx turns the panic into a 500 and the
// deferred rollback drops everything the request did.
type auditFailure struct{ err error }

func abortOnAuditFailure(w middleware.WrapResponseWriter) {
	rec := recover()
	if rec == nil {
		return
	}
	failure, ok := rec.(auditFailure)
	if !ok {
		panic(rec)
	}
	slog.Error("audit entry not written, request rolled back", "error", failure.err)
	if w.Status() == 0 {
		fail(w, http.StatusInternalServerError, "could not record the change")
	}
}

func (s *Server) q(r *http.Request) Querier {
	if tx, ok := r.Context().Value(txKey).(pgx.Tx); ok {
		return tx
	}
	return s.db
}

// claimsFrom is the caller of the request; after tenantTx it carries the
// caller's roles, grants and modules.
func claimsFrom(ctx context.Context) *Caller {
	c, _ := ctx.Value(claimsKey).(*Caller)
	return c
}

func decode(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 4<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func failRateLimited(w http.ResponseWriter, retry time.Duration, message string) {
	w.Header().Set("Retry-After", retryAfterSeconds(retry))
	failWith(w, http.StatusTooManyRequests, message, userMessages[message])
}

// fail answers an error with message in English for logs and developers and,
// when userMessages has one, the German text and reason the app shows.
func fail(w http.ResponseWriter, status int, message string) {
	failWith(w, status, message, userMessages[message])
}

func failWith(w http.ResponseWriter, status int, message string, user userMessage) {
	body := map[string]string{"error": message}
	if user.text != "" {
		body["message"] = user.text
	}
	if user.reason != "" {
		body["reason"] = user.reason
	}
	writeJSON(w, status, body)
}

func mustUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
			continue
		}
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func (s *Server) limitTelemetry(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ok, retry := s.telemetryLimiter.Allow(s.clientIP(r).String()); !ok {
			failRateLimited(w, retry, "rate limit exceeded")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// requestIDPattern is what a client may send as X-Request-Id. The id lands in
// the access log and in every history row of the request, so it stays short and
// plain.
var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// plainRequestID drops an X-Request-Id of the wrong shape, so the RequestID
// middleware that follows makes up its own.
func plainRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !requestIDPattern.MatchString(r.Header.Get(middleware.RequestIDHeader)) {
			r.Header.Del(middleware.RequestIDHeader)
		}
		next.ServeHTTP(w, r)
	})
}
