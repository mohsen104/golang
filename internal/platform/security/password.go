// Package security provides low-level cryptographic helpers (password
// hashing) shared by any feature that needs to store or verify credentials.
package security

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// bcryptCost controls the hashing work factor. 12 is a widely used
// production default balancing security and latency.
const bcryptCost = 12

// HashPassword hashes a plaintext password using bcrypt.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", fmt.Errorf("security: failed to hash password: %w", err)
	}
	return string(hash), nil
}

// ComparePassword reports whether the plaintext password matches the given
// bcrypt hash. It returns an error if they do not match.
func ComparePassword(hash, password string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return fmt.Errorf("security: password does not match hash: %w", err)
	}
	return nil
}
