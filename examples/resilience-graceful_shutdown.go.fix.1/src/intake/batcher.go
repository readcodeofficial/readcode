package intake

import "sync"

// Batcher collects accepted orders in memory and hands them to the sink when
// it is closed. After Close it refuses new orders.
type Batcher struct {
	mu      sync.Mutex
	sink    Sink
	pending []string
	closed  bool
}

func NewBatcher(sink Sink) *Batcher {
	return &Batcher{sink: sink}
}

func (b *Batcher) Add(id string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return ErrClosed
	}
	b.pending = append(b.pending, id)
	return nil
}

// Close flushes everything accepted so far.
func (b *Batcher) Close() error {
	b.mu.Lock()
	b.closed = true
	ids := b.pending
	b.pending = nil
	b.mu.Unlock()
	if len(ids) == 0 {
		return nil
	}
	return b.sink.Write(ids)
}
