package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/go-template/internal/build"
	"example.com/go-template/internal/config"
	"example.com/go-template/internal/httpapi"
	"example.com/go-template/internal/logging"
	"example.com/go-template/internal/observability"
	"example.com/go-template/internal/store"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"net"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "-version" {
		fmt.Println(build.Version)
		return
	}
	logger := logging.New(os.Stderr, "production", "info", "go-template", build.Version, build.GitSHA, hostname())
	if err := run(); err != nil {
		logger.Error("application_stopped", "error", err)
		os.Exit(1)
	}
}
func hostname() string {
	host, err := os.Hostname()
	if err != nil {
		return "unknown"
	}
	return host
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logger := logging.New(os.Stderr, cfg.Environment, cfg.LogLevel, "go-template", build.Version, build.GitSHA, hostname())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	shutdownTracing, err := observability.StartTracing(ctx, cfg.Tracing, "go-template", build.Version)
	if err != nil {
		cancel()
		return fmt.Errorf("initialize tracing: %w", err)
	}
	defer func() {
		flushCtx, flushCancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer flushCancel()
		if err := shutdownTracing(flushCtx); err != nil {
			logger.Error("tracing_shutdown_failed", "error_type", fmt.Sprintf("%T", err))
		}
	}()
	defer cancel()
	db, err := store.Open(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		return fmt.Errorf("connect to database failed (%T)", err)
	}
	defer db.Close()
	metrics := observability.NewMetrics()
	diagnosticListener, err := net.Listen("tcp", cfg.DiagnosticsAddr)
	if err != nil {
		return fmt.Errorf("diagnostics listener: %w", err)
	}
	diagnostics := &http.Server{Handler: observability.Diagnostics(metrics, cfg.Profiling), ReadHeaderTimeout: 5 * time.Second}
	defer diagnostics.Close()
	handler := httpapi.New(db, logger, cfg.TokenTTL, cfg.AllowedOrigins, metrics)
	srv := &http.Server{Addr: cfg.Addr, Handler: otelhttp.NewHandler(handler, "http.request"), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
	done := make(chan error, 1)
	go func() {
		logger.Info("diagnostics_listening", "addr", diagnosticListener.Addr().String())
		if err := diagnostics.Serve(diagnosticListener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			done <- fmt.Errorf("diagnostics server: %w", err)
		}
	}()
	go func() {
		logger.Info("server_listening", "addr", cfg.Addr)
		done <- srv.ListenAndServe()
	}()
	signals, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-signals.Done():
		logger.Info("server_stopping")
		ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			_ = srv.Close()
			return fmt.Errorf("shutdown: %w", err)
		}
		err := <-done
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
