package outbox

import (
	"encoding/json"
	"errors"
)

var ErrInvalidOrder = errors.New("outbox: order needs an id, a customer and a positive amount")

// OrderService records orders. Downstream services (inventory, invoicing)
// learn about them from the orders.placed events that the Relay publishes.
type OrderService struct {
	store *Store
}

func NewOrderService(store *Store) *OrderService {
	return &OrderService{store: store}
}

type orderPlaced struct {
	OrderID  string `json:"orderId"`
	Customer string `json:"customer"`
	Cents    int64  `json:"cents"`
}

// PlaceOrder saves the order and queues its orders.placed event.
func (s *OrderService) PlaceOrder(id, customer string, cents int64) error {
	if id == "" || customer == "" || cents <= 0 {
		return ErrInvalidOrder
	}
	payload, err := json.Marshal(orderPlaced{OrderID: id, Customer: customer, Cents: cents})
	if err != nil {
		return err
	}
	if err := s.store.Atomically(func(tx *Tx) error {
		return tx.InsertOrder(Order{ID: id, Customer: customer, Cents: cents})
	}); err != nil {
		return err
	}
	return s.store.Atomically(func(tx *Tx) error {
		return tx.InsertOutbox("orders.placed", id, string(payload))
	})
}
