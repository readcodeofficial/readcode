package invoices

import "context"

// MemoryStore is an in-memory Store for tests and local development.
type MemoryStore struct {
	configs  map[string]Config
	invoices map[string][]Invoice // keyed by tenant + "/" + customer
}

func NewMemoryStore(configs map[string]Config, invoices map[string][]Invoice) *MemoryStore {
	return &MemoryStore{configs: configs, invoices: invoices}
}

func (m *MemoryStore) Config(ctx context.Context, tenant string) (Config, error) {
	cfg, ok := m.configs[tenant]
	if !ok {
		return Config{}, ErrUnknownTenant
	}
	return cfg, nil
}

func (m *MemoryStore) Invoices(ctx context.Context, tenant, customer string) ([]Invoice, error) {
	return m.invoices[tenant+"/"+customer], nil
}
