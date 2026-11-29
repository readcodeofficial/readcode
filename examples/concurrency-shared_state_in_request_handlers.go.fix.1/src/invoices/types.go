package invoices

import (
	"context"
	"errors"
)

var ErrUnknownTenant = errors.New("invoices: unknown tenant")

// Config is the per-tenant billing configuration.
type Config struct {
	Currency string
	Symbol   string
}

type Invoice struct {
	ID    string
	Cents int64
}

// Store is the billing database.
type Store interface {
	Config(ctx context.Context, tenant string) (Config, error)
	Invoices(ctx context.Context, tenant, customer string) ([]Invoice, error)
}
