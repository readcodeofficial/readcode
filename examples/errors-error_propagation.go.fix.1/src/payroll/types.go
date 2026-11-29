package payroll

import "errors"

var (
	ErrAccountClosed = errors.New("payroll: destination account is closed")
	ErrLimitExceeded = errors.New("payroll: daily transfer limit exceeded")
	ErrGatewayDown   = errors.New("payroll: bank gateway unavailable")
)

// Payout is one employee's net pay for the period, in cents.
type Payout struct {
	ID      string
	Account string
	Cents   int64
}

// Gateway sends one payout to the bank.
type Gateway interface {
	Send(p Payout) error
}

// Summary is what the payroll dashboard shows after a run.
type Summary struct {
	Paid      int
	PaidCents int64
	Failed    []string
}
