// engine-api is the primary BFF (backend-for-frontend) for the Heimdal
// dashboard. It exposes REST + SSE + WebSocket endpoints, terminates
// OIDC auth, and enforces Casbin policies before hitting data stores.
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/heimdal/heimdal/apps/engine-api/internal/config"
	"github.com/heimdal/heimdal/apps/engine-api/internal/server"
	"github.com/heimdal/heimdal/internal/otelx"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	logger := zerolog.New(os.Stdout).With().
		Timestamp().
		Str("service", "engine-api").
		Logger()
	log.Logger = logger

	cfg, err := config.Load()
	if err != nil {
		logger.Fatal().Err(err).Msg("config.load")
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	shutdown, err := otelx.Setup(ctx, otelx.Config{
		ServiceName:    cfg.ServiceName,
		ServiceVersion: cfg.Version,
		Environment:    cfg.Env,
		OTLPEndpoint:   cfg.OTLPEndpoint,
		Insecure:       cfg.OTLPInsecure,
	})
	if err != nil {
		logger.Warn().Err(err).Msg("otel.setup (continuing)")
		shutdown = func(context.Context) error { return nil }
	}

	srv := server.New(cfg, logger)

	// Metrics server on a separate port.
	metricsSrv := &http.Server{
		Addr:              cfg.MetricsAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		logger.Info().Str("addr", cfg.MetricsAddr).Msg("metrics.listen")
		if err := metricsSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error().Err(err).Msg("metrics.serve")
		}
	}()

	if err := srv.Run(ctx); err != nil {
		logger.Error().Err(err).Msg("server.run")
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := metricsSrv.Shutdown(shutdownCtx); err != nil {
		logger.Error().Err(err).Msg("metrics.shutdown")
	}
	if err := shutdown(shutdownCtx); err != nil {
		logger.Error().Err(err).Msg("otel.shutdown")
	}
	logger.Info().Msg("engine-api.stopped")
}
