package pricing

import "fmt"

// FormatCents renders an amount in cents as dollars, e.g. 5520 -> "$55.20".
func FormatCents(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s$%d.%02d", sign, cents/100, cents%100)
}

// Summary is the one-line text shown on the order confirmation page.
func (r Receipt) Summary() string {
	if r.Totals.Discount > 0 {
		return fmt.Sprintf("%s: %s (saved %s)", r.OrderRef, FormatCents(r.Totals.Total), FormatCents(r.Totals.Discount))
	}
	return fmt.Sprintf("%s: %s", r.OrderRef, FormatCents(r.Totals.Total))
}
