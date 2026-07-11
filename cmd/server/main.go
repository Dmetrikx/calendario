package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/dmetrikx/calendario/internal/api"
	"github.com/dmetrikx/calendario/internal/auth"
	"github.com/dmetrikx/calendario/internal/config"
	"github.com/dmetrikx/calendario/internal/payment"
	"github.com/dmetrikx/calendario/internal/repository"
	sqlitedb "github.com/dmetrikx/calendario/internal/repository/sqlite"
	"github.com/dmetrikx/calendario/internal/server"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	cfg := config.Load()

	// ── Database ─────────────────────────────────────────────────────────────
	db, err := repository.Open(cfg.DatabasePath)
	if err != nil {
		slog.Error("failed to open database", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := repository.Migrate(db); err != nil {
		slog.Error("failed to run migrations", "err", err)
		os.Exit(1)
	}

	// ── Repositories & Services ───────────────────────────────────────────────
	sessionRepo := sqlitedb.NewSessionRepository(db)
	authSvc := auth.NewService(sessionRepo, cfg.AuthUsername, cfg.AuthPasswordHash)
	authHandler := api.NewAuthHandler(authSvc, cfg.IsDevelopment())

	paymentRepo := sqlitedb.NewPaymentRepository(db)
	paymentSvc := payment.NewService(paymentRepo)
	paymentHandler := api.NewPaymentHandler(paymentSvc)

	// ── HTTP Server ───────────────────────────────────────────────────────────
	router := server.NewRouter(authHandler, authSvc, paymentHandler)
	srv := server.New(":"+cfg.Port, router)

	// Graceful shutdown on SIGINT / SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := srv.Start(); err != nil {
			slog.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	<-quit
	if err := srv.Shutdown(context.Background()); err != nil {
		slog.Error("shutdown error", "err", err)
	}
}
