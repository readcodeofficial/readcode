package ledger

import (
	"fmt"
	"sort"
	"strings"
)

// IDs returns all account ids in sorted order.
func (b *Bank) IDs() []string {
	ids := make([]string, 0, len(b.accounts))
	for id := range b.accounts {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Total is the sum of all balances; it must stay constant across transfers.
func Total(b *Bank) int64 {
	var sum int64
	for _, id := range b.IDs() {
		cents, _ := b.Balance(id)
		sum += cents
	}
	return sum
}

// Statement prints one line per account, sorted by id.
func Statement(b *Bank) string {
	var sb strings.Builder
	for _, id := range b.IDs() {
		cents, _ := b.Balance(id)
		fmt.Fprintf(&sb, "%s: %d.%02d\n", id, cents/100, cents%100)
	}
	return sb.String()
}
