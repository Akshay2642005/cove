package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/model"
)

// ErrUserNotFound is returned when a user does not exist.
var ErrUserNotFound = errors.New("user not found")

// UserRepository owns user persistence.
type UserRepository struct {
	pool *pgxpool.Pool
}

// NewUserRepository creates a new UserRepository.
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

// EnsureByExternalID upserts a user by Clerk subject and returns the internal id.
// Email is only overwritten when a non null value is provided.
func (r *UserRepository) EnsureByExternalID(ctx context.Context, externalAuthID string, email *string) (*model.User, error) {
	var user model.User
	err := r.pool.QueryRow(ctx, `
		INSERT INTO users (external_auth_id, email)
		VALUES ($1, $2)
		ON CONFLICT (external_auth_id) DO UPDATE
		SET email = COALESCE(EXCLUDED.email, users.email),
		    updated_at = CASE WHEN EXCLUDED.email IS NOT NULL AND EXCLUDED.email IS DISTINCT FROM users.email
		                     THEN now() ELSE users.updated_at END
		RETURNING id, external_auth_id, email, created_at, updated_at`,
		externalAuthID, email,
	).Scan(
		&user.ID, &user.ExternalAuthID, &user.Email, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("ensure user: %w", err)
	}
	return &user, nil
}

// GetByID retrieves a user by internal id.
func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	var user model.User
	err := r.pool.QueryRow(ctx,
		`SELECT id, external_auth_id, email, created_at, updated_at FROM users WHERE id = $1`, id,
	).Scan(&user.ID, &user.ExternalAuthID, &user.Email, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	return &user, nil
}
