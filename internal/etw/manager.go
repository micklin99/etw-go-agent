// Package etw contains platform-specific ETW manager implementations that back
// the higher-level agent lifecycle.
package etw

import (
	"context"
	"log/slog"

	"github.com/mjm/windows_events/etw/go_agent/internal/config"
)

// Manager coordinates ETW subscriptions for the agent.
type Manager interface {
	Run(ctx context.Context) error
	Subscriptions() []config.SubscriptionConfig
}

// NewManager constructs the platform-specific ETW manager.
func NewManager(subs []config.SubscriptionConfig, logger *slog.Logger) (Manager, error) {
	return newManager(subs, logger)
}
