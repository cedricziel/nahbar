package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port             string
	DatabaseURL      string
	OwnerDatabaseURL string
	JWTSecret        string
	CORSOrigins      string
	OSRMURL          string
	UploadDir        string
	DemoMode         bool
	MigrateOnStart   bool
	TokenTTLHours    int
}

func Load() Config {
	return Config{
		Port:             env("PORT", "8080"),
		DatabaseURL:      env("DATABASE_URL", "postgres://matthias_app:matthias_app_dev@localhost:55432/matthias?sslmode=disable"),
		OwnerDatabaseURL: env("MIGRATE_DATABASE_URL", "postgres://matthias@localhost:55432/matthias?sslmode=disable"),
		JWTSecret:        env("JWT_SECRET", "dev-only-change-me-please-32-bytes-min"),
		CORSOrigins:      env("CORS_ORIGINS", "http://localhost:3000,http://localhost:8081,http://localhost:5173"),
		OSRMURL:          env("OSRM_URL", ""),
		UploadDir:        env("UPLOAD_DIR", "./data/uploads"),
		DemoMode:         envBool("DEMO_MODE", true),
		MigrateOnStart:   envBool("MIGRATE_ON_START", false),
		TokenTTLHours:    envInt("TOKEN_TTL_HOURS", 24),
	}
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
