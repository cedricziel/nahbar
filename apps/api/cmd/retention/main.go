// Command retention runs the retention jobs once, for manual runs or an
// external scheduler: the location purge (RETENTION_LOCATION_DAYS, 0 skips
// it), the deletion of the change history after ten years and the erasure of
// archived clients and employees whose retention periods are over. It uses the
// application database role, so row-level security applies per tenant.
// Webhook deliveries are deleted after 30 days, and OAuth codes, tokens,
// unused grants and clients once they are dead.
package main

import (
	"context"
	"log/slog"
	"os"

	"matthias/api/internal/config"
	"matthias/api/internal/db"
	"matthias/api/internal/retention"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	purgeErr := retention.PurgeAndLog(ctx, pool, cfg.RetentionLocationDays)
	deliveriesErr := retention.PurgeDeliveriesAndLog(ctx, pool)
	oauthErr := retention.PurgeOAuthAndLog(ctx, pool)
	if err := retention.EraseAndLog(ctx, pool); err != nil || purgeErr != nil || deliveriesErr != nil || oauthErr != nil {
		os.Exit(1)
	}
}
