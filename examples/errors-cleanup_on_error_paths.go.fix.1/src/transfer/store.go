package transfer

import (
	"errors"
	"sync"
)

var (
	ErrLocked           = errors.New("warehouse locked by another transaction")
	ErrInsufficient     = errors.New("insufficient stock")
	ErrUnknownWarehouse = errors.New("unknown warehouse")
	ErrDone             = errors.New("transaction already finished")
)

// Store is an in-memory stock database. A transaction locks every warehouse
// it touches until it commits or rolls back.
type Store struct {
	mu    sync.Mutex
	stock map[string]map[string]int
	locks map[string]*Tx
	open  int
}

func NewStore(stock map[string]map[string]int) *Store {
	return &Store{stock: stock, locks: map[string]*Tx{}}
}

func (s *Store) Begin() *Tx {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.open++
	return &Tx{s: s, delta: map[[2]string]int{}}
}

// OpenTx is the number of transactions that were begun and not finished.
func (s *Store) OpenTx() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.open
}

func (s *Store) Quantity(warehouse, sku string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stock[warehouse][sku]
}

type Tx struct {
	s     *Store
	delta map[[2]string]int
	held  []string
	done  bool
}

func (t *Tx) lock(warehouse string) error {
	t.s.mu.Lock()
	defer t.s.mu.Unlock()
	if _, ok := t.s.stock[warehouse]; !ok {
		return ErrUnknownWarehouse
	}
	if owner := t.s.locks[warehouse]; owner != nil && owner != t {
		return ErrLocked
	}
	if t.s.locks[warehouse] == nil {
		t.s.locks[warehouse] = t
		t.held = append(t.held, warehouse)
	}
	return nil
}

func (t *Tx) Debit(warehouse, sku string, qty int) error {
	if err := t.lock(warehouse); err != nil {
		return err
	}
	t.s.mu.Lock()
	defer t.s.mu.Unlock()
	k := [2]string{warehouse, sku}
	if t.s.stock[warehouse][sku]+t.delta[k] < qty {
		return ErrInsufficient
	}
	t.delta[k] -= qty
	return nil
}

func (t *Tx) Credit(warehouse, sku string, qty int) error {
	if err := t.lock(warehouse); err != nil {
		return err
	}
	t.s.mu.Lock()
	defer t.s.mu.Unlock()
	t.delta[[2]string{warehouse, sku}] += qty
	return nil
}

func (t *Tx) Commit() error {
	t.s.mu.Lock()
	defer t.s.mu.Unlock()
	if t.done {
		return ErrDone
	}
	for k, d := range t.delta {
		t.s.stock[k[0]][k[1]] += d
	}
	t.finish()
	return nil
}

// Rollback discards the transaction. Calling it after Commit does nothing.
func (t *Tx) Rollback() error {
	t.s.mu.Lock()
	defer t.s.mu.Unlock()
	if t.done {
		return nil
	}
	t.finish()
	return nil
}

func (t *Tx) finish() {
	for _, w := range t.held {
		delete(t.s.locks, w)
	}
	t.done = true
	t.s.open--
}
