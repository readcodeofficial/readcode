package outbox

import (
	"errors"
	"sort"
	"sync"
)

var ErrDuplicateOrder = errors.New("outbox: order already exists")

type Order struct {
	ID       string
	Customer string
	Cents    int64
}

// Message is a row of the outbox table: an event waiting to be published.
type Message struct {
	ID        int
	Topic     string
	Key       string
	Payload   string
	Published bool
}

// Store is an in-memory stand-in for a relational database. Atomically runs
// fn as a transaction: its changes become visible only if fn returns nil.
type Store struct {
	mu         sync.Mutex
	orders     map[string]Order
	outbox     []Message
	nextID     int
	failOutbox error
}

func NewStore() *Store {
	return &Store{orders: make(map[string]Order), nextID: 1}
}

// FailOutboxInserts makes every later outbox insert fail with err (nil clears it).
func (s *Store) FailOutboxInserts(err error) {
	s.mu.Lock()
	s.failOutbox = err
	s.mu.Unlock()
}

type Tx struct {
	orders     map[string]Order
	outbox     []Message
	nextID     int
	failOutbox error
}

func (s *Store) Atomically(fn func(tx *Tx) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx := &Tx{
		orders:     make(map[string]Order, len(s.orders)),
		outbox:     append([]Message(nil), s.outbox...),
		nextID:     s.nextID,
		failOutbox: s.failOutbox,
	}
	for id, o := range s.orders {
		tx.orders[id] = o
	}
	if err := fn(tx); err != nil {
		return err
	}
	s.orders, s.outbox, s.nextID = tx.orders, tx.outbox, tx.nextID
	return nil
}

func (tx *Tx) InsertOrder(o Order) error {
	if _, exists := tx.orders[o.ID]; exists {
		return ErrDuplicateOrder
	}
	tx.orders[o.ID] = o
	return nil
}

func (tx *Tx) InsertOutbox(topic, key, payload string) error {
	if tx.failOutbox != nil {
		return tx.failOutbox
	}
	tx.outbox = append(tx.outbox, Message{ID: tx.nextID, Topic: topic, Key: key, Payload: payload})
	tx.nextID++
	return nil
}

func (s *Store) GetOrder(id string) (Order, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.orders[id]
	return o, ok
}

// Pending returns unpublished outbox rows in insertion order.
func (s *Store) Pending() []Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Message
	for _, m := range s.outbox {
		if !m.Published {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Store) MarkPublished(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.outbox {
		if s.outbox[i].ID == id {
			s.outbox[i].Published = true
		}
	}
}
