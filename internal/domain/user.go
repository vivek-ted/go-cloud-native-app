// Package domain is the core of the application: entities, request/response
// types, and the interfaces every other layer implements or depends on.
// It imports no other package of this project.
package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Sex is the user's self-reported sex.
type Sex string

// Allowed Sex values; they match the CHECK constraint on users.sex.
const (
	SexMale           Sex = "male"
	SexFemale         Sex = "female"
	SexOther          Sex = "other"
	SexPreferNotToSay Sex = "prefer_not_to_say"
)

// Valid reports whether s is one of the allowed values.
func (s Sex) Valid() bool {
	switch s {
	case SexMale, SexFemale, SexOther, SexPreferNotToSay:
		return true
	}
	return false
}

// User is a registered account. PasswordHash never leaves the server.
type User struct {
	ID           uuid.UUID
	FirstName    string
	LastName     string
	Email        string
	PasswordHash string
	DateOfBirth  time.Time
	Sex          Sex
	LastLoginAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// AgeOn returns the user's age in whole years on the given day.
func (u User) AgeOn(day time.Time) int {
	return YearsBetween(u.DateOfBirth, day)
}

// YearsBetween returns the number of full years from birth to day.
func YearsBetween(birth, day time.Time) int {
	years := day.Year() - birth.Year()
	birthdayThisYear := time.Date(day.Year(), birth.Month(), birth.Day(), 0, 0, 0, 0, day.Location())
	if day.Before(birthdayThisYear) {
		years--
	}
	return years
}

// UserRepository persists users.
type UserRepository interface {
	// Create stores a new user and returns it with ID and timestamps set.
	// It returns ErrEmailTaken if the email (case-insensitive) already exists.
	Create(ctx context.Context, user User) (User, error)
	// GetByEmail returns ErrUserNotFound if no user has this email.
	GetByEmail(ctx context.Context, email string) (User, error)
	// GetByID returns ErrUserNotFound if no user has this ID.
	GetByID(ctx context.Context, id uuid.UUID) (User, error)
	// UpdateLastLogin records a successful login time.
	UpdateLastLogin(ctx context.Context, id uuid.UUID, at time.Time) error
}
