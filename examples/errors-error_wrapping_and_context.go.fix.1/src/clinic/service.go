package clinic

import (
	"fmt"
	"time"
)

// Service implements the booking rules: a booking can only be changed while
// there is still minNotice left before it starts.
type Service struct {
	repo      Repo
	clock     Clock
	minNotice time.Duration
}

func NewService(repo Repo, clock Clock, minNotice time.Duration) *Service {
	return &Service{repo: repo, clock: clock, minNotice: minNotice}
}

func (s *Service) tooLate(b Booking) bool {
	return !s.clock.Now().Before(b.Start.Add(-s.minNotice))
}

// Cancel deletes a booking.
func (s *Service) Cancel(id string) error {
	b, err := s.repo.Get(id)
	if err != nil {
		return fmt.Errorf("cancel booking %s: %v", id, err)
	}
	if s.tooLate(b) {
		return fmt.Errorf("cancel booking %s: %w", id, ErrTooLate)
	}
	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("cancel booking %s: %w", id, err)
	}
	return nil
}

// Reschedule moves a booking to a new start time.
func (s *Service) Reschedule(id string, start time.Time) error {
	b, err := s.repo.Get(id)
	if err != nil {
		return fmt.Errorf("reschedule booking %s: %w", id, err)
	}
	if s.tooLate(b) {
		return fmt.Errorf("reschedule booking %s: %w", id, ErrTooLate)
	}
	if !start.After(s.clock.Now()) {
		return fmt.Errorf("reschedule booking %s: %w", id, ErrBadTime)
	}
	b.Start = start
	if err := s.repo.Put(b); err != nil {
		return fmt.Errorf("reschedule booking %s: %w", id, err)
	}
	return nil
}
