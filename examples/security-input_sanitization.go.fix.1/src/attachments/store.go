package attachments

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

var (
	ErrOutsideRoot = errors.New("path escapes the attachments directory")
	ErrEmptyName   = errors.New("empty attachment name")
)

// Store reads and writes ticket attachments below a root directory.
type Store struct {
	root string
	fs   FS
}

func NewStore(root string, fs FS) *Store {
	return &Store{root: filepath.Clean(root), fs: fs}
}

// Resolve maps a client-supplied attachment name to a path under the root.
func (s *Store) Resolve(name string) (string, error) {
	if strings.TrimSpace(name) == "" {
		return "", ErrEmptyName
	}
	p := filepath.Join(s.root, name)
	if !strings.HasPrefix(p, s.root) {
		return "", fmt.Errorf("%q: %w", name, ErrOutsideRoot)
	}
	return p, nil
}

func (s *Store) Open(name string) ([]byte, error) {
	p, err := s.Resolve(name)
	if err != nil {
		return nil, err
	}
	return s.fs.ReadFile(p)
}

func (s *Store) Save(name string, data []byte) error {
	p, err := s.Resolve(name)
	if err != nil {
		return err
	}
	return s.fs.WriteFile(p, data)
}
