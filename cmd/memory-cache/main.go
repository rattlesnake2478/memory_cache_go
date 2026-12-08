package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/rattlesnake2478/memory_cache_go/internal/command"
	"github.com/rattlesnake2478/memory_cache_go/internal/server"
	"github.com/rattlesnake2478/memory_cache_go/internal/storage/mapengine"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

// run does all the work and returns an error instead of calling os.Exit,
// so deferred cleanup runs. This is the standard Go pattern for main.
func run() error {
	// 1. Flags
	var (
		addr     = flag.String("addr", "127.0.0.1:6379", "TCP address to listen on")
		logLevel = flag.String("log-level", "info", "log level: debug, info, warn, error")
	)
	flag.Parse()

	// 2. Logger
	level, err := parseLevel(*logLevel)
	if err != nil {
		return fmt.Errorf("invalid -log-level %q: %w", *logLevel, err)
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: level,
	}))
	slog.SetDefault(logger)

	// 3. Build storage + command registry + server
	engine := mapengine.New()
	registry := command.New(engine)
	srv := server.New(
		server.Config{Addr: *addr},
		registry,
		logger,
	)

	// 4. Start server in goroutine
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- srv.ListenAndServe()
	}()

	// 5. Wait for signal
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case err := <-serveErr:
		// Server exited on its own (bind failure, accept error, etc).
		if err != nil {
			return fmt.Errorf("server: %w", err)
		}
		return nil

	case <-ctx.Done():
		// Signal received: graceful shutdown.
		logger.Info("shutdown signal received")
	}

	// 6. Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}

	// Wait for ListenAndServe to return nil.
	if err := <-serveErr; err != nil {
		return fmt.Errorf("server: %w", err)
	}

	return nil
}

func parseLevel(s string) (slog.Level, error) {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("Undefined log level")
	}
}
