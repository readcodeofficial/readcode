package intake

import (
	"context"
	"errors"
)

var (
	ErrClosed  = errors.New("intake: batcher is closed")
	ErrInvalid = errors.New("intake: invalid order")
)

// Validator checks an order against the catalogue service (a network call).
type Validator interface {
	Check(ctx context.Context, id string) error
}

// Sink receives batches of accepted order ids, e.g. a message broker.
type Sink interface {
	Write(ids []string) error
}
