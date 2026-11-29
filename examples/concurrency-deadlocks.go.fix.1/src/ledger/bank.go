package ledger

import "sync"

type account struct {
	mu      sync.Mutex
	balance int64
}

// Bank holds in-memory accounts. Every account has its own mutex so that
// unrelated transfers run in parallel.
type Bank struct {
	accounts map[string]*account
	journal  Journal
}

func NewBank(balances map[string]int64, journal Journal) *Bank {
	accounts := make(map[string]*account, len(balances))
	for id, cents := range balances {
		accounts[id] = &account{balance: cents}
	}
	return &Bank{accounts: accounts, journal: journal}
}

// Balance returns the balance of an account in cents.
func (b *Bank) Balance(id string) (int64, error) {
	acc, ok := b.accounts[id]
	if !ok {
		return 0, ErrUnknownAccount
	}
	acc.mu.Lock()
	defer acc.mu.Unlock()
	return acc.balance, nil
}

// Transfer moves cents between two accounts atomically.
func (b *Bank) Transfer(fromID, toID string, cents int64) error {
	if cents <= 0 {
		return ErrBadAmount
	}
	if fromID == toID {
		return ErrSameAccount
	}
	from, okFrom := b.accounts[fromID]
	to, okTo := b.accounts[toID]
	if !okFrom || !okTo {
		return ErrUnknownAccount
	}

	from.mu.Lock()
	defer from.mu.Unlock()
	b.journal.Begin(fromID, toID, cents)
	to.mu.Lock()
	defer to.mu.Unlock()

	if from.balance < cents {
		return ErrInsufficient
	}
	from.balance -= cents
	to.balance += cents
	return nil
}
