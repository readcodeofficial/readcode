package payroll

import (
	"fmt"
	"strings"
)

func (s Summary) String() string {
	failed := "none"
	if len(s.Failed) > 0 {
		failed = strings.Join(s.Failed, ",")
	}
	return fmt.Sprintf("paid=%d total=%d.%02d failed=%s", s.Paid, s.PaidCents/100, s.PaidCents%100, failed)
}

// Complete reports whether every payout in the run was sent.
func (s Summary) Complete() bool { return len(s.Failed) == 0 }

// Attempted is the number of payouts the run tried to send.
func (s Summary) Attempted() int { return s.Paid + len(s.Failed) }

// FailureRate is the share of attempted payouts that failed, from 0 to 1.
func (s Summary) FailureRate() float64 {
	if s.Attempted() == 0 {
		return 0
	}
	return float64(len(s.Failed)) / float64(s.Attempted())
}
