package pricing

import "fmt"

// Gateway captures a card payment.
type Gateway interface {
	Charge(orderRef string, cents int64) error
}

type Receipt struct {
	OrderRef string
	Totals   Totals
}

type Checkout struct {
	gateway Gateway
	seq     int
}

func NewCheckout(g Gateway) *Checkout {
	return &Checkout{gateway: g}
}

// Charge prices the cart and captures the payment.
func (c *Checkout) Charge(cart Cart) (Receipt, error) {
	if len(cart.Items) == 0 {
		return Receipt{}, ErrEmptyCart
	}
	var t Totals
	for _, it := range cart.Items {
		t.Subtotal += it.UnitCents * int64(it.Qty)
	}
	t.Tax = (t.Subtotal*int64(cart.TaxBP) + 5000) / 10000
	if cart.Coupon != nil {
		t.Discount = t.Subtotal * int64(cart.Coupon.Percent) / 100
	}
	t.Total = t.Subtotal - t.Discount + t.Tax

	c.seq++
	ref := fmt.Sprintf("ord-%04d", c.seq)
	if err := c.gateway.Charge(ref, t.Total); err != nil {
		return Receipt{}, fmt.Errorf("charge %s: %w", ref, err)
	}
	return Receipt{OrderRef: ref, Totals: t}, nil
}
