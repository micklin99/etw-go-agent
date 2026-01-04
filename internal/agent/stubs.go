// This file hosts placeholder implementations of the lifecycle participants
// described in README-ARCH.md. They make it possible to wire the full service
// graph while core functionality is still under construction.
package agent

import (
	"context"
	"fmt"
)

// Lifecycle describes a component participating in the agent's startup/shutdown
// process. Real components will eventually replace these stubs.
type Lifecycle interface {
	Name() string
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

type baseComponent struct {
	name string
}

func (b baseComponent) Name() string { return b.name }
func (b baseComponent) Start(context.Context) error {
	return nil
}
func (b baseComponent) Stop(context.Context) error {
	return nil
}

// NewConfigWatcher returns a stub representing the hot-reload configuration
// watcher described in the architecture document.
func NewConfigWatcher(logger interface{}, cfg interface{}) Lifecycle {
	return baseComponent{name: "config_watcher"}
}

// NewSessionSupervisor returns a stub for the session supervisor responsible
// for lifecycle health of ETW sessions.
func NewSessionSupervisor(logger interface{}) Lifecycle {
	return baseComponent{name: "session_supervisor"}
}

// NewPipeline returns a stub for the normalization pipeline that will enrich
// ETW records before dispatch.
func NewPipeline(logger interface{}) Lifecycle {
	return baseComponent{name: "pipeline"}
}

// NewDispatcher returns a stub for the output dispatcher fan-out.
func NewDispatcher(logger interface{}) Lifecycle {
	return baseComponent{name: "dispatcher"}
}

// NewHealthMonitor returns a stub for the health/telemetry subsystem.
func NewHealthMonitor(logger interface{}) Lifecycle {
	return baseComponent{name: "health_monitor"}
}

// NewUpgradeCoordinator returns a stub for the remote upgrade control plane.
func NewUpgradeCoordinator(logger interface{}) Lifecycle {
	return baseComponent{name: "upgrade_coordinator"}
}

// ErrStub indicates a component is not yet implemented.
var ErrStub = fmt.Errorf("not implemented")
