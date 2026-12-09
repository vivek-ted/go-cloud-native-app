package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
)

type logoutUsecase struct {
	tokenDenylist  domain.TokenDenylist
	contextTimeout time.Duration
	now            func() time.Time
}

// NewLogoutUsecase returns the domain.LogoutUsecase.
func NewLogoutUsecase(tokenDenylist domain.TokenDenylist, timeout time.Duration, now func() time.Time) domain.LogoutUsecase {
	return &logoutUsecase{tokenDenylist: tokenDenylist, contextTimeout: timeout, now: now}
}

// Logout implements domain.LogoutUsecase. The denylist entry lives only until the
// token's own expiry; after that the token is rejected anyway.
func (lu *logoutUsecase) Logout(c context.Context, claims domain.TokenClaims) error {
	ttl := claims.ExpiresAt.Sub(lu.now())
	if ttl <= 0 {
		return nil // already expired: nothing to revoke
	}

	ctx, cancel := context.WithTimeout(c, lu.contextTimeout)
	defer cancel()

	if err := lu.tokenDenylist.Revoke(ctx, claims.TokenID, ttl); err != nil {
		return fmt.Errorf("revoke token: %w", err)
	}
	return nil
}
