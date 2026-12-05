package api

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"slices"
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

	"matthias/api/internal/auth"
	"matthias/api/internal/config"
	"matthias/api/internal/erasure"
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
	claimsKey ctxKey = "claims"
	txKey     ctxKey = "tx"
)

type Server struct {
	cfg     config.Config
	db      *pgxpool.Pool
	limiter *ratelimit.Limiter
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
}

func New(cfg config.Config, pool *pgxpool.Pool) *Server {
	s := &Server{
		cfg: cfg, db: pool, limiter: ratelimit.New(cfg.APIKeyRateLimitPerMinute, nil),
		loginFailures:    ratelimit.NewFailureLimiter(cfg.LoginMaxFailures, time.Duration(cfg.LoginWindowMinutes)*time.Minute, nil),
		telemetryLimiter: ratelimit.New(cfg.TelemetryRateLimitPerMinute, nil),
		telemetryRelay:   telemetry.NewRelayFromEnv(),
		registerLimiter:  ratelimit.New(cfg.OAuthRegisterRateLimitPerMinute, nil),
		// Ten addresses' worth: spread-out floods hit the global cap, a busy
		// office behind one address does not.
		registerAllLimiter: ratelimit.New(cfg.OAuthRegisterRateLimitPerMinute*10, nil),
		ticketKey:          ticketKeyFor(cfg.JWTSecret),
	}
	if cfg.AssistantLLMBaseURL != "" && cfg.AssistantLLMModel != "" {
		s.llm = llm.New(cfg.AssistantLLMBaseURL, cfg.AssistantLLMAPIKey, cfg.AssistantLLMModel)
	}
	return s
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
		ExposedHeaders:   []string{"Content-Disposition"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/readyz", s.readyz)
	r.With(s.authenticateAny, s.tenantTx).Post("/mcp", s.mcp)
	r.Post("/oauth/register", s.registerClient)
	r.Get("/oauth/authorize", s.authorizeGet)
	r.Post("/oauth/authorize", s.authorizeSubmit)
	r.Post("/oauth/token", s.token)
	r.Post("/oauth/revoke", s.revoke)
	r.Get("/.well-known/oauth-protected-resource", s.protectedResourceMetadata)
	r.Get("/.well-known/oauth-protected-resource/mcp", s.protectedResourceMetadata)
	// Clients derive the path-suffixed name from the MCP URL (RFC 8414). There
	// is no openid-configuration: Nahbar is an OAuth server, not an OpenID provider.
	r.Get("/.well-known/oauth-authorization-server", s.authorizationServerMetadata)
	r.Get("/.well-known/oauth-authorization-server/mcp", s.authorizationServerMetadata)

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/login", s.login)
		r.Post("/auth/set-password", s.setPassword)
		// Unauthenticated so the app can report errors before sign-in.
		r.With(s.limitTelemetry).Post("/telemetry/v1/{signal}", s.telemetryRelay.ServeHTTP)

		r.Group(func(r chi.Router) {
			r.Use(s.authenticate)
			r.Use(s.tenantTx)

			r.Get("/me", s.me)
			r.Post("/auth/password", s.changePassword)
			r.Get("/assistant/capabilities", s.assistantCapabilities)
			r.Post("/assistant/chat", s.assistantChat)
			r.Post("/assistant/confirm", s.assistantConfirm)

			r.Group(func(r chi.Router) {
				r.Use(s.requireRoles("office", "pdl"))
				r.Get("/users", s.listUsers)
				r.Post("/users", s.createUser)
				r.Post("/users/{id}/block", s.blockUser)
				r.Post("/users/{id}/unblock", s.unblockUser)
				r.Put("/users/{id}/role", s.changeUserRole)
				r.Post("/users/{id}/password-reset", s.resetUserPassword)
			})

			r.Group(func(r chi.Router) {
				r.Use(s.requireRoles("office", "pdl"))
				r.Get("/changes", s.listChanges)
				r.Get("/history/{entity}/{id}", s.entityHistory)
				r.Get("/history/{entity}/{id}/{version}", s.entityVersion)
			})

			r.With(s.requireRoles("office", "pdl")).Get("/api-keys", s.listAPIKeys)
			r.With(s.requireRoles("office", "pdl")).Post("/api-keys", s.createAPIKey)
			r.With(s.requireRoles("office", "pdl")).Delete("/api-keys/{id}", s.deleteAPIKey)

			r.Get("/oauth/grants", s.listOAuthGrants)
			r.Delete("/oauth/grants/{id}", s.deleteOAuthGrant)

			r.With(s.requireRoles("office", "pdl", "teamlead", "field")).Get("/dashboard", s.dashboard)

			r.Get("/clients", s.listClients)
			r.With(s.requireRoles("office", "pdl")).Post("/clients", s.createClient)
			r.Get("/clients/{id}", s.getClient)
			r.With(s.requireRoles("office", "pdl")).Put("/clients/{id}", s.updateClient)
			r.With(s.requireRoles("office", "pdl", "client")).Get("/clients/{id}/proof.pdf", s.clientProofPDF)
			r.With(s.requireRoles("office", "pdl", "teamlead", "client")).Get("/clients/{id}/budget-account", s.getBudgetAccount)
			r.With(s.requireRoles("office", "pdl")).Get("/clients/{id}/contract-end", s.contractEndPreview)
			r.With(s.requireRoles("office", "pdl")).Get("/clients/{id}/documents", s.listClientDocuments)
			r.With(s.requireRoles("office", "pdl")).Post("/clients/{id}/documents", s.uploadClientDocument)
			r.With(s.requireRoles("office", "pdl")).Get("/clients/{id}/documents/{documentId}", s.downloadClientDocument)
			r.With(s.requireRoles("office", "pdl")).Get("/clients/{id}/export", s.exportPersonalData(erasure.Client))
			r.With(s.requireRoles("office", "pdl")).Get("/clients/{id}/erasure", s.erasurePreview(erasure.Client))
			r.With(s.requireRoles("office", "pdl")).Post("/clients/{id}/erasure", s.erase(erasure.Client))

			r.Group(func(r chi.Router) {
				r.Use(s.requireRoles("office"))
				r.Get("/webhooks", s.listWebhooks)
				r.Post("/webhooks", s.createWebhook)
				r.Get("/webhooks/event-types", s.webhookEventTypes)
				r.Get("/webhooks/{id}", s.getWebhook)
				r.Patch("/webhooks/{id}", s.updateWebhook)
				r.Delete("/webhooks/{id}", s.deleteWebhook)
				r.Post("/webhooks/{id}/rotate-secret", s.rotateWebhookSecret)
				r.Post("/webhooks/{id}/test", s.testWebhook)
				r.Get("/webhooks/{id}/deliveries", s.listWebhookDeliveries)
				r.Post("/webhooks/{id}/deliveries/{deliveryId}/retry", s.retryWebhookDelivery)
			})

			r.Get("/employees", s.listEmployees)
			r.With(s.requireRoles("office", "pdl")).Post("/employees", s.createEmployee)
			r.Get("/employees/{id}", s.getEmployee)
			r.With(s.requireRoles("office", "pdl")).Put("/employees/{id}", s.updateEmployee)
			r.With(s.requireRoles("office", "pdl")).Get("/employees/{id}/export", s.exportPersonalData(erasure.Employee))
			r.With(s.requireRoles("office", "pdl")).Get("/employees/{id}/erasure", s.erasurePreview(erasure.Employee))
			r.With(s.requireRoles("office", "pdl")).Post("/employees/{id}/erasure", s.erase(erasure.Employee))

			r.Get("/service-types", s.listServiceTypes)
			r.With(s.requireRoles("office", "pdl")).Post("/service-types", s.createServiceType)
			r.With(s.requireRoles("office", "pdl")).Put("/service-types/{id}", s.updateServiceType)
			r.With(s.requireRoles("office", "pdl")).Delete("/service-types/{id}", s.deleteServiceType)
			r.Get("/payers", s.listPayers)
			r.With(s.requireRoles("office", "pdl")).Post("/payers", s.createPayer)
			r.With(s.requireRoles("office", "pdl")).Put("/payers/{id}", s.updatePayer)
			r.With(s.requireRoles("office", "pdl")).Delete("/payers/{id}", s.deletePayer)
			r.Get("/tenant", s.getTenant)
			r.With(s.requireRoles("office")).Put("/tenant", s.updateTenant)
			r.With(s.requireRoles("office")).Put("/tenant/retention", s.updateRetention)

			r.With(s.requireRoles("office", "pdl", "teamlead")).Get("/schedule", s.schedule)
			r.With(s.requireRoles("office", "pdl", "teamlead")).Get("/assignments", s.listAssignments)
			r.With(s.requireRoles("office", "pdl", "teamlead")).Post("/assignments", s.createAssignment)
			r.With(s.requireRoles("office", "pdl", "teamlead")).Put("/assignments/{id}", s.updateAssignment)
			r.With(s.requireRoles("office", "pdl", "teamlead")).Delete("/assignments/{id}", s.deleteAssignment)
			r.With(s.requireRoles("office", "pdl", "teamlead")).Post("/assignments/{id}/split", s.splitAssignment)

			r.With(s.requireRoles("office", "pdl", "teamlead")).Post("/schedule/publish", s.publishSchedule)

			r.With(s.requireRoles("office", "pdl", "teamlead")).Get("/utilization", s.utilization)
			r.With(s.requireRoles("office", "pdl", "teamlead")).Get("/utilization/{id}", s.utilizationDrilldown)

			r.Get("/holidays", s.listHolidays)

			r.Get("/absences", s.listAbsences)
			r.Post("/absences", s.createAbsence)
			r.Get("/absences/balance", s.absenceBalance)
			r.Get("/absences/{id}/affected-visits", s.absenceAffectedVisits)
			r.Post("/absences/{id}/cancel", s.cancelAbsence)
			r.With(s.requireRoles("office", "pdl", "teamlead")).Post("/absences/{id}/approve", s.approveAbsence)
			r.With(s.requireRoles("office", "pdl", "teamlead")).Post("/absences/{id}/reject", s.rejectAbsence)

			r.With(s.requireRoles("office", "pdl", "client")).Get("/invoices", s.listInvoices)
			r.With(s.requireRoles("office", "pdl")).Post("/invoices/generate", s.generateInvoice)
			r.With(s.requireRoles("office", "pdl")).Get("/invoices/billable", s.billablePreview)
			r.With(s.requireRoles("office", "pdl")).Get("/invoices/export", s.exportInvoices)
			r.With(s.requireRoles("office", "pdl")).Get("/invoices/export/settings", s.getDATEVSettings)
			r.With(s.requireRoles("office")).Put("/invoices/export/settings", s.updateDATEVSettings)
			r.With(s.requireRoles("office", "pdl", "client")).Get("/invoices/{id}", s.getInvoice)
			r.With(s.requireRoles("office", "pdl", "client")).Get("/invoices/{id}/pdf", s.invoicePDF)
			r.With(s.requireRoles("office", "pdl", "client")).Get("/invoices/{id}/proof.pdf", s.invoiceProofPDF)
			r.With(s.requireRoles("office", "pdl")).Post("/invoices/{id}/issue", s.issueInvoice)
			r.With(s.requireRoles("office", "pdl")).Post("/invoices/{id}/pay", s.payInvoice)
			r.With(s.requireRoles("office", "pdl")).Post("/invoices/{id}/cancel", s.cancelInvoice)

			r.With(s.requireRoles("office", "pdl")).Get("/dunning", s.listDunning)
			r.With(s.requireRoles("office")).Put("/dunning/fees", s.updateDunningFees)
			r.With(s.requireRoles("office", "pdl")).Get("/invoices/{id}/dunning", s.listInvoiceDunning)
			r.With(s.requireRoles("office", "pdl")).Post("/invoices/{id}/dunning", s.escalateDunning)
			r.With(s.requireRoles("office", "pdl")).Get("/invoices/{id}/dunning/{level}/pdf", s.dunningLetterPDF)

			r.Get("/visits", s.listVisits)
			r.Get("/visits/{id}", s.getVisit)
			r.With(s.requireRoles("office", "pdl", "teamlead")).Post("/visits/{id}/substitute", s.substituteVisit)
			r.With(s.requireRoles("office", "pdl", "teamlead")).Put("/visits/{id}/reschedule", s.rescheduleVisit)
			r.Post("/visits/{id}/checkin", s.idempotent(s.checkIn))
			r.Post("/visits/{id}/checkout", s.idempotent(s.checkOut))
			r.Group(func(r chi.Router) {
				r.Use(s.requireRoles("office", "pdl", "teamlead", "field"))
				r.Get("/visits/{id}/attachments", s.listAttachments)
				r.Post("/visits/{id}/attachments", s.idempotent(s.uploadAttachment))
				r.Get("/visits/{id}/attachments/{attachmentId}", s.downloadAttachment)
			})

			r.With(s.requireRoles("office", "pdl")).Get("/budget-rates", s.listBudgetRates)
			r.With(s.requireRoles("office", "pdl")).Post("/budget-rates", s.setBudgetRate)

			r.Get("/mileage-rates", s.listMileageRates)
			r.With(s.requireRoles("office", "pdl")).Post("/mileage-rates", s.setMileageRate)

			r.Get("/trips", s.listTrips)
			r.With(s.requireRoles("office", "pdl", "teamlead")).Post("/trips/{id}/correct", s.correctTrip)
			r.With(s.requireRoles("office", "pdl", "teamlead")).Post("/trips/{id}/discard", s.discardTrip)
			r.Get("/trips/{id}/corrections", s.tripCorrections)
			r.Get("/travel-statements", s.listTravelStatements)
			r.With(s.requireRoles("office", "pdl")).Post("/travel-statements/generate", s.generateTravelStatement)
			r.Post("/travel-statements/{id}/submit", s.submitTravelStatement)
			r.With(s.requireRoles("office", "pdl", "teamlead")).Post("/travel-statements/{id}/approve", s.approveTravelStatement)
			r.With(s.requireRoles("office", "pdl", "teamlead")).Post("/travel-statements/{id}/reject", s.rejectTravelStatement)
			r.Get("/travel-statements/{id}/export.csv", s.exportTravelStatementCSV)
			r.Get("/travel-statements/{id}/export.pdf", s.exportTravelStatementPDF)
			r.With(s.requireRoles("office", "pdl")).Get("/travel-statements/export.csv", s.exportPayrollCSV)
		})
	})
	return r
}

func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.db.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "database unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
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
		ctx := context.WithValue(r.Context(), claimsKey, claims)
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
		// claims were checked by lookup_api_key and carry no issuer. The other
		// settings tell the change history who acted and through which channel.
		var version *int
		if err := tx.QueryRow(r.Context(), `
			SELECT set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true),
			       set_config('app.api_key_id', $3, true), set_config('app.channel', $4, true),
			       set_config('app.request_id', $5, true), session_token_version($2::uuid, $1::uuid)`,
			claims.TenantID, claims.UserID, claims.APIKeyID, requestChannel(r, claims), middleware.GetReqID(r.Context())).
			Scan(nil, nil, nil, nil, nil, &version); err != nil ||
			(claims.Issuer == auth.Issuer && (version == nil || *version != claims.TokenVersion)) {
			fail(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		defer abortOnAuditFailure(ww)
		ctx := context.WithValue(r.Context(), txKey, tx)
		next.ServeHTTP(ww, r.WithContext(ctx))
		// An error answer leaves no trace: the user was told it failed, so neither
		// its changes nor their history entries may exist. A handler that must keep
		// something despite an error writes it in a transaction of its own.
		if ww.Status() >= http.StatusBadRequest {
			return
		}
		if err := tx.Commit(context.Background()); err != nil {
			slog.Error("commit failed", "error", err)
		}
	})
}

// requestChannel names how a request reached the API for the change history:
// an API key, the MCP endpoint, a confirmed assistant action or the app.
func requestChannel(r *http.Request, claims *auth.Claims) string {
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

func (s *Server) requireRoles(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := claimsFrom(r.Context())
			if claims == nil || !slices.Contains(roles, claims.Role) {
				fail(w, http.StatusForbidden, "not allowed for this role")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// isBillingRole reports whether the role may see business-wide billing figures.
func isBillingRole(role string) bool { return role == "office" || role == "pdl" }

func (s *Server) q(r *http.Request) Querier {
	if tx, ok := r.Context().Value(txKey).(pgx.Tx); ok {
		return tx
	}
	return s.db
}

func claimsFrom(ctx context.Context) *auth.Claims {
	c, _ := ctx.Value(claimsKey).(*auth.Claims)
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

// withTenantTx runs fn in a transaction with the tenant context set, for
// flows that resolve the tenant themselves instead of through tenantTx.
func (s *Server) withTenantTx(ctx context.Context, tenantID string, fn func(tx pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenantID); err != nil {
			return err
		}
		return fn(tx)
	})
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
