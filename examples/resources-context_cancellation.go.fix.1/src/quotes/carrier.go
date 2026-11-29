package quotes

import "context"

// Parcel is what the customer is shipping.
type Parcel struct {
	WeightGrams int
	Destination string
}

// Quote is one carrier's price for a parcel.
type Quote struct {
	Carrier string
	Cents   int
}

// Carrier is a remote shipping rate API.
type Carrier interface {
	Name() string
	Quote(ctx context.Context, p Parcel) (Quote, error)
}
