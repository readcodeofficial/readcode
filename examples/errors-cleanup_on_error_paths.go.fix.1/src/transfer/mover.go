package transfer

import (
	"errors"
	"fmt"
)

var ErrBadQuantity = errors.New("quantity must be positive")

// Move is one stock transfer between two warehouses.
type Move struct {
	From, To, SKU string
	Qty           int
}

type Mover struct {
	Store *Store
}

// Move debits the source and credits the destination atomically.
func (m *Mover) Move(mv Move) error {
	if mv.Qty <= 0 {
		return ErrBadQuantity
	}
	tx := m.Store.Begin()
	if err := tx.Debit(mv.From, mv.SKU, mv.Qty); err != nil {
		return fmt.Errorf("debit %s: %w", mv.From, err)
	}
	if err := tx.Credit(mv.To, mv.SKU, mv.Qty); err != nil {
		return fmt.Errorf("credit %s: %w", mv.To, err)
	}
	return tx.Commit()
}
