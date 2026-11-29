package config

import "fmt"

// Sender posts one body to an endpoint.
type Sender func(endpoint string, body []byte) error

// Dispatcher delivers webhook bodies using a loaded Config.
type Dispatcher struct {
	cfg  Config
	send Sender
}

func NewDispatcher(cfg Config, send Sender) *Dispatcher {
	return &Dispatcher{cfg: cfg, send: send}
}

// Deliver sends body, retrying up to cfg.MaxRetries times after the first
// attempt, and reports how many attempts were made.
func (d *Dispatcher) Deliver(body []byte) (int, error) {
	attempts := 0
	for {
		attempts++
		err := d.send(d.cfg.Endpoint, body)
		if err == nil {
			return attempts, nil
		}
		if attempts > d.cfg.MaxRetries {
			return attempts, fmt.Errorf("giving up after %d attempts: %w", attempts, err)
		}
	}
}
