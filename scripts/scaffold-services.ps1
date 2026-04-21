# Scaffolds skeletons for the remaining engine-* services.
# Run once from repo root: pwsh ./scripts/scaffold-services.ps1

$services = @(
    @{ Name = "engine-correlator"; Port = "9104"; Purpose = "Evaluates Sigma, YARA-L, and Heimdal native rules against enriched events" },
    @{ Name = "engine-anomaly";    Port = "9105"; Purpose = "ML anomaly detection (Isolation Forest, Autoencoder) with Learn Mode" },
    @{ Name = "engine-ti";         Port = "9106"; Purpose = "Threat intelligence aggregator: OTX, MISP, Feodo Tracker, AbuseIPDB, TAXII" },
    @{ Name = "engine-soar";       Port = "9107"; Purpose = "SOAR playbook executor: actions library + audit log" },
    @{ Name = "engine-notifier";   Port = "9108"; Purpose = "Multi-channel notifier: Discord, Telegram, Slack, SMTP, WhatsApp" },
    @{ Name = "engine-honeypot";   Port = "9109"; Purpose = "SSH, HTTP, and SMB honeypots emitting back into the pipeline" },
    @{ Name = "engine-canary";     Port = "9110"; Purpose = "Canary tokens (file, DNS, URL) generator and callback listener" },
    @{ Name = "engine-retro";      Port = "9111"; Purpose = "Historical IOC sweep over ClickHouse and forensic timeline export" },
    @{ Name = "engine-assistant";  Port = "9112"; Purpose = "LLM assistant for NL queries and rule drafting (Ollama default)" },
    @{ Name = "engine-scheduler";  Port = "9113"; Purpose = "Cron scheduler for TI refresh, report runs, retention, ML retrain" }
)

$goModTmpl = @'
module github.com/heimdal/heimdal/apps/{NAME}

go 1.22

require (
	github.com/caarlos0/env/v11 v11.3.1
	github.com/heimdal/heimdal/internal/hcs v0.0.0
	github.com/heimdal/heimdal/internal/natsx v0.0.0
	github.com/heimdal/heimdal/internal/otelx v0.0.0
	github.com/nats-io/nats.go v1.38.0
	github.com/prometheus/client_golang v1.20.5
	github.com/rs/zerolog v1.33.0
)

replace (
	github.com/heimdal/heimdal/internal/hcs => ../../internal/hcs
	github.com/heimdal/heimdal/internal/natsx => ../../internal/natsx
	github.com/heimdal/heimdal/internal/otelx => ../../internal/otelx
)
'@

$configTmpl = @'
package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Env         string `env:"HEIMDAL_ENV" envDefault:"development"`
	ServiceName string `env:"HEIMDAL_SERVICE_NAME" envDefault:"{NAME}"`
	Version     string `env:"HEIMDAL_VERSION" envDefault:"0.1.0"`

	MetricsAddr string `env:"HEIMDAL_METRICS_ADDR" envDefault:":{PORT}"`
	NATSURL     string `env:"HEIMDAL_NATS_URL" envDefault:"nats://nats:4222"`

	PostgresDSN string `env:"HEIMDAL_POSTGRES_DSN" envDefault:"postgres://heimdal:heimdal@postgres:5432/heimdal?sslmode=disable"`
	RedisAddr   string `env:"HEIMDAL_REDIS_ADDR" envDefault:"redis:6379"`

	OTLPEndpoint string `env:"OTEL_EXPORTER_OTLP_ENDPOINT" envDefault:"otel-collector:4317"`
	OTLPInsecure bool   `env:"OTEL_EXPORTER_OTLP_INSECURE" envDefault:"true"`
}

func Load() (*Config, error) {
	var c Config
	if err := env.Parse(&c); err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	return &c, nil
}
'@

$mainTmpl = @'
// {NAME}: {PURPOSE}.
//
// Fase 0 skeleton: wires config, OTEL, NATS, and health/metrics endpoints.
// Business logic arrives in subsequent phases per the roadmap.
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

	"github.com/heimdal/heimdal/apps/{NAME}/internal/config"
	"github.com/heimdal/heimdal/internal/natsx"
	"github.com/heimdal/heimdal/internal/otelx"
)

func main() {
	logger := zerolog.New(os.Stdout).With().Timestamp().Str("service", "{NAME}").Logger()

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
	srv := &http.Server{Addr: cfg.MetricsAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error().Err(err).Msg("metrics.serve")
		}
	}()

	logger.Info().Msg("{NAME}.started (business logic skeleton)")

	<-ctx.Done()
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	_ = srv.Shutdown(shutdownCtx)
	_ = shutdown(shutdownCtx)
	logger.Info().Msg("{NAME}.stopped")
}
'@

foreach ($svc in $services) {
    $name = $svc.Name
    $port = $svc.Port
    $purpose = $svc.Purpose

    $root = "apps/$name"
    New-Item -ItemType Directory -Force -Path "$root/cmd/server","$root/internal/config" | Out-Null

    $goMod = $goModTmpl.Replace("{NAME}", $name)
    $configGo = $configTmpl.Replace("{NAME}", $name).Replace("{PORT}", $port)
    $mainGo = $mainTmpl.Replace("{NAME}", $name).Replace("{PURPOSE}", $purpose)

    Set-Content -Path "$root/go.mod" -Value $goMod -NoNewline
    Set-Content -Path "$root/internal/config/config.go" -Value $configGo -NoNewline
    Set-Content -Path "$root/cmd/server/main.go" -Value $mainGo -NoNewline

    Write-Host "  scaffolded $name"
}

Write-Host ""
Write-Host "Scaffolded $($services.Count) services."
