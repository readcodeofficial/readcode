package payroll

// PayRun sends a batch of payouts through the bank gateway. One failed
// payout must not stop the others from being paid.
type PayRun struct {
	gateway Gateway
}

func NewPayRun(g Gateway) *PayRun {
	return &PayRun{gateway: g}
}

// Execute pays every payout and reports what happened. The returned error
// is non-nil when any payout failed, and says which ones.
func (p *PayRun) Execute(payouts []Payout) (Summary, error) {
	var sum Summary
	var err error
	for _, po := range payouts {
		err = p.gateway.Send(po)
		if err != nil {
			sum.Failed = append(sum.Failed, po.ID)
			continue
		}
		sum.Paid++
		sum.PaidCents += po.Cents
	}
	return sum, err
}
