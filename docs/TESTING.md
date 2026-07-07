# Testing

Tests are organised as a pyramid: many fast unit tests, fewer integration tests
that need Docker, and optional benchmarks and golden tests. The default `go test`
run stays fast and dependency-free; anything needing Docker is gated behind a
build tag.

## The pyramid

| Layer | Where | Needs | Speed |
|-------|-------|-------|-------|
| **Unit** | next to the code (`*_test.go`) | nothing external | fast |
| **Integration** | `test/integration` (`//go:build integration`) | Docker (testcontainers) | slower |
| **Benchmark** | `func Benchmark…` beside the code | nothing external | on demand |
| **Golden** | table tests comparing against recorded output | nothing external | fast |

## Running tests

| Command | Runs |
|---------|------|
| `make test` | Unit tests only: `go test ./...`. No Docker. |
| `make test-integration` | Integration suite: `go test -tags=integration ./test/...`. Needs Docker. |
| `make cover` | Unit tests with a coverage profile and summary. |

Under the hood:

```bash
# Unit — fast, no external services
go test ./...

# Integration — Docker must be running
go test -tags=integration ./test/...
```

## Build-tag convention

Integration tests carry the `integration` build tag on the first line, above the
package clause:

```go
//go:build integration

package integration
```

Without `-tags=integration`, the compiler skips these files entirely, so
`go test ./...` never touches Docker. Only `make test-integration` (which passes
`-tags=integration`) compiles and runs them.

## Testing services with fake repositories

A service declares its **own** repository interface, so a unit test supplies a
fake — no database, no mocking framework. From `internal/service/user_test.go`:

```go
type fakeUserRepository struct {
    getFn    func(ctx context.Context, id int64) (domain.User, error)
    createFn func(ctx context.Context, u domain.User) (domain.User, error)
}

func (f fakeUserRepository) GetByID(ctx context.Context, id int64) (domain.User, error) {
    return f.getFn(ctx, id)
}
// ...

svc := NewUserService(fakeUserRepository{ /* stub the methods you exercise */ })
```

Because the fake satisfies `service.UserRepository`, the service is tested in full
isolation. Assert on typed errors with `errors.As`:

```go
var appErr *apperr.Error
if !errors.As(err, &appErr) || appErr.Kind != apperr.KindInvalid {
    t.Fatalf("expected KindInvalid apperr, got %v", err)
}
```

Shipped unit-test examples: `internal/service` (validation, trimming, error
kinds) and `internal/apperr` (status mapping, user messages).

## Coverage

```bash
make cover
```

Runs the unit suite with a coverage profile and prints a summary. Use it to spot
untested branches, not as a hard gate — coverage of the wrong code proves nothing.

## Docker-based integration tests

`test/integration` uses **testcontainers-go** to spin up a throwaway Postgres
container per run, apply the schema, exercise a real repository against it, and
tear the container down via `t.Cleanup`. From `user_repository_test.go`:

```go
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
```

Requirements and notes:

- **Docker must be running.** Without it, container startup fails — that is
  expected, not a test bug (see [TROUBLESHOOTING.md](TROUBLESHOOTING.md)).
- Each test gets a clean container, so tests do not share state.
- The example applies its schema inline; a full suite would run `golang-migrate`
  against the container so tests exercise the real migrations.
