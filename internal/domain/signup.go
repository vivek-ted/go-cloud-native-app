package domain

import "context"

// SignupRequest is the body of POST /v1/auth/register.
// ConfirmPassword is only compared with Password; it is never stored.
type SignupRequest struct {
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
	DateOfBirth     string `json:"date_of_birth"` // YYYY-MM-DD
	Sex             string `json:"sex"`
}

// SignupUsecase creates accounts.
type SignupUsecase interface {
	// Signup validates the request, hashes the password and stores the user.
	// It returns *ValidationError for bad input and ErrEmailTaken for a duplicate email.
	Signup(ctx context.Context, req SignupRequest) (*Profile, error)
}
