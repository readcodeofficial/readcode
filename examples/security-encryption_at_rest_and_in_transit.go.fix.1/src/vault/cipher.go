package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
)

var ErrCiphertextTooShort = errors.New("vault: ciphertext too short")

// Cipher seals and opens records with AES-256-GCM. A sealed blob is the
// nonce followed by the ciphertext and authentication tag.
type Cipher struct {
	aead  cipher.AEAD
	nonce []byte
}

func NewCipher(key []byte) (*Cipher, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("vault: key must be 32 bytes, got %d", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return &Cipher{aead: aead, nonce: nonce}, nil
}

// Seal encrypts plaintext and binds it to aad (which is authenticated but not
// encrypted, and must be presented again to Open).
func (c *Cipher) Seal(plaintext, aad []byte) ([]byte, error) {
	return c.aead.Seal(append([]byte(nil), c.nonce...), c.nonce, plaintext, aad), nil
}

// Open reverses Seal.
func (c *Cipher) Open(blob, aad []byte) ([]byte, error) {
	n := c.aead.NonceSize()
	if len(blob) < n+c.aead.Overhead() {
		return nil, ErrCiphertextTooShort
	}
	plain, err := c.aead.Open(nil, blob[:n], blob[n:], aad)
	if err != nil {
		return nil, fmt.Errorf("vault: cannot decrypt record: %w", err)
	}
	return plain, nil
}
