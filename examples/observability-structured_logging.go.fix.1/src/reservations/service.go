package reservations

import (
	"context"
	"fmt"
	"log/slog"
)

type Request struct {
	GuestID  string
	RoomType string
	Nights   int
}

type Reservation struct {
	ID       string
	GuestID  string
	RoomType string
	Nights   int
}

type Service struct {
	log *slog.Logger
	inv *Inventory
}

func NewService(log *slog.Logger, inv *Inventory) *Service {
	return &Service{log: log, inv: inv}
}

func (s *Service) Reserve(ctx context.Context, req Request) (Reservation, error) {
	log := s.log
	log.With("guest_id", req.GuestID, "room_type", req.RoomType)

	log.Info("reservation requested", "nights", req.Nights)
	id, err := s.inv.Take(req.RoomType, req.Nights)
	if err != nil {
		log.Error("no availability", "err", err)
		return Reservation{}, err
	}
	log.Info("reserved", "reservation_id", id)
	return Reservation{ID: id, GuestID: req.GuestID, RoomType: req.RoomType, Nights: req.Nights}, nil
}

func (s *Service) Cancel(ctx context.Context, r Reservation) error {
	log := s.log.With("guest_id", r.GuestID, "room_type", r.RoomType, "reservation_id", r.ID)
	if err := s.inv.Release(r.ID); err != nil {
		log.Error("cancel failed", "err", err)
		return fmt.Errorf("cancel %s: %w", r.ID, err)
	}
	log.Info("cancelled")
	return nil
}
