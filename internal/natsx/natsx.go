// Package natsx provides helpers for connecting to NATS JetStream and
// declaring the streams/consumers used by Heimdal services.
package natsx

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// Config for a NATS client.
type Config struct {
	URL            string        // e.g., nats://localhost:4222
	Name           string        // client name (shown in `nats-top`)
	MaxReconnects  int           // default: infinite (-1)
	ReconnectWait  time.Duration // default: 2s
	ConnectTimeout time.Duration // default: 5s
	Credentials    string        // path to .creds file (optional)
	Token          string        // static token auth (optional)
}

// Connect opens a NATS connection and returns both the raw connection and
// a JetStream context.
func Connect(cfg Config) (*nats.Conn, jetstream.JetStream, error) {
	if cfg.URL == "" {
		cfg.URL = nats.DefaultURL
	}
	if cfg.ReconnectWait == 0 {
		cfg.ReconnectWait = 2 * time.Second
	}
	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = 5 * time.Second
	}
	if cfg.MaxReconnects == 0 {
		cfg.MaxReconnects = -1
	}

	opts := []nats.Option{
		nats.Name(cfg.Name),
		nats.MaxReconnects(cfg.MaxReconnects),
		nats.ReconnectWait(cfg.ReconnectWait),
		nats.Timeout(cfg.ConnectTimeout),
	}
	if cfg.Credentials != "" {
		opts = append(opts, nats.UserCredentials(cfg.Credentials))
	}
	if cfg.Token != "" {
		opts = append(opts, nats.Token(cfg.Token))
	}

	nc, err := nats.Connect(cfg.URL, opts...)
	if err != nil {
		return nil, nil, fmt.Errorf("connect nats: %w", err)
	}

	js, err := jetstream.New(nc)
	if err != nil {
		nc.Close()
		return nil, nil, fmt.Errorf("init jetstream: %w", err)
	}

	return nc, js, nil
}

// EnsureStream creates or updates a stream definition idempotently.
func EnsureStream(ctx context.Context, js jetstream.JetStream, cfg jetstream.StreamConfig) (jetstream.Stream, error) {
	s, err := js.Stream(ctx, cfg.Name)
	if err == nil {
		if _, updErr := js.UpdateStream(ctx, cfg); updErr != nil {
			return nil, fmt.Errorf("update stream %s: %w", cfg.Name, updErr)
		}
		return s, nil
	}
	return js.CreateStream(ctx, cfg)
}

// DefaultEventsStream returns the standard config for the events stream.
func DefaultEventsStream() jetstream.StreamConfig {
	return jetstream.StreamConfig{
		Name:        "HEIMDAL_EVENTS",
		Description: "Normalized and enriched Heimdal events",
		Subjects: []string{
			"events.raw.>",
			"events.normalized.>",
			"events.enriched.>",
			"events.dlq.>",
		},
		Retention: jetstream.LimitsPolicy,
		Storage:   jetstream.FileStorage,
		MaxAge:    72 * time.Hour,
		Discard:   jetstream.DiscardOld,
	}
}

// DefaultAlertsStream returns the standard config for the alerts stream.
func DefaultAlertsStream() jetstream.StreamConfig {
	return jetstream.StreamConfig{
		Name:        "HEIMDAL_ALERTS",
		Description: "Heimdal alerts and lifecycle updates",
		Subjects:    []string{"alerts.new.>", "alerts.updated.>"},
		Retention:   jetstream.LimitsPolicy,
		Storage:     jetstream.FileStorage,
		MaxAge:      30 * 24 * time.Hour,
	}
}

// DefaultActionsStream returns the standard config for SOAR actions.
func DefaultActionsStream() jetstream.StreamConfig {
	return jetstream.StreamConfig{
		Name:        "HEIMDAL_ACTIONS",
		Description: "Heimdal SOAR action dispatch and audit",
		Subjects:    []string{"actions.notify.>", "actions.exec.>"},
		Retention:   jetstream.WorkQueuePolicy,
		Storage:     jetstream.FileStorage,
		MaxAge:      7 * 24 * time.Hour,
	}
}
