package pricing

// Totals is every amount shown to the customer, in cents.
type Totals struct {
	Subtotal int64
	Discount int64
	Tax      int64
	Total    int64
}

// Quote prices a cart. The discount comes off the subtotal first and tax is
// charged on what remains, rounded to the nearest cent (halves up).
func Quote(cart Cart) (Totals, error) {
	if len(cart.Items) == 0 {
		return Totals{}, ErrEmptyCart
	}
	var t Totals
	for _, it := range cart.Items {
		t.Subtotal += it.UnitCents * int64(it.Qty)
	}
	if cart.Coupon != nil {
		t.Discount = t.Subtotal * int64(cart.Coupon.Percent) / 100
	}
	taxable := t.Subtotal - t.Discount
	t.Tax = (taxable*int64(cart.TaxBP) + 5000) / 10000
	t.Total = taxable + t.Tax
	return t, nil
}
