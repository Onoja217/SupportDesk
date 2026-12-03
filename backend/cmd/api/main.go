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

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Onoja217/SupportDesk/backend/internal/application"
	"github.com/Onoja217/SupportDesk/backend/internal/auth"
	"github.com/Onoja217/SupportDesk/backend/internal/config"
	"github.com/Onoja217/SupportDesk/backend/internal/httpapi"
	"github.com/Onoja217/SupportDesk/backend/internal/identity"
	"github.com/Onoja217/SupportDesk/backend/internal/postgres"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("load configuration", "error", err)
		os.Exit(1)
	}

	startupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := pgxpool.New(startupCtx, cfg.DatabaseURL)
	if err != nil {
		cancel()
		logger.Error("create database pool", "error", err)
		os.Exit(1)
	}
	if err := pool.Ping(startupCtx); err != nil {
		cancel()
		pool.Close()
		logger.Error("database is unavailable", "error", err)
		os.Exit(1)
	}
	cancel()
	defer pool.Close()

	users := postgres.NewUserRepository(pool)
	registration := application.NewRegistrationService(users, application.HashRegistrationPassword, identity.NewID)
	tokenManager, err := auth.NewAccessTokenManager([]byte(cfg.JWTSigningKey), "supportdesk-api", "supportdesk-client", 15*time.Minute)
	if err != nil {
		logger.Error("configure access tokens", "error", err)
		os.Exit(1)
	}
	login := application.NewLoginService(users, application.VerifyLoginPassword, tokenManager)

	server := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: httpapi.NewRouterWithAuth(func() error {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			return pool.Ping(ctx)
		}, registration, login, logger),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serverCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("SupportDesk API listening", "address", cfg.HTTPAddr, "environment", cfg.Environment)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	select {
	case <-serverCtx.Done():
		logger.Info("shutdown signal received")
	case err := <-serverErrors:
		logger.Error("HTTP server failed", "error", err)
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}
}
