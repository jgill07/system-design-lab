// Command shortener runs the HTTP API of the URL shortener.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/shortener/internal/httpapi"
	"example.com/shortener/internal/link"
	"example.com/shortener/internal/postgres"
)

// shutdownTimeout is how long we wait for the open requests to finish after
// a stop signal.
const shutdownTimeout = 10 * time.Second

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("shortener stopped with an error", "error", err)
		os.Exit(1)
	}
}

type config struct {
	listenAddr  string
	baseURL     string
	databaseURL string
}

func loadConfig() (config, error) {
	cfg := config{
		listenAddr:  envOr("LISTEN_ADDR", ":8080"),
		baseURL:     strings.TrimRight(envOr("BASE_URL", "http://localhost:8080"), "/"),
		databaseURL: os.Getenv("DATABASE_URL"),
	}
	if cfg.databaseURL == "" {
		return config{}, errors.New("DATABASE_URL is not set")
	}
	return cfg, nil
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func run(logger *slog.Logger) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	// ctx ends when the process gets Ctrl+C or the stop signal from Docker.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// The pool size is the pgx default: the larger of 4 and the CPU count.
	// Lesson 04 (connection pooling) measures and changes it.
	pool, err := pgxpool.New(ctx, cfg.databaseURL)
	if err != nil {
		return fmt.Errorf("create database pool: %w", err)
	}
	defer pool.Close()

	// pgxpool.New does not connect. We ping so a wrong address or password
	// stops the service at start, not at the first request.
	store := postgres.NewStore(pool)
	if err := store.Ping(ctx); err != nil {
		return err
	}

	server := &http.Server{
		Addr:    cfg.listenAddr,
		Handler: httpapi.New(link.NewService(store), store, cfg.baseURL, logger),
		// A Go server has no timeouts by default: a client that sends one
		// byte per minute would keep its connection open forever.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("shortener is listening", "addr", cfg.listenAddr, "base_url", cfg.baseURL)
		serveErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve http: %w", err)
	case <-ctx.Done():
		logger.Info("stop signal received, finishing open requests")
	}

	// Shutdown stops new connections and waits for the open requests, so a
	// restart does not cut answers in the middle.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shut down http server: %w", err)
	}
	return nil
}
