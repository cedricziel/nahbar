// Command retention runs the location data retention once, for manual runs or
// an external scheduler. It uses the application database role, so row-level
// security applies per tenant. RETENTION_LOCATION_DAYS selects the age.
package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"matthias/api/internal/config"
	"matthias/api/internal/db"
	"matthias/api/internal/retention"
)

func main() {
	cfg := config.Load()
	if cfg.RetentionLocationDays <= 0 {
		slog.Info("location retention disabled", "RETENTION_LOCATION_DAYS", cfg.RetentionLocationDays)
		return
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	res, err := retention.Purge(ctx, pool, time.Now(), cfg.RetentionLocationDays)
	if err != nil {
		slog.Error("location retention failed", "error", err)
		os.Exit(1)
	}
	slog.Info("location retention finished", "days", cfg.RetentionLocationDays, "tenants", res.Tenants, "visits", res.Visits, "trips", res.Trips, "tripLabels", res.Labels)
}
