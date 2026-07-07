// Package repository implements the persistence layer with hand-written SQL over
// pgx. One repository type per aggregate. No business logic lives here — only
// data access. Not-found is translated to a typed apperr so upper layers stay
// storage-agnostic.
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/rundock-dev/go-template/internal/apperr"
	"github.com/rundock-dev/go-template/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// UserRepository provides access to the users table.
type UserRepository struct {
	pool *pgxpool.Pool
}

// NewUserRepository constructs a UserRepository backed by the given pool.
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

// GetByID returns the user with the given id, or a KindNotFound apperr.
func (r *UserRepository) GetByID(ctx context.Context, id int64) (domain.User, error) {
	const query = `SELECT id, email, name, created_at, updated_at FROM users WHERE id = $1`

	var u domain.User
	err := r.pool.QueryRow(ctx, query, id).
		Scan(&u.ID, &u.Email, &u.Name, &u.CreatedAt, &u.UpdatedAt)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return domain.User{}, apperr.New(apperr.KindNotFound, "user not found")
	case err != nil:
		return domain.User{}, fmt.Errorf("repository.UserRepository.GetByID: %w", err)
	}
	return u, nil
}

// Create inserts a new user and returns it with its generated fields populated.
func (r *UserRepository) Create(ctx context.Context, u domain.User) (domain.User, error) {
	const query = `
		INSERT INTO users (email, name)
		VALUES ($1, $2)
		RETURNING id, created_at, updated_at`

	err := r.pool.QueryRow(ctx, query, u.Email, u.Name).
		Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return domain.User{}, fmt.Errorf("repository.UserRepository.Create: %w", err)
	}
	return u, nil
}
