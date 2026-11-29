package config

import (
	"encoding/json"
	"fmt"
)

// Load builds the effective configuration: built-in defaults, then the JSON
// file (if any), then environment overrides. The result is validated.
func Load(file []byte, env map[string]string) (Config, error) {
	var cfg Config
	if len(file) > 0 {
		if err := json.Unmarshal(file, &cfg); err != nil {
			return Config{}, fmt.Errorf("parse config file: %w", err)
		}
	}
	applyDefaults(&cfg)
	if err := applyEnv(&cfg, env); err != nil {
		return Config{}, err
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func applyDefaults(c *Config) {
	d := Defaults()
	if c.Endpoint == "" {
		c.Endpoint = d.Endpoint
	}
	if c.TimeoutSeconds == 0 {
		c.TimeoutSeconds = d.TimeoutSeconds
	}
	if c.MaxRetries == 0 {
		c.MaxRetries = d.MaxRetries
	}
	if c.BatchSize == 0 {
		c.BatchSize = d.BatchSize
	}
}
