// Package agent orchestrates the ETW agent lifecycle and component wiring.
package agent

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/mjm/windows_events/etw/go_agent/internal/config"
	"github.com/mjm/windows_events/etw/go_agent/internal/etw"
)

// Agent wires together the service components and coordinates lifecycle.
type Agent struct {
	cfg        *config.Config
	logger     *slog.Logger
	etwManager etw.Manager

	components []Lifecycle
}

// New constructs an Agent with stubbed components outlined in the architecture doc.
func New(cfg *config.Config, logger *slog.Logger) (*Agent, error) {
	manager, err := etw.NewManager(cfg.Subscriptions, logger.With("component", "etw"))
	if err != nil {
		return nil, fmt.Errorf("etw manager: %w", err)
	}

	components := []Lifecycle{
		NewConfigWatcher(logger.With("component", "config_watcher"), cfg),
		NewSessionSupervisor(logger.With("component", "session_supervisor")),
		NewPipeline(logger.With("component", "pipeline")),
		NewDispatcher(logger.With("component", "dispatcher")),
		NewHealthMonitor(logger.With("component", "health_monitor")),
		NewUpgradeCoordinator(logger.With("component", "upgrade_coordinator")),
	}

	return &Agent{
		cfg:        cfg,
		logger:     logger.With("component", "agent"),
		etwManager: manager,
		components: components,
	}, nil
}

// Run starts the agent components and blocks until the context is cancelled.
func (a *Agent) Run(ctx context.Context) error {
	if err := a.startComponents(ctx); err != nil {
		return err
	}
	defer a.stopComponents()

	a.logger.Info("etw subscriptions starting", "count", len(a.etwManager.Subscriptions()))

	if err := a.etwManager.Run(ctx); err != nil {
		if errors.Is(err, context.Canceled) {
			return nil
		}
		return err
	}
	return nil
}

// startComponents iterates over the lifecycle participants and invokes Start
// in declaration order to satisfy dependencies.
func (a *Agent) startComponents(ctx context.Context) error {
	for _, component := range setSliceCopy(a.components) {
		if err := component.Start(ctx); err != nil {
			return fmt.Errorf("start %s: %w", component.Name(), err)
		}
	}
	return nil
}

// stopComponents tears down lifecycle participants in reverse order, ensuring
// dependencies are stopped only after their consumers shut down.
func (a *Agent) stopComponents() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for i := len(a.components) - 1; i >= 0; i-- {
		component := a.components[i]
		if err := component.Stop(ctx); err != nil {
			a.logger.Warn("component stop failed", "component", component.Name(), "error", err)
		}
	}
}

// setSliceCopy clones a slice to ensure iteration safety when the original is
// mutated elsewhere (primarily for future dynamic component management).
func setSliceCopy[T any](in []T) []T {
	out := make([]T, len(in))
	copy(out, in)
	return out
}
