package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	sdklog "go.opentelemetry.io/otel/sdk/log"

	"github.com/wung-s/thotrinla-web/internal/obs"
)

const (
	// docker kills a container 10s after asking it to stop, so finishing the in-flight requests
	// and then flushing the traces and the logs must fit in that together
	shutdownTimeout = 5 * time.Second
	flushTimeout    = 2 * time.Second
	// readHeaderTimeout guards against clients that open a connection and send headers slowly
	readHeaderTimeout = 10 * time.Second
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	serviceName := "thotrinla_" + cfg.mode

	logger, flushLogs, err := newLogger(ctx, cfg, serviceName)
	if err != nil {
		return err
	}
	defer flush(ctx, "logs", flushLogs)
	slog.SetDefault(logger)
	slog.SetLogLoggerLevel(cfg.logLevel)

	if cfg.otlpEnabled {
		flushTraces, err := obs.SetupOTELTracer(ctx, serviceName)
		if err != nil {
			return fmt.Errorf("failed to set up OTEL tracer: %w", err)
		}
		defer flush(ctx, "traces", flushTraces)
	}

	r := newRouter(routerDeps{
		serviceName:    serviceName,
		apiKey:         cfg.apiKey,
		logger:         logger,
		tracerProvider: otel.GetTracerProvider(),
		propagator:     otel.GetTextMapPropagator(),
	})
	if err := serve(ctx, logger, cfg.port, r); err != nil {
		logger.ErrorContext(ctx, "failed to run server", obs.ErrorField(err))
		return err
	}
	return nil
}

// newLogger returns a logger that writes JSON to stdout, and to the OTLP endpoint when there is
// one, with the function that flushes it
func newLogger(ctx context.Context, cfg config, serviceName string) (*slog.Logger, func(context.Context) error, error) {
	// the level is left to MultiHandler
	stdout := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	if !cfg.otlpEnabled {
		noFlush := func(context.Context) error { return nil }
		return slog.New(obs.NewMultiHandler(cfg.logLevel, stdout)), noFlush, nil
	}

	exporter, err := otlploghttp.New(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to initialize log exporter: %w", err)
	}
	res, err := obs.NewResource(ctx, serviceName)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to describe the service: %w", err)
	}
	lp := sdklog.NewLoggerProvider(
		sdklog.WithProcessor(sdklog.NewBatchProcessor(exporter)),
		sdklog.WithResource(res),
	)
	otlp := otelslog.NewHandler(serviceName, otelslog.WithLoggerProvider(lp))
	return slog.New(obs.NewMultiHandler(cfg.logLevel, otlp, stdout)), lp.Shutdown, nil
}

// flush sends what is still buffered, even though ctx is already cancelled on shutdown
func flush(ctx context.Context, what string, fn func(context.Context) error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), flushTimeout)
	defer cancel()
	if err := fn(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "failed to flush %s: %v\n", what, err)
	}
}

// serve answers requests on port until ctx is cancelled, then lets in-flight requests finish
func serve(ctx context.Context, logger *slog.Logger, port string, h http.Handler) error {
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           h,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.InfoContext(ctx, "starting server", slog.String("port", port))
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("failed to start server: %w", err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("failed to shut down server: %w", err)
	}
	if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server stopped: %w", err)
	}
	return nil
}
