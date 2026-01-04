//go:build windows

package etw

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	rawetw "github.com/0xrawsec/golang-etw/etw"

	"github.com/mjm/windows_events/etw/go_agent/internal/config"
)

// manager is the Windows implementation of the ETW Manager interface. It keeps
// a set of prepared subscriptions and spins up a consumer per subscription.
type manager struct {
	subs   []subscription
	logger *slog.Logger
}

// subscription is a configuration snapshot for a single ETW provider.
type subscription struct {
	cfg      config.SubscriptionConfig
	provider rawetw.Provider
	eventIDs map[uint16]struct{}
}

// newManager validates subscription input and readies the Windows-specific
// consumer objects. It does not start any ETW activity until Run is invoked.
func newManager(subs []config.SubscriptionConfig, logger *slog.Logger) (Manager, error) {
	if len(subs) == 0 {
		return nil, fmt.Errorf("no subscriptions configured")
	}

	prepared := make([]subscription, 0, len(subs))
	for _, cfg := range subs {
		provider, err := buildProvider(cfg)
		if err != nil {
			return nil, fmt.Errorf("subscription %q: %w", cfg.Name, err)
		}

		eventFilter := make(map[uint16]struct{}, len(cfg.EventIDs))
		for _, id := range cfg.EventIDs {
			if id < 0 || id > 0xffff {
				return nil, fmt.Errorf("subscription %q: event id %d out of range", cfg.Name, id)
			}
			eventFilter[uint16(id)] = struct{}{}
		}

		prepared = append(prepared, subscription{
			cfg:      cfg,
			provider: provider,
			eventIDs: eventFilter,
		})
	}

	return &manager{
		subs:   prepared,
		logger: logger,
	}, nil
}

// Subscriptions returns a defensive copy of the configured ETW subscriptions.
func (m *manager) Subscriptions() []config.SubscriptionConfig {
	out := make([]config.SubscriptionConfig, len(m.subs))
	for i := range m.subs {
		out[i] = m.subs[i].cfg
	}
	return out
}

// Run launches a real-time ETW consumer for each subscription and fans in
// errors so the agent can react to failures or cancellation signals.
func (m *manager) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(m.subs))
	var wg sync.WaitGroup

	for _, sub := range m.subs {
		wg.Add(1)
		go func(sub subscription) {
			defer wg.Done()
			if err := m.runSubscription(ctx, sub); err != nil && !errors.Is(err, context.Canceled) {
				select {
				case errCh <- err:
				default:
				}
			}
		}(sub)
	}

	waitDone := make(chan struct{})
	go func() {
		wg.Wait()
		close(waitDone)
	}()

	select {
	case <-ctx.Done():
		<-waitDone
		return nil
	case err := <-errCh:
		cancel()
		<-waitDone
		return err
	case <-waitDone:
		return nil
	}
}

// runSubscription creates a dedicated session and consumer bound to a single
// provider and handles lifecycle, filtering, and logging for that stream.
func (m *manager) runSubscription(ctx context.Context, sub subscription) error {
	session := rawetw.NewRealTimeSession(sessionName(sub.cfg.Name))
	defer session.Stop()

	if err := session.EnableProvider(sub.provider); err != nil {
		return fmt.Errorf("subscription %q: enable provider: %w", sub.cfg.Name, err)
	}

	consumer := rawetw.NewRealTimeConsumer(ctx)
	consumer.FromSessions(session)
	consumer.EventCallback = func(event *rawetw.Event) error {
		if len(sub.eventIDs) > 0 {
			if _, ok := sub.eventIDs[event.System.EventID]; !ok {
				return nil
			}
		}

		m.logger.Info("etw event",
			"subscription", sub.cfg.Name,
			"provider", event.System.Provider.Name,
			"provider_guid", event.System.Provider.Guid,
			"event_id", event.System.EventID,
			"process_id", event.System.Execution.ProcessID,
			"thread_id", event.System.Execution.ThreadID,
			"timestamp", event.System.TimeCreated.SystemTime.Format(time.RFC3339Nano),
			"event_data", event.EventData,
		)
		return nil
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- consumer.Start()
	}()

	select {
	case <-ctx.Done():
		consumer.Stop()
		<-errCh
		return context.Canceled
	case err := <-errCh:
		consumer.Stop()
		if err == nil && consumer.Err() != nil {
			err = consumer.Err()
		}
		if err != nil && !errors.Is(err, context.Canceled) {
			return fmt.Errorf("subscription %q: %w", sub.cfg.Name, err)
		}
		return err
	}
}

// buildProvider resolves a provider definition from config into the structure
// expected by golang-etw, preferring installed providers but falling back to
// the configured GUID if necessary.
func buildProvider(cfg config.SubscriptionConfig) (rawetw.Provider, error) {
	candidates := []string{
		strings.TrimSpace(cfg.Provider),
		strings.Trim(strings.TrimSpace(cfg.ProviderGUID), "{}"),
	}

	var resolved rawetw.Provider
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		resolved = rawetw.ResolveProvider(candidate)
		if !resolved.IsZero() {
			break
		}
	}

	if resolved.IsZero() {
		if cfg.ProviderGUID == "" {
			return rawetw.Provider{}, fmt.Errorf("provider %q not found on system", cfg.Provider)
		}
		resolved = rawetw.Provider{
			GUID: strings.ToUpper(strings.Trim(cfg.ProviderGUID, "{}")),
			Name: cfg.Provider,
		}
	}

	resolved.EnableLevel = mapLevel(cfg.Level)
	if len(cfg.EventIDs) > 0 {
		resolved.Filter = make([]uint16, 0, len(cfg.EventIDs))
		for _, id := range cfg.EventIDs {
			resolved.Filter = append(resolved.Filter, uint16(id))
		}
	}

	return resolved, nil
}

// mapLevel converts string log levels found in configuration into ETW enable
// levels compatible with golang-etw.
func mapLevel(level string) uint8 {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "critical":
		return 1
	case "error":
		return 2
	case "warn", "warning":
		return 3
	case "info", "information", "":
		return 4
	case "verbose", "debug", "trace":
		return 5
	default:
		return 4
	}
}

// sessionName derives a deterministic ETW session name from the subscription
// name so that Windows can isolate the streams per subscription.
func sessionName(subscriptionName string) string {
	base := strings.TrimSpace(subscriptionName)
	if base == "" {
		base = "default"
	}
	return fmt.Sprintf("go-etw-%s", sanitize(base))
}

// sanitize normalises a name so it can be safely used in session identifiers.
func sanitize(value string) string {
	value = strings.ToLower(value)
	value = strings.ReplaceAll(value, " ", "-")
	value = strings.ReplaceAll(value, "/", "-")
	value = strings.ReplaceAll(value, "\\", "-")
	return value
}
