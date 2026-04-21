// engine-ingestor listens on multiple protocols (Syslog UDP/TCP, HTTP/JSON,
// Beats, Kafka, OTLP) and publishes raw log events to NATS JetStream for
// downstream parsing.
//
// This is a Fase 0 skeleton: it wires config, OTEL, metrics, NATS, and
// graceful shutdown. Protocol listeners land in Fase 1A.
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"

	"github.com/heimdal/heimdal/apps/engine-ingestor/internal/config"
	"github.com/heimdal/heimdal/internal/natsx"
	"github.com/heimdal/heimdal/internal/otelx"
)

func main() {
	logger := zerolog.New(os.Stdout).With().Timestamp().Str("service", "engine-ingestor").Logger()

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

	nc, js, err := natsx.Connect(natsx.Config{URL: cfg.NATSURL, Name: cfg.ServiceName})
	if err != nil {
		logger.Fatal().Err(err).Msg("nats.connect")
	}
	defer nc.Drain()

	if _, err := natsx.EnsureStream(ctx, js, natsx.DefaultEventsStream()); err != nil {
		logger.Fatal().Err(err).Msg("nats.ensureStream")
	}

	// Metrics + health server.
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if !nc.IsConnected() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	metricsSrv := &http.Server{Addr: cfg.MetricsAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	go func() {
		logger.Info().Str("addr", cfg.MetricsAddr).Msg("metrics.listen")
		if err := metricsSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error().Err(err).Msg("metrics.serve")
		}
	}()

	// TODO (Fase 1A): start syslog, HTTP ingest, beats, OTLP, kafka listeners.
	logger.Info().Msg("engine-ingestor.started (listeners pending Fase 1A)")

	<-ctx.Done()

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	_ = metricsSrv.Shutdown(shutdownCtx)
	_ = shutdown(shutdownCtx)
	logger.Info().Msg("engine-ingestor.stopped")
}
