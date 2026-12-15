package security

import (
	"crypto/aes"
	"crypto/cipher"
	"fmt"
)

// AESGCM encrypts secrets that must be read back, under the master key.
type AESGCM struct {
	aead cipher.AEAD
}

// NewAESGCM returns a cipher for an AES key.
func NewAESGCM(key []byte) (*AESGCM, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, fmt.Errorf("create gcm: %w", err)
	}
	return &AESGCM{aead: aead}, nil
}

// Encrypt seals plain for owner. The result starts with its random nonce.
func (a *AESGCM) Encrypt(plain, owner string) ([]byte, error) {
	return a.aead.Seal(nil, nil, []byte(plain), []byte(owner)), nil
}

// Decrypt opens what Encrypt sealed for the same owner, so that a ciphertext copied to
// another User's row is useless.
func (a *AESGCM) Decrypt(sealed []byte, owner string) (string, error) {
	plain, err := a.aead.Open(nil, nil, sealed, []byte(owner))
	if err != nil {
		return "", fmt.Errorf("decrypt: %w", err)
	}
	return string(plain), nil
}
