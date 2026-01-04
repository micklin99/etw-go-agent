// Command agent starts the ETW collector process. It wires configuration
// loading, logging initialization, and the lifecycle controller described in
// README-ARCH.md.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/mjm/windows_events/etw/go_agent/internal/agent"
	"github.com/mjm/windows_events/etw/go_agent/internal/config"
	"github.com/mjm/windows_events/etw/go_agent/internal/logging"
)

// main parses flags, loads configuration, and blocks until the agent shuts down.
func main() {
	var configPath string
	flag.StringVar(&configPath, "config", "config/agent-config.json", "Path to agent configuration file")
	flag.Parse()

	if _, err := os.Stat(configPath); err != nil {
		fail("config: %v", err)
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		fail("load config: %v", err)
	}

	logger, err := logging.New(cfg.Agent.LogLevel)
	if err != nil {
		fail("logger: %v", err)
	}

	logger.Info("starting ETW agent",
		"path", filepath.Clean(configPath),
		"subscriptions", len(cfg.Subscriptions))

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	core, err := agent.New(cfg, logger)
	if err != nil {
		fail("init agent: %v", err)
	}

	if err := core.Run(ctx); err != nil {
		logger.Error("agent terminated with error", slog.Any("error", err))
		os.Exit(2)
	}

	logger.Info("agent shut down cleanly")
}

// fail prints an error message and terminates the process with a non-zero exit.
func fail(msg string, args ...any) {
	fmt.Fprintf(os.Stderr, msg+"\n", args...)
	time.Sleep(100 * time.Millisecond)
	os.Exit(1)
}
