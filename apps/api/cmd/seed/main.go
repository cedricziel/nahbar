package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"matthias/api/internal/config"
	"matthias/api/internal/db"
	"matthias/api/internal/seed"
	"matthias/api/internal/zone"
)

func main() {
	cleanupE2E := flag.Bool("cleanup-e2e", false, `delete the records the e2e suite created in the demo tenants (clients, employees and OAuth clients named "E2E …" with what belongs to them) and exit`)
	flag.Parse()
	if err := zone.Apply(); err != nil {
		slog.Error("invalid time zone", "error", err)
		os.Exit(1)
	}
	cfg := config.Load()
	if *cleanupE2E {
		os.Exit(runCleanupE2E(cfg.OwnerDatabaseURL))
	}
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

func runCleanupE2E(url string) int {
	ctx := context.Background()
	pool, err := db.Open(ctx, url)
	if err != nil {
		slog.Error("database connection failed", "error", err)
		return 1
	}
	defer pool.Close()
	deleted, err := seed.CleanupE2E(ctx, pool)
	if err != nil {
		slog.Error("e2e cleanup failed, nothing was deleted", "error", err)
		return 1
	}
	slog.Info("e2e records removed from the demo tenants", "rows", deleted)
	return 0
}
