package clinic

import "fmt"

// RepoError says which repository operation failed and for which booking.
type RepoError struct {
	Op  string
	ID  string
	Err error
}

func (e *RepoError) Error() string { return fmt.Sprintf("repo %s %s: %v", e.Op, e.ID, e.Err) }
func (e *RepoError) Unwrap() error { return e.Err }

// MemoryRepo is an in-memory Repo.
type MemoryRepo struct {
	rows map[string]Booking
}

func NewMemoryRepo(bookings ...Booking) *MemoryRepo {
	m := &MemoryRepo{rows: make(map[string]Booking)}
	for _, b := range bookings {
		m.rows[b.ID] = b
	}
	return m
}

func (m *MemoryRepo) Get(id string) (Booking, error) {
	b, ok := m.rows[id]
	if !ok {
		return Booking{}, &RepoError{Op: "get", ID: id, Err: ErrNotFound}
	}
	return b, nil
}

func (m *MemoryRepo) Put(b Booking) error {
	if _, ok := m.rows[b.ID]; !ok {
		return &RepoError{Op: "put", ID: b.ID, Err: ErrNotFound}
	}
	m.rows[b.ID] = b
	return nil
}

func (m *MemoryRepo) Delete(id string) error {
	if _, ok := m.rows[id]; !ok {
		return &RepoError{Op: "delete", ID: id, Err: ErrNotFound}
	}
	delete(m.rows, id)
	return nil
}
