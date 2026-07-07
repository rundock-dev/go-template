# test/integration — Docker-based integration tests

**Purpose** · Integration tests that exercise real infrastructure (Postgres) against the actual repository and database code.
**Owner** · Platform team (placeholder).
**Allowed content** · Tests guarded by the `integration` build tag, container setup with testcontainers, and assertions over real round-trips.
**Forbidden content** · Fast unit tests (those live beside their package as `_test.go`), and any production code.

Every file starts with `//go:build integration` so `go test ./...` stays fast and dependency-free; these run only when the tag is set. `startPostgres` spins up a throwaway `postgres:16-alpine` container via testcontainers, connects through `internal/database`, applies a schema, and hands back a pool with cleanup registered. Run them with `go test -tags=integration ./test/...` (or `make test-integration`) — Docker must be running.
