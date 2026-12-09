package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
)

type signupUsecase struct {
	userRepository domain.UserRepository
	passwordHasher domain.PasswordHasher
	contextTimeout time.Duration
	now            func() time.Time
}

// NewSignupUsecase returns the domain.SignupUsecase. now is injectable so age rules are testable.
func NewSignupUsecase(
	userRepository domain.UserRepository,
	passwordHasher domain.PasswordHasher,
	timeout time.Duration,
	now func() time.Time,
) domain.SignupUsecase {
	return &signupUsecase{
		userRepository: userRepository,
		passwordHasher: passwordHasher,
		contextTimeout: timeout,
		now:            now,
	}
}

// Signup implements domain.SignupUsecase.
//
// Note: the duplicate-email error reveals that an account exists. Most sign-up flows accept this;
// avoiding it needs an email-verification flow ("check your inbox") instead of an immediate answer.
func (su *signupUsecase) Signup(c context.Context, req domain.SignupRequest) (*domain.Profile, error) {
	today := su.now().UTC()

	user, err := validateSignup(req, today)
	if err != nil {
		return nil, err
	}

	hash, err := su.passwordHasher.Hash(req.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	user.PasswordHash = hash

	ctx, cancel := context.WithTimeout(c, su.contextTimeout)
	defer cancel()

	created, err := su.userRepository.Create(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return domain.NewProfile(created, today), nil
}

// validateSignup checks every field, reports all problems at once, and returns the normalized user.
func validateSignup(req domain.SignupRequest, today time.Time) (domain.User, error) {
	v := domain.NewValidationError()

	user := domain.User{
		FirstName: strings.TrimSpace(req.FirstName),
		LastName:  strings.TrimSpace(req.LastName),
		Email:     normalizeEmail(req.Email),
		Sex:       domain.Sex(strings.TrimSpace(req.Sex)),
	}

	validateName(v, "first_name", user.FirstName)
	validateName(v, "last_name", user.LastName)
	validateEmail(v, user.Email)
	validatePassword(v, req.Password, req.ConfirmPassword)
	user.DateOfBirth = parseDateOfBirth(v, strings.TrimSpace(req.DateOfBirth), today)
	validateSex(v, user.Sex)

	if err := v.OrNil(); err != nil {
		return domain.User{}, err
	}
	return user, nil
}
