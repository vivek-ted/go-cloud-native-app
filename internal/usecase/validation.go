// Package usecase holds the business rules. Each usecase depends only on
// domain interfaces and is returned as a domain interface.
package usecase

import (
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
)

const (
	maxNameLength  = 100
	maxEmailLength = 254 // RFC 5321 path limit
	minPasswordLen = 8
	maxPasswordLen = 72 // bcrypt's hard limit; Go's bcrypt rejects longer input
	minAge         = 13
	maxAge         = 120
	dateLayout     = "2006-01-02"
)

// normalizeEmail trims and lowercases, so lookups and the unique index agree.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validateName(v *domain.ValidationError, field, value string) {
	switch length := utf8.RuneCountInString(value); {
	case length == 0:
		v.Add(field, "is required")
	case length > maxNameLength:
		v.Add(field, "must be at most 100 characters")
	}
}

func validateEmail(v *domain.ValidationError, email string) {
	if email == "" {
		v.Add("email", "is required")
		return
	}
	if len(email) > maxEmailLength {
		v.Add("email", "must be at most 254 characters")
		return
	}
	// ParseAddress also accepts `Name <a@b.c>`; requiring an exact match allows only the bare address.
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		v.Add("email", "must be a valid email address")
	}
}

func validatePassword(v *domain.ValidationError, password, confirm string) {
	switch {
	case password == "":
		v.Add("password", "is required")
	case len(password) < minPasswordLen:
		v.Add("password", "must be at least 8 characters")
	case len(password) > maxPasswordLen:
		v.Add("password", "must be at most 72 bytes")
	}

	if confirm != password {
		v.Add("confirm_password", "must match password")
	}
}

// parseDateOfBirth returns the parsed date, recording a problem if it is
// missing, malformed, or gives an age outside the allowed range on today.
func parseDateOfBirth(v *domain.ValidationError, raw string, today time.Time) time.Time {
	if raw == "" {
		v.Add("date_of_birth", "is required")
		return time.Time{}
	}

	dob, err := time.Parse(dateLayout, raw)
	if err != nil {
		v.Add("date_of_birth", "must be a date in YYYY-MM-DD format")
		return time.Time{}
	}

	if age := domain.YearsBetween(dob, today); age < minAge || age > maxAge {
		v.Add("date_of_birth", "age must be between 13 and 120")
	}
	return dob
}

func validateSex(v *domain.ValidationError, sex domain.Sex) {
	if sex == "" {
		v.Add("sex", "is required")
		return
	}
	if !sex.Valid() {
		v.Add("sex", "must be one of: male, female, other, prefer_not_to_say")
	}
}
