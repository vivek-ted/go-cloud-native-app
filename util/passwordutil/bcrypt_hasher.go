// Package passwordutil hashes and verifies passwords.
package passwordutil

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
)

// DefaultCost is ~250ms per hash on a modern CPU: slow enough to resist
// brute force, fast enough for login. Each +1 doubles the time.
const DefaultCost = 12

type bcryptHasher struct {
	cost int
}

// NewBcryptHasher returns the domain.PasswordHasher using bcrypt. bcrypt needs ~4KB of memory
// per hash, so it fits the pod's 64Mi limit (argon2id's recommended 64MB setting would not).
func NewBcryptHasher(cost int) domain.PasswordHasher {
	return &bcryptHasher{cost: cost}
}

// Hash returns the bcrypt hash; the salt is generated and stored inside the hash string.
func (h *bcryptHasher) Hash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), h.cost)
	if err != nil {
		return "", fmt.Errorf("bcrypt hash: %w", err)
	}
	return string(hash), nil
}

// Compare reports whether password matches hash, in constant time.
func (h *bcryptHasher) Compare(hash, password string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, bcrypt.ErrMismatchedHashAndPassword):
		return false, nil
	default:
		return false, fmt.Errorf("bcrypt compare: %w", err)
	}
}
