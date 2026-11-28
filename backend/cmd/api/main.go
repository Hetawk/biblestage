package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"biblestage/backend/internal/api"
	"biblestage/backend/internal/bible"
	"biblestage/backend/internal/publicdomain"
	"biblestage/backend/internal/youversion"
)

func main() {
	if err := godotenv.Load("../.env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Error("could not load local environment configuration")
		os.Exit(1)
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		slog.Error("DATABASE_URL is required")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		cancel()
		slog.Error("could not configure PostgreSQL connection", "error", redactDatabaseError(err, databaseURL))
		os.Exit(1)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		cancel()
		slog.Error("could not connect to PostgreSQL", "error", redactDatabaseError(err, databaseURL))
		os.Exit(1)
	}
	cancel()
	defer pool.Close()

	addr := os.Getenv("API_ADDR")
	if addr == "" {
		if port := os.Getenv("PORT"); port != "" {
			addr = ":" + port
		} else {
			addr = "127.0.0.1:8787"
		}
	}

	youVersionClient := youversion.NewClient(
		envOrDefault("YOUVERSION_API_URL", "https://api.youversion.com/v1"),
		os.Getenv("YOUVERSION_API_KEY"),
		nil,
	)
	publicDomainClient := publicdomain.NewClient(
		envOrDefault("BIBLE_PUBLIC_DOMAIN_API_URL", "https://bible-api.com"),
		nil,
	)
	handler := api.New(pool, bible.NewProvider(youVersionClient, publicDomainClient))
	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		slog.Info("BibleStage API listening", "address", addr)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			slog.Error("API server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	case <-runCtx.Done():
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			slog.Error("API shutdown failed", "error", err)
			os.Exit(1)
		}
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func redactDatabaseError(err error, databaseURL string) string {
	message := err.Error()
	if databaseURL == "" {
		return message
	}

	message = strings.ReplaceAll(message, databaseURL, "[redacted DATABASE_URL]")
	parsed, parseErr := url.Parse(databaseURL)
	if parseErr != nil || parsed.User == nil {
		return message
	}

	if credentials := parsed.User.String(); credentials != "" {
		message = strings.ReplaceAll(message, credentials, "[redacted credentials]")
	}
	if password, ok := parsed.User.Password(); ok && password != "" {
		for _, candidate := range []string{password, url.QueryEscape(password), url.PathEscape(password)} {
			message = strings.ReplaceAll(message, candidate, "[redacted]")
		}
	}
	return message
}
