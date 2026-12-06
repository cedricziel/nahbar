package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/exaring/otelpgx"

	"matthias/api/internal/api"
	"matthias/api/internal/config"
	"matthias/api/internal/db"
	"matthias/api/internal/retention"
	"matthias/api/internal/telemetry"
	"matthias/api/internal/webhooks"
	"matthias/api/internal/zone"
)

func main() {
	if err := zone.Apply(); err != nil {
		slog.Error("invalid time zone", "error", err)
		os.Exit(1)
	}
	cfg := config.Load()
	ctx := context.Background()

	shutdownTelemetry, err := telemetry.Setup(ctx)
	if err != nil {
		slog.Error("telemetry setup failed", "error", err)
		os.Exit(1)
	}
	defer func() {
		flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownTelemetry(flushCtx); err != nil {
			slog.Error("telemetry shutdown failed", "error", err)
		}
	}()

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	if err := otelpgx.RecordStats(pool); err != nil {
		slog.Warn("database pool metrics unavailable", "error", err)
	}

	if cfg.MigrateOnStart {
		ownerPool, err := db.Open(ctx, cfg.OwnerDatabaseURL)
		if err != nil {
			slog.Error("migration database connection failed", "error", err)
			os.Exit(1)
		}
		if err := db.Migrate(ctx, ownerPool); err != nil {
			ownerPool.Close()
			slog.Error("migration failed", "error", err)
			os.Exit(1)
		}
		ownerPool.Close()
		slog.Info("migrations applied")
	}

	jobsCtx, stopJobs := context.WithCancel(ctx)
	defer stopJobs()
	go retention.Schedule(jobsCtx, 24*time.Hour, retention.RunAndLog(pool, cfg.RetentionLocationDays))
	go func() {
		n, err := api.BackfillInvoiceDocuments(jobsCtx, pool)
		if err != nil {
			slog.Error("invoice document backfill failed", "documents", n, "error", err)
			return
		}
		slog.Info("invoice document backfill finished", "documents", n)
	}()

	if cfg.WebhookWorkerEnabled {
		engine := webhooks.NewEngine(pool, webhooks.Options{AllowPrivateTargets: cfg.WebhookAllowPrivateTargets})
		go engine.Run(jobsCtx, cfg.WebhookPollInterval)
	} else {
		slog.Info("webhook worker disabled")
	}

	app := api.New(cfg, pool)
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           app.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("api listening", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown failed", "error", err)
	}
	// Requests are done; write the access log entries still in the buffer. Close
	// gets its own time: Shutdown may have used up the context above, and the
	// pool, closed by the deferred pool.Close, outlives the writer.
	closeCtx, cancelClose := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelClose()
	if err := app.Close(closeCtx); err != nil {
		slog.Error("access log not fully written", "error", err)
	}
}
