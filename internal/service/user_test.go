package service

import (
	"context"
	"errors"
	"testing"

	"github.com/rundock-dev/go-template/internal/apperr"
	"github.com/rundock-dev/go-template/internal/domain"
)

// fakeUserRepository is an in-memory UserRepository for unit tests. It shows why
// the service declares its own repository interface: no database needed here.
type fakeUserRepository struct {
	getFn    func(ctx context.Context, id int64) (domain.User, error)
	createFn func(ctx context.Context, u domain.User) (domain.User, error)
}

func (f fakeUserRepository) GetByID(ctx context.Context, id int64) (domain.User, error) {
	return f.getFn(ctx, id)
}

func (f fakeUserRepository) Create(ctx context.Context, u domain.User) (domain.User, error) {
	return f.createFn(ctx, u)
}

func TestUserService_Get_RejectsNonPositiveID(t *testing.T) {
	svc := NewUserService(fakeUserRepository{})

	_, err := svc.Get(context.Background(), 0)

	var appErr *apperr.Error
	if !errors.As(err, &appErr) || appErr.Kind != apperr.KindInvalid {
		t.Fatalf("expected KindInvalid apperr, got %v", err)
	}
}

func TestUserService_Get_ReturnsRepositoryResult(t *testing.T) {
	want := domain.User{ID: 7, Email: "a@b.com", Name: "Ada"}
	svc := NewUserService(fakeUserRepository{
		getFn: func(_ context.Context, id int64) (domain.User, error) {
			if id != 7 {
				t.Fatalf("expected id 7, got %d", id)
			}
			return want, nil
		},
	})

	got, err := svc.Get(context.Background(), 7)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestUserService_Create_Validation(t *testing.T) {
	cases := map[string]struct {
		email, name string
	}{
		"empty email":   {"", "Ada"},
		"invalid email": {"not-an-email", "Ada"},
		"empty name":    {"a@b.com", "   "},
	}

	svc := NewUserService(fakeUserRepository{
		createFn: func(context.Context, domain.User) (domain.User, error) {
			t.Fatal("repository should not be called on invalid input")
			return domain.User{}, nil
		},
	})

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), tc.email, tc.name)
			var appErr *apperr.Error
			if !errors.As(err, &appErr) || appErr.Kind != apperr.KindInvalid {
				t.Fatalf("expected KindInvalid apperr, got %v", err)
			}
		})
	}
}

func TestUserService_Create_TrimsAndPersists(t *testing.T) {
	var saved domain.User
	svc := NewUserService(fakeUserRepository{
		createFn: func(_ context.Context, u domain.User) (domain.User, error) {
			saved = u
			u.ID = 1
			return u, nil
		},
	})

	_, err := svc.Create(context.Background(), "  ada@example.com ", "  Ada  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if saved.Email != "ada@example.com" || saved.Name != "Ada" {
		t.Fatalf("expected trimmed values, got email=%q name=%q", saved.Email, saved.Name)
	}
}
