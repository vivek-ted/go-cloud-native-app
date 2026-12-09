package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
)

type profileUsecase struct {
	userRepository domain.UserRepository
	contextTimeout time.Duration
	now            func() time.Time
}

// NewProfileUsecase returns the domain.ProfileUsecase.
func NewProfileUsecase(userRepository domain.UserRepository, timeout time.Duration, now func() time.Time) domain.ProfileUsecase {
	return &profileUsecase{userRepository: userRepository, contextTimeout: timeout, now: now}
}

// GetProfileByID implements domain.ProfileUsecase.
func (pu *profileUsecase) GetProfileByID(c context.Context, userID uuid.UUID) (*domain.Profile, error) {
	ctx, cancel := context.WithTimeout(c, pu.contextTimeout)
	defer cancel()

	user, err := pu.userRepository.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	return domain.NewProfile(user, pu.now().UTC()), nil
}
