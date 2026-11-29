package flashsale

import "errors"

var (
	ErrSoldOut     = errors.New("flashsale: not enough units left")
	ErrBadQuantity = errors.New("flashsale: quantity must be positive")
)

// Pricing quotes the unit price in cents for the current stock level: the
// fewer units remain, the more each one costs.
type Pricing interface {
	UnitPrice(remaining int64) int64
}

// Receipt is what a buyer gets back from a successful purchase.
type Receipt struct {
	Customer  string
	Units     int64
	UnitPrice int64
}

func (r Receipt) Total() int64 { return r.Units * r.UnitPrice }
