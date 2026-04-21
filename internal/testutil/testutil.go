// Package testutil provides helpers for integration tests.
//
// It intentionally keeps a minimal surface area; tests that need full
// infrastructure (ClickHouse, NATS, etc.) should use the shared
// docker-compose stack via scripts/test-env.sh rather than spinning up
// dockertest pools, except in rare cases.
package testutil

import (
	"testing"
	"time"
)

// Eventually retries fn until it returns nil or the timeout elapses.
func Eventually(t *testing.T, timeout, interval time.Duration, fn func() error) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		if err := fn(); err == nil {
			return
		} else {
			lastErr = err
		}
		time.Sleep(interval)
	}
	t.Fatalf("Eventually: timeout after %s, last error: %v", timeout, lastErr)
}
