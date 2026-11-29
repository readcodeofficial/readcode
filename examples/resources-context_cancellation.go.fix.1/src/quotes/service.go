package quotes

import (
	"context"
	"time"
)

// Service is what the checkout page calls.
type Service struct {
	Agg          *Aggregator
	Timeout      time.Duration
	SurchargePct int
}

// QuoteFor returns the first carrier quote with the handling surcharge added.
func (s *Service) QuoteFor(ctx context.Context, p Parcel) (Quote, error) {
	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()
	q, err := s.Agg.First(ctx, p)
	if err != nil {
		return Quote{}, err
	}
	q.Cents += q.Cents * s.SurchargePct / 100
	return q, nil
}
