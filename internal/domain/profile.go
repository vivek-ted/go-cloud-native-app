package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const dateLayout = "2006-01-02"

// Profile is the public view of a User: what the API returns. It has no password fields,
// so a password hash can never be serialized by mistake.
type Profile struct {
	ID          string     `json:"id"`
	FirstName   string     `json:"first_name"`
	LastName    string     `json:"last_name"`
	Email       string     `json:"email"`
	DateOfBirth string     `json:"date_of_birth"`
	Age         int        `json:"age"`
	Sex         string     `json:"sex"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// NewProfile builds the public view of user, with the age computed on today.
func NewProfile(user User, today time.Time) *Profile {
	return &Profile{
		ID:          user.ID.String(),
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		Email:       user.Email,
		DateOfBirth: user.DateOfBirth.Format(dateLayout),
		Age:         user.AgeOn(today),
		Sex:         string(user.Sex),
		LastLoginAt: user.LastLoginAt,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}
}

// ProfileUsecase reads profiles.
type ProfileUsecase interface {
	// GetProfileByID returns ErrUserNotFound if the user does not exist.
	GetProfileByID(ctx context.Context, userID uuid.UUID) (*Profile, error)
}
