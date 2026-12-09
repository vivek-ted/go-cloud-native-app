package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// AccessToken is a signed token handed to the client after login.
type AccessToken struct {
	Value     string
	ExpiresAt time.Time
}

// TokenClaims is the verified content of an access token.
type TokenClaims struct {
	UserID    uuid.UUID
	TokenID   string // the JWT "jti": unique per token, used to revoke it on logout
	ExpiresAt time.Time
}

// TokenManager issues and verifies signed access tokens.
type TokenManager interface {
	Issue(userID uuid.UUID) (AccessToken, error)
	// Verify returns an error wrapping ErrUnauthenticated for any invalid, tampered or expired token.
	Verify(token string) (TokenClaims, error)
}

// TokenDenylist remembers revoked tokens until they would have expired anyway.
type TokenDenylist interface {
	Revoke(ctx context.Context, tokenID string, ttl time.Duration) error
	IsRevoked(ctx context.Context, tokenID string) (bool, error)
}

// AuthenticateUsecase verifies the access token on protected requests.
type AuthenticateUsecase interface {
	// Authenticate returns an error wrapping ErrUnauthenticated for any token that must be rejected.
	Authenticate(ctx context.Context, token string) (TokenClaims, error)
}
