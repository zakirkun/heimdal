// engine-parser consumes events.raw.* from NATS, runs them through a
// pipeline of processors (grok, regex, json, kv, cef, windows_event_xml,
// set/rename/drop), and publishes normalized HCS events to
// events.normalized.*.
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

	"github.com/heimdal/heimdal/apps/engine-parser/internal/config"
	"github.com/heimdal/heimdal/internal/natsx"
	"github.com/heimdal/heimdal/internal/otelx"
)

func main() {
	logger := zerolog.New(os.Stdout).With().Timestamp().Str("service", "engine-parser").Logger()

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
		logger.Warn().Err(err).Msg("otel.setup")
		shutdown = func(context.Context) error { return nil }
	}

	nc, _, err := natsx.Connect(natsx.Config{URL: cfg.NATSURL, Name: cfg.ServiceName})
	if err != nil {
		logger.Fatal().Err(err).Msg("nats.connect")
	}
	defer nc.Drain()

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if !nc.IsConnected() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	metricsSrv := &http.Server{Addr: cfg.MetricsAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := metricsSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error().Err(err).Msg("metrics.serve")
		}
	}()

	// TODO (Fase 1A): subscribe events.raw.>, execute pipeline, publish events.normalized.>.
	logger.Info().Int("workers", cfg.Workers).Msg("engine-parser.started (pipeline pending Fase 1A)")

	<-ctx.Done()
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	_ = metricsSrv.Shutdown(shutdownCtx)
	_ = shutdown(shutdownCtx)
	logger.Info().Msg("engine-parser.stopped")
}
