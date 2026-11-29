package invoices

import "fmt"

// FormatMoney renders minor units with the tenant's currency symbol.
func FormatMoney(cents int64, cfg Config) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s%s%d.%02d", sign, cfg.Symbol, cents/100, cents%100)
}
