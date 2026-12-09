package domain

import (
	"context"
	"time"
)

// LoginRequest is the body of POST /v1/auth/login.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse carries the access token, shaped like an OAuth 2.0 token response.
type LoginResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresAt   time.Time `json:"expires_at"`
	ExpiresIn   int       `json:"expires_in"` // seconds
}

// LoginUsecase checks credentials and issues access tokens.
type LoginUsecase interface {
	// Login returns ErrInvalidCredentials for any wrong email or password,
	// without revealing which one was wrong.
	Login(ctx context.Context, req LoginRequest) (*LoginResponse, error)
}
