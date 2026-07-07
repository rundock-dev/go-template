//go:build integration

// Package integration holds Docker-based integration tests. They are guarded by
// the `integration` build tag so `go test ./...` stays fast and dependency-free.
// Run them with: make test-integration  (needs Docker running).
package integration

import (
	"context"
	"testing"
	"time"

	"github.com/rundock-dev/go-template/internal/config"
	"github.com/rundock-dev/go-template/internal/database"
	"github.com/rundock-dev/go-template/internal/domain"
	"github.com/rundock-dev/go-template/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// startPostgres spins up a throwaway Postgres container and returns a connected
// pool plus a cleanup function.
func startPostgres(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()

	container, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("app"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	t.Cleanup(func() { _ = container.Terminate(ctx) })

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}

	pool, err := database.New(ctx, config.DatabaseConfig{
		DSN:            dsn,
		MaxConns:       5,
		MinConns:       1,
		ConnectTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)

	// Apply the schema. In a real suite, run golang-migrate against the container.
	const schema = `
		CREATE TABLE users (
			id          BIGSERIAL PRIMARY KEY,
			email       TEXT NOT NULL UNIQUE,
			name        TEXT NOT NULL,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		);`
	if _, err := pool.Exec(ctx, schema); err != nil {
		t.Fatalf("apply schema: %v", err)
	}
	return pool
}

func TestUserRepository_CreateAndGet(t *testing.T) {
	pool := startPostgres(t)
	repo := repository.NewUserRepository(pool)
	ctx := context.Background()

	created, err := repo.Create(ctx, domain.User{Email: "ada@example.com", Name: "Ada"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == 0 {
		t.Fatal("expected generated id")
	}

	got, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Email != "ada@example.com" || got.Name != "Ada" {
		t.Fatalf("round-trip mismatch: %+v", got)
	}
}

func TestUserRepository_GetByID_NotFound(t *testing.T) {
	pool := startPostgres(t)
	repo := repository.NewUserRepository(pool)

	_, err := repo.GetByID(context.Background(), 99999)
	if err == nil {
		t.Fatal("expected not-found error")
	}
}
