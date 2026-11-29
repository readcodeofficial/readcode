package flashsale

// Snapshot is a point-in-time view of the sale for the marketing dashboard.
type Snapshot struct {
	Sold      int64
	Remaining int64
	Revenue   int64
}

// Snapshot reads the three counters. They are read one after another, so a
// snapshot taken during heavy traffic can be slightly skewed.
func (s *Sale) Snapshot() Snapshot {
	return Snapshot{Sold: s.Sold(), Remaining: s.Remaining(), Revenue: s.Revenue()}
}

// PercentSold is the share of the original stock that has been sold.
func (sn Snapshot) PercentSold() float64 {
	total := sn.Sold + sn.Remaining
	if total == 0 {
		return 0
	}
	return 100 * float64(sn.Sold) / float64(total)
}

// AverageUnitPrice is revenue per unit sold, in cents.
func (sn Snapshot) AverageUnitPrice() int64 {
	if sn.Sold == 0 {
		return 0
	}
	return sn.Revenue / sn.Sold
}
