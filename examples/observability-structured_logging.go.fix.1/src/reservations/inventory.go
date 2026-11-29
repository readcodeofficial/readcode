package reservations

import (
	"errors"
	"fmt"
	"sync"
)

var (
	ErrSoldOut     = errors.New("sold out")
	ErrNoSuchBooking = errors.New("no such reservation")
)

// Inventory tracks how many rooms of each type are free.
type Inventory struct {
	mu    sync.Mutex
	free  map[string]int
	taken map[string]string
	seq   int
}

func NewInventory(free map[string]int) *Inventory {
	return &Inventory{free: free, taken: map[string]string{}}
}

func (i *Inventory) Take(roomType string, nights int) (string, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if nights <= 0 {
		return "", fmt.Errorf("invalid stay of %d nights", nights)
	}
	if i.free[roomType] == 0 {
		return "", fmt.Errorf("%s: %w", roomType, ErrSoldOut)
	}
	i.free[roomType]--
	i.seq++
	id := fmt.Sprintf("R-%04d", i.seq)
	i.taken[id] = roomType
	return id, nil
}

func (i *Inventory) Release(id string) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	roomType, ok := i.taken[id]
	if !ok {
		return ErrNoSuchBooking
	}
	delete(i.taken, id)
	i.free[roomType]++
	return nil
}

func (i *Inventory) Free(roomType string) int {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.free[roomType]
}
