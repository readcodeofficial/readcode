package vault

import (
	"encoding/base64"
	"errors"
	"fmt"
	"sync"
)

var ErrNotFound = errors.New("vault: record not found")

// Store keeps encrypted payment-method tokens by record ID. What it holds is
// what would be written to disk: the plaintext token never is.
type Store struct {
	mu     sync.Mutex
	cipher *Cipher
	rows   map[string]string
}

func NewStore(c *Cipher) *Store {
	return &Store{cipher: c, rows: make(map[string]string)}
}

// Put encrypts token for the given record. The record ID is bound to the
// ciphertext so a blob copied to another record will not decrypt there.
func (s *Store) Put(recordID, token string) error {
	blob, err := s.cipher.Seal([]byte(token), []byte(recordID))
	if err != nil {
		return fmt.Errorf("vault: seal %s: %w", recordID, err)
	}
	s.mu.Lock()
	s.rows[recordID] = base64.StdEncoding.EncodeToString(blob)
	s.mu.Unlock()
	return nil
}

func (s *Store) Get(recordID string) (string, error) {
	s.mu.Lock()
	row, ok := s.rows[recordID]
	s.mu.Unlock()
	if !ok {
		return "", ErrNotFound
	}
	blob, err := base64.StdEncoding.DecodeString(row)
	if err != nil {
		return "", fmt.Errorf("vault: corrupt row %s: %w", recordID, err)
	}
	plain, err := s.cipher.Open(blob, []byte(recordID))
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// RawRow returns the stored (encrypted, base64) form of a record, as an
// operator with database access would see it.
func (s *Store) RawRow(recordID string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rows[recordID]
}

// Replace overwrites a stored row directly, as a database admin or an
// attacker with write access could.
func (s *Store) Replace(recordID, row string) {
	s.mu.Lock()
	s.rows[recordID] = row
	s.mu.Unlock()
}
