package gateway

import (
	"encoding/json"
	"errors"
	"fmt"
)

// Config holds the SMS gateway account settings.
type Config struct {
	Endpoint   string `json:"endpoint"`
	AccountID  string `json:"account_id"`
	AuthToken  Secret `json:"auth_token"`
	WebhookKey Secret `json:"webhook_key"`
}

var ErrIncompleteConfig = errors.New("gateway config incomplete")

func LoadConfig(raw []byte) (Config, error) {
	var c Config
	if err := json.Unmarshal(raw, &c); err != nil {
		return Config{}, fmt.Errorf("parse gateway config: %w", err)
	}
	if c.Endpoint == "" || c.AccountID == "" || c.AuthToken == "" || c.WebhookKey == "" {
		return Config{}, fmt.Errorf("%w: account %q", ErrIncompleteConfig, c.AccountID)
	}
	return c, nil
}
