package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

// Config for engine-ingestor.
type Config struct {
	Env         string `env:"HEIMDAL_ENV" envDefault:"development"`
	ServiceName string `env:"HEIMDAL_SERVICE_NAME" envDefault:"engine-ingestor"`
	Version     string `env:"HEIMDAL_VERSION" envDefault:"0.1.0"`

	MetricsAddr string `env:"HEIMDAL_METRICS_ADDR" envDefault:":9101"`

	NATSURL string `env:"HEIMDAL_NATS_URL" envDefault:"nats://nats:4222"`

	// Listeners
	SyslogUDPAddr   string `env:"HEIMDAL_SYSLOG_UDP_ADDR" envDefault:":5514"`
	SyslogTCPAddr   string `env:"HEIMDAL_SYSLOG_TCP_ADDR" envDefault:":5514"`
	HTTPIngestAddr  string `env:"HEIMDAL_HTTP_INGEST_ADDR" envDefault:":5515"`
	BeatsAddr       string `env:"HEIMDAL_BEATS_ADDR" envDefault:":5044"`
	OTLPIngestAddr  string `env:"HEIMDAL_OTLP_INGEST_ADDR" envDefault:":4318"`

	// Kafka consumer (optional)
	KafkaBrokers []string `env:"HEIMDAL_KAFKA_BROKERS" envSeparator:"," envDefault:""`
	KafkaTopics  []string `env:"HEIMDAL_KAFKA_TOPICS" envSeparator:"," envDefault:""`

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
