//go:build !windows

// Package etw contains platform-specific ETW manager implementations that back
// the higher-level agent lifecycle.
package etw

import (
	"context"
	"errors"
	"log/slog"

	"github.com/mjm/windows_events/etw/go_agent/internal/config"
)

// managerStub keeps the configuration copy and serves as a guardrail on
// platforms where ETW is unavailable (anything but Windows).
type managerStub struct {
	subs []config.SubscriptionConfig
}

// newManager returns a stub that fails with a clear error when Run is invoked.
func newManager(subs []config.SubscriptionConfig, _ *slog.Logger) (Manager, error) {
	return &managerStub{subs: subs}, nil
}

// Run always returns an error because ETW capture cannot function on the
// current platform.
func (m *managerStub) Run(context.Context) error {
	return errors.New("etw manager is only supported on windows targets")
}

// Subscriptions exposes the configured subscriptions so callers can inspect
// configuration even on unsupported platforms.
func (m *managerStub) Subscriptions() []config.SubscriptionConfig {
	return append([]config.SubscriptionConfig(nil), m.subs...)
}
