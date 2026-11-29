package kv

import (
	"fmt"

	"exercise/src/replog"
)

type Store struct {
	data    map[string]string
	applied uint64
}

func New() *Store { return &Store{data: map[string]string{}} }

// Apply executes the command at the given log index, strictly in order.
func (s *Store) Apply(index uint64, cmd replog.Command) error {
	if index != s.applied+1 {
		return fmt.Errorf("kv: applied index %d, got %d", s.applied, index)
	}
	switch cmd.Op {
	case "put":
		s.data[cmd.Key] = cmd.Value
	case "delete":
		delete(s.data, cmd.Key)
	case "noop":
	default:
		return fmt.Errorf("kv: unknown op %q", cmd.Op)
	}
	s.applied = index
	return nil
}

func (s *Store) Get(key string) (string, bool) { v, ok := s.data[key]; return v, ok }
