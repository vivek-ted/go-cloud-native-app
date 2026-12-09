package usecase

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
)

const (
	tokenTypeBearer = "Bearer"
	// dummyPassword is hashed once and compared against when the email is unknown; see Login.
	dummyPassword = "timing-equalizer-not-a-real-password"
)

type loginUsecase struct {
	userRepository domain.UserRepository
	passwordHasher domain.PasswordHasher
	tokenManager   domain.TokenManager
	contextTimeout time.Duration
	now            func() time.Time
	dummyHash      func() (string, error)
}

// NewLoginUsecase returns the domain.LoginUsecase.
func NewLoginUsecase(
	userRepository domain.UserRepository,
	passwordHasher domain.PasswordHasher,
	tokenManager domain.TokenManager,
	timeout time.Duration,
	now func() time.Time,
) domain.LoginUsecase {
	lu := &loginUsecase{
		userRepository: userRepository,
		passwordHasher: passwordHasher,
		tokenManager:   tokenManager,
		contextTimeout: timeout,
		now:            now,
		// Computed once, then cached: bcrypt is deliberately slow.
		dummyHash: sync.OnceValues(func() (string, error) { return passwordHasher.Hash(dummyPassword) }),
	}
	go func() { _, _ = lu.dummyHash() }() // warm it now, so the first unknown-email login isn't slower
	return lu
}

// Login implements domain.LoginUsecase.
func (lu *loginUsecase) Login(c context.Context, req domain.LoginRequest) (*domain.LoginResponse, error) {
	ctx, cancel := context.WithTimeout(c, lu.contextTimeout)
	defer cancel()

	user, err := lu.userRepository.GetByEmail(ctx, normalizeEmail(req.Email))
	if errors.Is(err, domain.ErrUserNotFound) {
		lu.equalizeTiming(req.Password)
		return nil, domain.ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}

	match, err := lu.passwordHasher.Compare(user.PasswordHash, req.Password)
	if err != nil {
		return nil, fmt.Errorf("compare password: %w", err)
	}
	if !match {
		return nil, domain.ErrInvalidCredentials
	}

	now := lu.now()
	if err := lu.userRepository.UpdateLastLogin(ctx, user.ID, now.UTC()); err != nil {
		return nil, fmt.Errorf("update last login: %w", err)
	}

	token, err := lu.tokenManager.Issue(user.ID)
	if err != nil {
		return nil, fmt.Errorf("issue token: %w", err)
	}

	return &domain.LoginResponse{
		AccessToken: token.Value,
		TokenType:   tokenTypeBearer,
		ExpiresAt:   token.ExpiresAt,
		ExpiresIn:   int(token.ExpiresAt.Sub(now).Seconds()),
	}, nil
}

// equalizeTiming runs a full bcrypt comparison for unknown emails. Otherwise "unknown email"
// answers in ~1ms and "wrong password" in ~250ms, telling an attacker which emails exist.
func (lu *loginUsecase) equalizeTiming(password string) {
	if hash, err := lu.dummyHash(); err == nil {
		_, _ = lu.passwordHasher.Compare(hash, password)
	}
}
