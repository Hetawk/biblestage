package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"biblestage/backend/internal/localdb"
	"biblestage/backend/internal/sidecar"
)

func main() {
	if err := run(); err != nil {
		slog.Error("BibleStage sidecar stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	token := os.Getenv("BIBLESTAGE_SIDECAR_TOKEN")
	if len(token) < 32 {
		return errors.New("BIBLESTAGE_SIDECAR_TOKEN must contain at least 32 characters")
	}
	dataDirectory, err := resolveDataDirectory()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dataDirectory, 0o700); err != nil {
		return fmt.Errorf("create BibleStage data directory: %w", err)
	}
	if err := os.Chmod(dataDirectory, 0o700); err != nil {
		return fmt.Errorf("secure BibleStage data directory: %w", err)
	}

	database, err := localdb.Open(filepath.Join(dataDirectory, "biblestage.sqlite"))
	if err != nil {
		return fmt.Errorf("open local BibleStage database: %w", err)
	}
	defer database.Close()
	handler, err := sidecar.NewHandler(database, dataDirectory, token)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("start local sidecar listener: %w", err)
	}
	defer listener.Close()

	bootstrap := struct {
		Address string `json:"address"`
	}{Address: "http://" + listener.Addr().String()}
	if err := json.NewEncoder(os.Stdout).Encode(bootstrap); err != nil {
		return fmt.Errorf("announce sidecar address to desktop shell: %w", err)
	}

	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	slog.Info("BibleStage local sidecar listening", "address", listener.Addr().String())

	runContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverError := make(chan error, 1)
	go func() {
		serverError <- server.Serve(listener)
	}()
	select {
	case err := <-serverError:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("local sidecar server stopped unexpectedly: %w", err)
		}
	case <-runContext.Done():
		shutdownContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownContext); err != nil {
			return fmt.Errorf("shut down local sidecar: %w", err)
		}
	}
	return nil
}

func resolveDataDirectory() (string, error) {
	if configured := strings.TrimSpace(os.Getenv("BIBLESTAGE_DATA_DIR")); configured != "" {
		return filepath.Abs(configured)
	}
	configDirectory, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user configuration directory: %w", err)
	}
	return filepath.Join(configDirectory, "BibleStage"), nil
}
