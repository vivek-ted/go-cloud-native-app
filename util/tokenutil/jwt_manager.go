// Package tokenutil issues and verifies JWT access tokens.
package tokenutil

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
)

// Issuer is written into the "iss" claim and required on verification.
const Issuer = "go-cloud-native-app"

type jwtManager struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
	parser *jwt.Parser
}

// NewJWTManager returns the domain.TokenManager using HS256. now is injectable so expiry is testable.
func NewJWTManager(secret []byte, ttl time.Duration, now func() time.Time) domain.TokenManager {
	return &jwtManager{
		secret: secret,
		ttl:    ttl,
		now:    now,
		parser: jwt.NewParser(
			// Accept only HS256: blocks the "alg: none" and algorithm-confusion attacks.
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			jwt.WithIssuer(Issuer),
			jwt.WithExpirationRequired(),
			jwt.WithIssuedAt(),
			jwt.WithTimeFunc(now),
		),
	}
}

// Issue creates a signed token for the user with a unique ID ("jti") for revocation.
func (m *jwtManager) Issue(userID uuid.UUID) (domain.AccessToken, error) {
	issuedAt := m.now()

	claims := jwt.RegisteredClaims{
		Issuer:    Issuer,
		Subject:   userID.String(),
		ID:        uuid.NewString(),
		IssuedAt:  jwt.NewNumericDate(issuedAt),
		ExpiresAt: jwt.NewNumericDate(issuedAt.Add(m.ttl)),
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		return domain.AccessToken{}, fmt.Errorf("sign jwt: %w", err)
	}

	// Report the expiry as encoded in the token (whole seconds), not the sub-second original.
	return domain.AccessToken{Value: signed, ExpiresAt: claims.ExpiresAt.Time}, nil
}

// Verify checks signature, algorithm, issuer and expiry, and extracts the claims.
func (m *jwtManager) Verify(token string) (domain.TokenClaims, error) {
	var claims jwt.RegisteredClaims
	if _, err := m.parser.ParseWithClaims(token, &claims, m.signingKey); err != nil {
		return domain.TokenClaims{}, fmt.Errorf("%w: %w", domain.ErrUnauthenticated, err)
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return domain.TokenClaims{}, fmt.Errorf("%w: invalid subject", domain.ErrUnauthenticated)
	}
	if claims.ID == "" {
		return domain.TokenClaims{}, fmt.Errorf("%w: missing token id", domain.ErrUnauthenticated)
	}

	return domain.TokenClaims{UserID: userID, TokenID: claims.ID, ExpiresAt: claims.ExpiresAt.Time}, nil
}

func (m *jwtManager) signingKey(*jwt.Token) (any, error) {
	if len(m.secret) == 0 {
		return nil, errors.New("jwt secret is empty")
	}
	return m.secret, nil
}
