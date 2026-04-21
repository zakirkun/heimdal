package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

// Config for engine-api. Populated from environment variables (12-factor).
type Config struct {
	Env         string `env:"HEIMDAL_ENV" envDefault:"development"`
	ServiceName string `env:"HEIMDAL_SERVICE_NAME" envDefault:"engine-api"`
	Version     string `env:"HEIMDAL_VERSION" envDefault:"0.1.0"`

	HTTPAddr    string `env:"HEIMDAL_HTTP_ADDR" envDefault:":8080"`
	MetricsAddr string `env:"HEIMDAL_METRICS_ADDR" envDefault:":9100"`

	NATSURL string `env:"HEIMDAL_NATS_URL" envDefault:"nats://nats:4222"`

	ClickHouseAddr     string `env:"HEIMDAL_CLICKHOUSE_ADDR" envDefault:"clickhouse:9000"`
	ClickHouseDB       string `env:"HEIMDAL_CLICKHOUSE_DB" envDefault:"heimdal"`
	ClickHouseUser     string `env:"HEIMDAL_CLICKHOUSE_USER" envDefault:"default"`
	ClickHousePassword string `env:"HEIMDAL_CLICKHOUSE_PASSWORD" envDefault:""`

	PostgresDSN string `env:"HEIMDAL_POSTGRES_DSN" envDefault:"postgres://heimdal:heimdal@postgres:5432/heimdal?sslmode=disable"`

	RedisAddr     string `env:"HEIMDAL_REDIS_ADDR" envDefault:"redis:6379"`
	RedisPassword string `env:"HEIMDAL_REDIS_PASSWORD" envDefault:""`

	OIDCIssuer   string `env:"HEIMDAL_OIDC_ISSUER" envDefault:"http://zitadel:8080"`
	OIDCClientID string `env:"HEIMDAL_OIDC_CLIENT_ID" envDefault:"heimdal-dashboard"`
	OIDCAudience string `env:"HEIMDAL_OIDC_AUDIENCE" envDefault:"heimdal-api"`

	OTLPEndpoint string `env:"OTEL_EXPORTER_OTLP_ENDPOINT" envDefault:"otel-collector:4317"`
	OTLPInsecure bool   `env:"OTEL_EXPORTER_OTLP_INSECURE" envDefault:"true"`

	CORSOrigins []string `env:"HEIMDAL_CORS_ORIGINS" envSeparator:"," envDefault:"http://localhost:3000"`
}

// Load reads config from the environment.
func Load() (*Config, error) {
	var c Config
	if err := env.Parse(&c); err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	return &c, nil
}
