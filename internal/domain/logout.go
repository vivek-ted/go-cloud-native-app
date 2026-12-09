package domain

import "context"

// LogoutUsecase revokes access tokens.
type LogoutUsecase interface {
	// Logout revokes the token until its natural expiry.
	Logout(ctx context.Context, claims TokenClaims) error
}
