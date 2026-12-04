package main

import (
	"context"
	"log/slog"
	"os"

	"matthias/api/internal/config"
	"matthias/api/internal/db"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()
	pool, err := db.Open(ctx, cfg.OwnerDatabaseURL)
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		slog.Error("migration failed", "error", err)
		os.Exit(1)
	}
	if cfg.AppDBPassword != "" {
		if err := db.SetRolePassword(ctx, pool, "matthias_app", cfg.AppDBPassword); err != nil {
			slog.Error("could not set the app role password", "error", err)
			os.Exit(1)
		}
		slog.Info("app role password set from APP_DB_PASSWORD")
	}
	slog.Info("migrations applied")
}
