package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
)

type authenticateUsecase struct {
	tokenManager   domain.TokenManager
	tokenDenylist  domain.TokenDenylist
	contextTimeout time.Duration
}

// NewAuthenticateUsecase returns the domain.AuthenticateUsecase used by the JWT middleware.
func NewAuthenticateUsecase(
	tokenManager domain.TokenManager,
	tokenDenylist domain.TokenDenylist,
	timeout time.Duration,
) domain.AuthenticateUsecase {
	return &authenticateUsecase{tokenManager: tokenManager, tokenDenylist: tokenDenylist, contextTimeout: timeout}
}

// Authenticate verifies signature and expiry, then checks the token was not revoked by logout.
func (au *authenticateUsecase) Authenticate(c context.Context, token string) (domain.TokenClaims, error) {
	claims, err := au.tokenManager.Verify(token)
	if err != nil {
		return domain.TokenClaims{}, err
	}

	ctx, cancel := context.WithTimeout(c, au.contextTimeout)
	defer cancel()

	revoked, err := au.tokenDenylist.IsRevoked(ctx, claims.TokenID)
	if err != nil {
		// Fail closed: if we cannot check the denylist, we cannot trust the token.
		return domain.TokenClaims{}, fmt.Errorf("check token revocation: %w", err)
	}
	if revoked {
		return domain.TokenClaims{}, fmt.Errorf("%w: token was revoked", domain.ErrUnauthenticated)
	}
	return claims, nil
}
