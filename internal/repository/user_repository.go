// Package repository implements the domain repositories on PostgreSQL and Redis.
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vivek-ted/go-cloud-native-app/internal/domain"
)

const (
	pgUniqueViolation = "23505"
	emailUniqueIndex  = "users_email_key"

	userColumns = `id, first_name, last_name, email, password_hash, date_of_birth, sex,
		last_login_at, created_at, updated_at`
)

type userRepository struct {
	db *pgxpool.Pool
}

// NewUserRepository returns the domain.UserRepository backed by the users table.
func NewUserRepository(db *pgxpool.Pool) domain.UserRepository {
	return &userRepository{db: db}
}

// Create inserts the user; the database generates id, created_at and updated_at.
func (ur *userRepository) Create(ctx context.Context, user domain.User) (domain.User, error) {
	const query = `
		INSERT INTO users (first_name, last_name, email, password_hash, date_of_birth, sex)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING ` + userColumns

	row := ur.db.QueryRow(ctx, query,
		user.FirstName, user.LastName, user.Email, user.PasswordHash, user.DateOfBirth, string(user.Sex))

	created, err := scanUser(row)
	if isUniqueViolation(err, emailUniqueIndex) {
		return domain.User{}, domain.ErrEmailTaken
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("insert user: %w", err)
	}
	return created, nil
}

// GetByEmail matches case-insensitively, using the lower(email) unique index.
func (ur *userRepository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	const query = `SELECT ` + userColumns + ` FROM users WHERE lower(email) = lower($1)`
	return ur.getOne(ctx, query, email)
}

// GetByID looks a user up by primary key.
func (ur *userRepository) GetByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	const query = `SELECT ` + userColumns + ` FROM users WHERE id = $1`
	return ur.getOne(ctx, query, id)
}

// UpdateLastLogin sets last_login_at and bumps updated_at.
func (ur *userRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID, at time.Time) error {
	const query = `UPDATE users SET last_login_at = $2, updated_at = now() WHERE id = $1`

	tag, err := ur.db.Exec(ctx, query, id, at)
	if err != nil {
		return fmt.Errorf("update last login: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

func (ur *userRepository) getOne(ctx context.Context, query string, arg any) (domain.User, error) {
	user, err := scanUser(ur.db.QueryRow(ctx, query, arg))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("select user: %w", err)
	}
	return user, nil
}

// scanUser reads one row in userColumns order.
func scanUser(row pgx.Row) (domain.User, error) {
	var (
		user domain.User
		sex  string
	)
	err := row.Scan(
		&user.ID, &user.FirstName, &user.LastName, &user.Email, &user.PasswordHash,
		&user.DateOfBirth, &sex, &user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt,
	)
	user.Sex = domain.Sex(sex)
	return user, err
}

func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation && pgErr.ConstraintName == constraint
}
