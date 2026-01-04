// Package config loads and validates ETW agent configuration files.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Config represents the root agent configuration file, including global agent
// settings and the list of ETW subscriptions to establish on startup.
type Config struct {
	Agent         AgentConfig          `json:"agent"`
	Subscriptions []SubscriptionConfig `json:"subscriptions"`
}

// AgentConfig defines service-level settings that apply across all
// subscriptions, such as the agent instance name and logging verbosity.
type AgentConfig struct {
	Name     string `json:"name"`
	LogLevel string `json:"log_level"`
}

// SubscriptionConfig describes a single ETW subscription request, mapping
// the provider metadata, filtering options, and optional state for that
// subscription.
type SubscriptionConfig struct {
	Name         string   `json:"name"`
	Channel      string   `json:"channel"`
	Provider     string   `json:"provider"`
	ProviderGUID string   `json:"provider_guid"`
	EventIDs     []int    `json:"event_ids"`
	Keywords     []string `json:"keywords"`
	Level        string   `json:"level"`
	Query        string   `json:"query,omitempty"`
	Bookmark     string   `json:"bookmark,omitempty"`
}

// Load reads a JSON configuration file from disk, validates its contents,
// and returns a populated Config structure.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// Validate ensures the configuration contains the minimum required data and
// sets reasonable defaults for optional fields.
func (c *Config) Validate() error {
	if c.Agent.Name == "" {
		c.Agent.Name = "etw-agent"
	}
	if c.Agent.LogLevel == "" {
		c.Agent.LogLevel = "info"
	}
	if len(c.Subscriptions) == 0 {
		return fmt.Errorf("at least one subscription must be defined")
	}

	for i := range c.Subscriptions {
		if err := c.Subscriptions[i].Validate(); err != nil {
			return fmt.Errorf("subscription %d: %w", i, err)
		}
	}

	return nil
}

// Validate ensures the subscription contains the minimum viable data to
// establish an ETW subscription.
func (s *SubscriptionConfig) Validate() error {
	if s.Name == "" {
		return fmt.Errorf("name is required")
	}
	if s.Channel == "" {
		return fmt.Errorf("channel is required")
	}
	if s.ProviderGUID == "" && s.Provider == "" {
		return fmt.Errorf("provider or provider_guid is required")
	}
	if len(s.EventIDs) == 0 && s.Query == "" {
		return fmt.Errorf("either event_ids or query must be defined")
	}
	s.Level = strings.ToLower(strings.TrimSpace(s.Level))
	if s.Level == "" {
		s.Level = "information"
	}
	return nil
}

// ProviderID returns whichever provider identifier (friendly name or GUID)
// should be used when connecting to the ETW provider.
func (s *SubscriptionConfig) ProviderID() string {
	if s.ProviderGUID != "" {
		return s.ProviderGUID
	}
	return s.Provider
}
