package ledger

import "errors"

var (
	ErrInsufficient   = errors.New("ledger: insufficient funds")
	ErrUnknownAccount = errors.New("ledger: unknown account")
	ErrBadAmount      = errors.New("ledger: amount must be positive")
	ErrSameAccount    = errors.New("ledger: cannot transfer to the same account")
)

// Journal is the write-ahead log: a transfer is recorded before any balance
// changes, so a crash can be replayed.
type Journal interface {
	Begin(from, to string, cents int64)
}

// NopJournal discards entries.
type NopJournal struct{}

func (NopJournal) Begin(string, string, int64) {}
