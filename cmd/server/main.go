package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/JeremiahDMoore/fab2-go-project/internal/api"
	"github.com/JeremiahDMoore/fab2-go-project/internal/audit"
	"github.com/JeremiahDMoore/fab2-go-project/internal/fab"
)

func main() {
	port := flag.Int("port", envInt("PORT", 8080), "HTTP port")
	webDir := flag.String("web-dir", envString("WEB_DIR", "./web/dist"), "compiled frontend directory")
	dataDir := flag.String("data-dir", envString("DATA_DIR", "./data"), "runtime data directory")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	auditLog, err := audit.New(filepath.Join(*dataDir, "audit.jsonl"))
	if err != nil {
		logger.Error("audit log initialization failed", "error", err)
		os.Exit(1)
	}

	service := fab.NewService(auditLog)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go service.Run(ctx)

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", *port),
		Handler:           api.NewServer(service, *webDir, logger).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      0, // SSE connections intentionally remain open.
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("fab control server started", "address", server.Addr, "webDir", *webDir, "dataDir", *dataDir)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
	logger.Info("fab control server stopped")
}

func envString(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	var parsed int
	if _, err := fmt.Sscanf(value, "%d", &parsed); err != nil {
		return fallback
	}
	return parsed
}
