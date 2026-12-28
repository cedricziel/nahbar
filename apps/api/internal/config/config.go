package config

import (
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"matthias/api/internal/travel"
)

type Config struct {
	Port             string
	DatabaseURL      string
	OwnerDatabaseURL string
	JWTSecret        string
	CORSOrigins      string
	OSRMURL          string
	// RouteDetourFactor scales straight-line distance when routing is unavailable.
	RouteDetourFactor float64
	// TargetHoursFactor turns contractual weekly hours into monthly target hours.
	TargetHoursFactor float64
	UploadDir         string
	DemoMode          bool
	MigrateOnStart    bool
	TokenTTLHours     int

	// AppDBPassword, when set, becomes the password of the matthias_app role
	// whenever the migrate command runs; migration 001 only creates it with a
	// development default.
	AppDBPassword string
	// SeedDemo enables the demo tenants of the seed command, which carry the
	// well-known password demo1234. It must stay off in production.
	SeedDemo bool

	// RetentionLocationDays is the age in days after which check-in/out geotags
	// and trip coordinates are deleted; 0 disables the location purge.
	RetentionLocationDays int

	// APIKeyRateLimitPerMinute is the per-key request budget on /mcp; 0 disables it.
	APIKeyRateLimitPerMinute int
	// TelemetryRateLimitPerMinute is the per-address budget of relayed app
	// telemetry exports; 0 disables it.
	TelemetryRateLimitPerMinute int
	// LoginMaxFailures failed logins per client address and per email within
	// LoginWindowMinutes block further attempts with 429; 0 disables the limit.
	LoginMaxFailures   int
	LoginWindowMinutes int
	// ClientIPHeader names a header set by the trusted reverse proxy that carries
	// the client address, e.g. X-Real-IP. Empty means the TCP peer address is used.
	ClientIPHeader string

	// PublicBaseURL is the externally reachable origin without a trailing
	// slash. It is the OAuth issuer and the base of the MCP resource
	// identifier (PublicBaseURL + "/mcp"); request headers never take part.
	PublicBaseURL string

	DeliveryEmailAddress  string
	DeliveryEmailUser     string
	DeliveryEmailPassword string
	DeliveryEmailFrom     string
	DeliverySMSURL        string
	DeliverySMSToken      string
	DeliverySMSFrom       string
	// OAuthAllowedRoles lists the system role keys that may connect apps over
	// OAuth; a login needs one of them. OAUTH_ALLOWED_ROLES takes role keys or
	// the legacy names (office, teamlead, field, client). nil allows every
	// login; an empty, non-nil list allows none.
	OAuthAllowedRoles []string
	// OAuthRegisterRateLimitPerMinute caps dynamic client registrations per
	// client address (also the burst size); 0 disables the limit.
	OAuthRegisterRateLimitPerMinute int

	// The assistant answers through an OpenAI-compatible Chat Completions
	// endpoint when both the base URL and the model are set.
	AssistantLLMBaseURL string
	AssistantLLMAPIKey  string
	AssistantLLMModel   string

	// WebhookWorkerEnabled starts the worker that sends due webhook deliveries.
	WebhookWorkerEnabled bool
	// WebhookPollInterval is how often the worker looks for due deliveries.
	WebhookPollInterval time.Duration
	// WebhookDispatchTimeout bounds one round of the dispatcher that turns
	// changes into deliveries.
	WebhookDispatchTimeout time.Duration
	// WebhookAllowPrivateTargets lifts the https and address checks of webhook
	// targets. Tests and local development only.
	WebhookAllowPrivateTargets bool
	// ChatDisabled withholds the module "chat" from every tenant;
	// CHAT_ENABLED=false sets it.
	ChatDisabled bool

	// TestClock lets a request set the time the publication deadline is judged
	// at through the X-Test-Now header. End-to-end tests only.
	TestClock bool

	// BackupStatusFile is the status.json the backup service writes;
	// /readyz?check=backup reads it. Empty disables that check.
	BackupStatusFile string
	// BackupMaxAge is the age of the last successful backup after which
	// /readyz?check=backup answers 503.
	BackupMaxAge time.Duration
}

func Load() Config {
	return Config{
		Port:              env("PORT", "8080"),
		DatabaseURL:       env("DATABASE_URL", "postgres://matthias_app:matthias_app_dev@localhost:55432/matthias?sslmode=disable"),
		OwnerDatabaseURL:  env("MIGRATE_DATABASE_URL", "postgres://matthias@localhost:55432/matthias?sslmode=disable"),
		JWTSecret:         env("JWT_SECRET", "dev-only-change-me-please-32-bytes-min"),
		CORSOrigins:       env("CORS_ORIGINS", "http://localhost:3000,http://localhost:8081,http://localhost:5173"),
		OSRMURL:           env("OSRM_URL", ""),
		RouteDetourFactor: envFloat("ROUTE_DETOUR_FACTOR", travel.DefaultDetourFactor),
		TargetHoursFactor: envFloat("TARGET_HOURS_FACTOR", 4.33),
		UploadDir:         env("UPLOAD_DIR", "./data/uploads"),
		DemoMode:          envBool("DEMO_MODE", true),
		MigrateOnStart:    envBool("MIGRATE_ON_START", false),
		TokenTTLHours:     envInt("TOKEN_TTL_HOURS", 24),
		AppDBPassword:     os.Getenv("APP_DB_PASSWORD"),
		SeedDemo:          envBool("SEED_DEMO", false),

		RetentionLocationDays: envInt("RETENTION_LOCATION_DAYS", 90),

		APIKeyRateLimitPerMinute:    envInt("API_KEY_RATE_LIMIT_PER_MINUTE", 60),
		TelemetryRateLimitPerMinute: envInt("TELEMETRY_RATE_LIMIT_PER_MINUTE", 120),
		ClientIPHeader:              env("CLIENT_IP_HEADER", ""),
		LoginMaxFailures:            envInt("LOGIN_MAX_FAILURES", 10),
		LoginWindowMinutes:          envInt("LOGIN_WINDOW_MINUTES", 15),

		PublicBaseURL:     strings.TrimRight(env("PUBLIC_BASE_URL", "http://localhost:"+env("PORT", "8080")), "/"),
		OAuthAllowedRoles: oauthRoles(os.Getenv("OAUTH_ALLOWED_ROLES")),

		DeliveryEmailAddress:  os.Getenv("DELIVERY_EMAIL_ADDRESS"),
		DeliveryEmailUser:     os.Getenv("DELIVERY_EMAIL_USER"),
		DeliveryEmailPassword: os.Getenv("DELIVERY_EMAIL_PASSWORD"),
		DeliveryEmailFrom:     os.Getenv("DELIVERY_EMAIL_FROM"),
		DeliverySMSURL:        os.Getenv("DELIVERY_SMS_URL"),
		DeliverySMSToken:      os.Getenv("DELIVERY_SMS_TOKEN"),
		DeliverySMSFrom:       os.Getenv("DELIVERY_SMS_FROM"),

		OAuthRegisterRateLimitPerMinute: envInt("OAUTH_REGISTER_RATE_LIMIT_PER_MINUTE", 10),

		AssistantLLMBaseURL: env("ASSISTANT_LLM_BASE_URL", ""),
		AssistantLLMAPIKey:  env("ASSISTANT_LLM_API_KEY", ""),
		AssistantLLMModel:   env("ASSISTANT_LLM_MODEL", ""),

		WebhookWorkerEnabled:       envBool("WEBHOOK_WORKER_ENABLED", true),
		WebhookPollInterval:        envDuration("WEBHOOK_POLL_INTERVAL", 5*time.Second),
		WebhookDispatchTimeout:     envDuration("WEBHOOK_DISPATCH_TIMEOUT", 30*time.Second),
		WebhookAllowPrivateTargets: envBool("WEBHOOK_ALLOW_PRIVATE_TARGETS", false),
		TestClock:                  envBool("TEST_CLOCK", false),
		ChatDisabled:               !envBool("CHAT_ENABLED", true),

		BackupStatusFile: env("BACKUP_STATUS_FILE", ""),
		BackupMaxAge:     envDuration("BACKUP_MAX_AGE", 26*time.Hour),
	}
}

// roleKeys maps the names OAUTH_ALLOWED_ROLES accepts, the system role keys
// and the legacy role names, onto system role keys.
var roleKeys = map[string]string{
	"buero": "buero", "pdl": "pdl", "teamleitung": "teamleitung", "betreuungskraft": "betreuungskraft", "kunde": "kunde",
	"office": "buero", "teamlead": "teamleitung", "field": "betreuungskraft", "client": "kunde",
}

// oauthRoles parses OAUTH_ALLOWED_ROLES. Unset or blank means every role.
// Anything else is a whitelist, and an unknown name never widens it: a typo
// leaves fewer roles allowed, not more.
func oauthRoles(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	roles := []string{}
	for _, part := range strings.Split(raw, ",") {
		role := strings.ToLower(strings.TrimSpace(part))
		switch {
		case role == "":
		case roleKeys[role] != "":
			roles = append(roles, roleKeys[role])
		default:
			slog.Warn("OAUTH_ALLOWED_ROLES: ignoring unknown role", "role", role)
		}
	}
	return roles
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envBool(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}

func envInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return i
}

func envFloat(key string, def float64) float64 {
	v, err := strconv.ParseFloat(os.Getenv(key), 64)
	if err != nil {
		return def
	}
	return v
}

// envDuration reads a positive Go duration such as "5s"; anything else gives def.
func envDuration(key string, def time.Duration) time.Duration {
	d, err := time.ParseDuration(os.Getenv(key))
	if err != nil || d <= 0 {
		return def
	}
	return d
}
