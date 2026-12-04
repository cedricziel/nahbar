package main

import (
	"context"
	"log/slog"
	"os"

	"matthias/api/internal/config"
	"matthias/api/internal/db"
	"matthias/api/internal/seed"
)

func main() {
	cfg := config.Load()
	if !cfg.SeedDemo {
		slog.Info("demo seeding is off; set SEED_DEMO=true to create the demo tenants")
		return
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, cfg.OwnerDatabaseURL)
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	seeded, err := seed.Run(ctx, pool)
	if err != nil {
		slog.Error("seed failed", "error", err)
		os.Exit(1)
	}
	if !seeded {
		slog.Info("demo data already present, nothing to do")
		return
	}
	slog.Info("demo data seeded", "tenants", 3, "clients", 120, "employees", 36)
}
