package outbox

import "fmt"

// Publisher hands an event to the message broker.
type Publisher interface {
	Publish(topic, key, payload string) error
}

// Relay forwards pending outbox rows to the broker. A row is marked published
// only after the broker accepted it, and the relay stops at the first failure
// so events for one key never overtake each other.
type Relay struct {
	store *Store
	pub   Publisher
}

func NewRelay(store *Store, pub Publisher) *Relay {
	return &Relay{store: store, pub: pub}
}

// Flush publishes everything pending and reports how many rows were sent.
func (r *Relay) Flush() (int, error) {
	sent := 0
	for _, m := range r.store.Pending() {
		if err := r.pub.Publish(m.Topic, m.Key, m.Payload); err != nil {
			return sent, fmt.Errorf("publish message %d: %w", m.ID, err)
		}
		r.store.MarkPublished(m.ID)
		sent++
	}
	return sent, nil
}
