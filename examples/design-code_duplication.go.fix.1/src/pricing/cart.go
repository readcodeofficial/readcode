package pricing

import "errors"

var ErrEmptyCart = errors.New("cart is empty")

type Line struct {
	SKU       string
	UnitCents int64
	Qty       int
}

// Coupon takes Percent off the subtotal (whole percents, rounded down).
type Coupon struct {
	Code    string
	Percent int
}

type Cart struct {
	Items  []Line
	Coupon *Coupon
	TaxBP  int // sales tax in basis points, 825 = 8.25%
}
