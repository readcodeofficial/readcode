package flashsale

// Tier applies while at most AtMost units remain.
type Tier struct {
	AtMost int64
	Cents  int64
}

// TieredPricing charges the price of the first tier (in ascending AtMost
// order) that covers the remaining stock, and Base otherwise.
type TieredPricing struct {
	Base  int64
	Tiers []Tier
}

func (p TieredPricing) UnitPrice(remaining int64) int64 {
	for _, t := range p.Tiers {
		if remaining <= t.AtMost {
			return t.Cents
		}
	}
	return p.Base
}
