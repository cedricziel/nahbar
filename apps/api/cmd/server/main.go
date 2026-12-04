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

	"matthias/api/internal/api"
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
	if cfg.RetentionLocationDays > 0 {
		go retention.Schedule(jobsCtx, 24*time.Hour, retention.RunAndLog(pool, cfg.RetentionLocationDays))
	} else {
		slog.Info("location retention disabled")
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api.New(cfg, pool).Handler(),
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
}
