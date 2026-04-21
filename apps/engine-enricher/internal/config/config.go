package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Env         string `env:"HEIMDAL_ENV" envDefault:"development"`
	ServiceName string `env:"HEIMDAL_SERVICE_NAME" envDefault:"engine-enricher"`
	Version     string `env:"HEIMDAL_VERSION" envDefault:"0.1.0"`

	MetricsAddr string `env:"HEIMDAL_METRICS_ADDR" envDefault:":9103"`
	NATSURL     string `env:"HEIMDAL_NATS_URL" envDefault:"nats://nats:4222"`

	RedisAddr     string `env:"HEIMDAL_REDIS_ADDR" envDefault:"redis:6379"`
	RedisPassword string `env:"HEIMDAL_REDIS_PASSWORD" envDefault:""`

	GeoIPDatabasePath string `env:"HEIMDAL_GEOIP_DB" envDefault:"/var/lib/heimdal/GeoLite2-City.mmdb"`
	GeoIPASNPath      string `env:"HEIMDAL_GEOIP_ASN_DB" envDefault:"/var/lib/heimdal/GeoLite2-ASN.mmdb"`

	TIServiceAddr string `env:"HEIMDAL_TI_ADDR" envDefault:"engine-ti:9006"`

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
