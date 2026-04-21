package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Env         string `env:"HEIMDAL_ENV" envDefault:"development"`
	ServiceName string `env:"HEIMDAL_SERVICE_NAME" envDefault:"engine-parser"`
	Version     string `env:"HEIMDAL_VERSION" envDefault:"0.1.0"`

	MetricsAddr string `env:"HEIMDAL_METRICS_ADDR" envDefault:":9102"`
	NATSURL     string `env:"HEIMDAL_NATS_URL" envDefault:"nats://nats:4222"`

	ParserPackDir string `env:"HEIMDAL_PARSER_PACK_DIR" envDefault:"/etc/heimdal/parsers"`
	Workers       int    `env:"HEIMDAL_PARSER_WORKERS" envDefault:"4"`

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
