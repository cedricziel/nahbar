// Command retention runs the retention jobs once, for manual runs or an
// external scheduler: the location purge (RETENTION_LOCATION_DAYS, 0 skips
// it), the deletion of the change history after ten years and the erasure of
// archived clients and employees whose retention periods are over. It uses the
// application database role, so row-level security applies per tenant.
// Webhook deliveries are deleted after 30 days, and OAuth codes, tokens,
// unused grants and clients once they are dead. The access log gets the
// partition of the next month and loses those older than ten years. Chat
// conversations are deleted for tenants that set a period.
package main

import (
	"context"
	"log/slog"
	"os"

	"matthias/api/internal/config"
	"matthias/api/internal/db"
	"matthias/api/internal/retention"
	"matthias/api/internal/zone"
)

func main() {
	if err := zone.Apply(); err != nil {
		slog.Error("invalid time zone", "error", err)
		os.Exit(1)
	}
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
	noticesErr := retention.PurgeNoticesAndLog(ctx, pool)
	oauthErr := retention.PurgeOAuthAndLog(ctx, pool)
	accessErr := retention.MaintainAccessLogAndLog(ctx, pool)
	chatErr := retention.PurgeChatAndLog(ctx, pool)
	if err := retention.EraseAndLog(ctx, pool); err != nil || purgeErr != nil || deliveriesErr != nil || noticesErr != nil || oauthErr != nil || accessErr != nil || chatErr != nil {
		os.Exit(1)
	}
}
