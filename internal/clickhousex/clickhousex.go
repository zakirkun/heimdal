// Package clickhousex provides a small wrapper around the ClickHouse Go
// driver with sensible defaults for Heimdal.
package clickhousex

import (
	"context"
	"crypto/tls"
	"fmt"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

// Config holds ClickHouse connection parameters.
type Config struct {
	Addrs       []string // e.g., []string{"clickhouse:9000"}
	Database    string
	Username    string
	Password    string
	TLS         bool
	DialTimeout time.Duration
	MaxOpenConn int
	MaxIdleConn int
	ConnMaxLife time.Duration
}

// Open returns a new ClickHouse connection. Call Ping on the returned
// connection before using it in production paths.
func Open(cfg Config) (driver.Conn, error) {
	if len(cfg.Addrs) == 0 {
		cfg.Addrs = []string{"clickhouse:9000"}
	}
	if cfg.Database == "" {
		cfg.Database = "heimdal"
	}
	if cfg.DialTimeout == 0 {
		cfg.DialTimeout = 5 * time.Second
	}
	if cfg.MaxOpenConn == 0 {
		cfg.MaxOpenConn = 10
	}
	if cfg.MaxIdleConn == 0 {
		cfg.MaxIdleConn = 5
	}
	if cfg.ConnMaxLife == 0 {
		cfg.ConnMaxLife = time.Hour
	}

	opts := &clickhouse.Options{
		Addr: cfg.Addrs,
		Auth: clickhouse.Auth{
			Database: cfg.Database,
			Username: cfg.Username,
			Password: cfg.Password,
		},
		DialTimeout:     cfg.DialTimeout,
		MaxOpenConns:    cfg.MaxOpenConn,
		MaxIdleConns:    cfg.MaxIdleConn,
		ConnMaxLifetime: cfg.ConnMaxLife,
		Compression: &clickhouse.Compression{
			Method: clickhouse.CompressionLZ4,
		},
		Settings: clickhouse.Settings{
			"max_execution_time":   60,
			"async_insert":         1,
			"wait_for_async_insert": 0,
		},
	}
	if cfg.TLS {
		opts.TLS = &tls.Config{}
	}

	conn, err := clickhouse.Open(opts)
	if err != nil {
		return nil, fmt.Errorf("open clickhouse: %w", err)
	}
	return conn, nil
}

// Ping verifies the connection.
func Ping(ctx context.Context, conn driver.Conn) error {
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return conn.Ping(pingCtx)
}
