package quotes

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
)

// Aggregator asks all carriers at once and returns the first usable quote.
type Aggregator struct {
	Carriers []Carrier

	active atomic.Int64
}

// Active is the number of carrier lookups still running.
func (a *Aggregator) Active() int { return int(a.active.Load()) }

type result struct {
	q   Quote
	err error
}

func (a *Aggregator) First(ctx context.Context, p Parcel) (Quote, error) {
	if len(a.Carriers) == 0 {
		return Quote{}, errors.New("no carriers configured")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make(chan result)
	for _, c := range a.Carriers {
		a.active.Add(1)
		go func() {
			defer a.active.Add(-1)
			q, err := c.Quote(ctx, p)
			if err != nil {
				err = fmt.Errorf("%s: %w", c.Name(), err)
			}
			results <- result{q, err}
		}()
	}

	var errs []error
	for range a.Carriers {
		select {
		case r := <-results:
			if r.err == nil {
				return r.q, nil
			}
			errs = append(errs, r.err)
		case <-ctx.Done():
			return Quote{}, ctx.Err()
		}
	}
	return Quote{}, errors.Join(errs...)
}
