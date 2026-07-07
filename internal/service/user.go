// Package service holds business logic. Services depend on repository behaviour
// through interfaces they declare themselves (the consumer defines the contract),
// so they can be unit-tested with fakes and never import a concrete repository.
package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/rundock-dev/go-template/internal/apperr"
	"github.com/rundock-dev/go-template/internal/domain"
)

// UserRepository is the persistence contract the UserService depends on.
// It is declared here, next to its consumer, not in the repository package.
type UserRepository interface {
	GetByID(ctx context.Context, id int64) (domain.User, error)
	Create(ctx context.Context, u domain.User) (domain.User, error)
}

// UserService implements user-related business logic.
type UserService struct {
	repo UserRepository
}

// NewUserService constructs a UserService.
func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

// Get returns a user by id, validating the input first.
func (s *UserService) Get(ctx context.Context, id int64) (domain.User, error) {
	if id <= 0 {
		return domain.User{}, apperr.New(apperr.KindInvalid, "id must be a positive integer")
	}
	return s.repo.GetByID(ctx, id)
}

// Create validates input and persists a new user.
func (s *UserService) Create(ctx context.Context, email, name string) (domain.User, error) {
	email = strings.TrimSpace(email)
	name = strings.TrimSpace(name)

	if email == "" || !strings.Contains(email, "@") {
		return domain.User{}, apperr.New(apperr.KindInvalid, "a valid email is required")
	}
	if name == "" {
		return domain.User{}, apperr.New(apperr.KindInvalid, "name is required")
	}

	u, err := s.repo.Create(ctx, domain.User{Email: email, Name: name})
	if err != nil {
		return domain.User{}, fmt.Errorf("service.UserService.Create: %w", err)
	}
	return u, nil
}
