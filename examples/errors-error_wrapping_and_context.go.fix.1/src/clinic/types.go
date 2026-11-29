package clinic

import (
	"errors"
	"time"
)

var (
	ErrNotFound = errors.New("not found")
	ErrTooLate  = errors.New("too close to the appointment")
	ErrBadTime  = errors.New("new time is in the past")
)

type Booking struct {
	ID      string
	Patient string
	Start   time.Time
}

// Repo is the bookings table.
type Repo interface {
	Get(id string) (Booking, error)
	Put(b Booking) error
	Delete(id string) error
}

type Clock interface {
	Now() time.Time
}
