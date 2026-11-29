package webhook

import (
	"errors"
	"fmt"
	"sync"
)

var ErrUnknownType = errors.New("unknown event type")

type Line struct {
	SKU   string `json:"sku"`
	Cents int    `json:"cents"`
}

// Event is a payment provider notification.
type Event struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Lines []Line `json:"lines"`
}

// Ledger records the money movements caused by events.
type Ledger struct {
	mu      sync.Mutex
	entries []string
}

func (l *Ledger) add(s string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, s)
}

func (l *Ledger) Entries() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.entries...)
}

type Processor struct {
	Ledger *Ledger
}

func (p *Processor) Handle(ev Event) error {
	switch ev.Type {
	case "charge":
		total := 0
		for _, l := range ev.Lines {
			total += l.Cents
		}
		p.Ledger.add(fmt.Sprintf("charge %s %d", ev.ID, total))
		return nil
	case "refund":
		first := ev.Lines[0]
		p.Ledger.add(fmt.Sprintf("refund %s %s %d", ev.ID, first.SKU, first.Cents))
		return nil
	}
	return fmt.Errorf("%w: %q", ErrUnknownType, ev.Type)
}
