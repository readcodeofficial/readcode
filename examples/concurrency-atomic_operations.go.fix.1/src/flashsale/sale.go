package flashsale

import (
	"fmt"
	"sync/atomic"
)

// Sale sells a fixed number of units. The counters are atomics so that buyers
// never wait for each other.
type Sale struct {
	pricing Pricing
	stock   atomic.Int64
	sold    atomic.Int64
	revenue atomic.Int64
}

func NewSale(units int64, pricing Pricing) *Sale {
	s := &Sale{pricing: pricing}
	s.stock.Store(units)
	return s
}

// Buy takes n units for the customer at the price of the current tier.
func (s *Sale) Buy(customer string, n int64) (Receipt, error) {
	if n <= 0 {
		return Receipt{}, ErrBadQuantity
	}
	remaining := s.stock.Load()
	if remaining < n {
		return Receipt{}, ErrSoldOut
	}
	price := s.pricing.UnitPrice(remaining)
	s.stock.Store(remaining - n)
	s.sold.Add(n)
	s.revenue.Add(price * n)
	return Receipt{Customer: customer, Units: n, UnitPrice: price}, nil
}

func (s *Sale) Remaining() int64 { return s.stock.Load() }
func (s *Sale) Sold() int64      { return s.sold.Load() }
func (s *Sale) Revenue() int64   { return s.revenue.Load() }

// Summary is a one-line status for the ops dashboard.
func (s *Sale) Summary() string {
	return fmt.Sprintf("sold=%d remaining=%d revenue=%d", s.Sold(), s.Remaining(), s.Revenue())
}
