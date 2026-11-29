package config

import (
	"errors"
	"fmt"
	"time"
)

// Config controls how outbound webhooks are delivered.
type Config struct {
	Endpoint       string `json:"endpoint"`
	TimeoutSeconds int    `json:"timeoutSeconds"`
	MaxRetries     int    `json:"maxRetries"`
	BatchSize      int    `json:"batchSize"`
	SignPayloads   bool   `json:"signPayloads"`
}

// Defaults is the configuration used when nothing is overridden.
func Defaults() Config {
	return Config{
		Endpoint:       "https://hooks.example.com/ingest",
		TimeoutSeconds: 10,
		MaxRetries:     3,
		BatchSize:      50,
		SignPayloads:   true,
	}
}

func (c Config) Timeout() time.Duration {
	return time.Duration(c.TimeoutSeconds) * time.Second
}

func (c Config) Validate() error {
	if c.Endpoint == "" {
		return errors.New("endpoint must not be empty")
	}
	if c.TimeoutSeconds <= 0 {
		return fmt.Errorf("timeoutSeconds must be positive, got %d", c.TimeoutSeconds)
	}
	if c.MaxRetries < 0 || c.MaxRetries > 10 {
		return fmt.Errorf("maxRetries must be between 0 and 10, got %d", c.MaxRetries)
	}
	if c.BatchSize < 1 || c.BatchSize > 500 {
		return fmt.Errorf("batchSize must be between 1 and 500, got %d", c.BatchSize)
	}
	return nil
}
