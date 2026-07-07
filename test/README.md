# test — cross-package & integration tests

**Purpose.** Tests that span packages or need real infrastructure (a live Postgres,
Redis) — the ones that do not belong next to a single unit of code. Today that is
[`test/integration`](integration/), which exercises the repository layer against a
real database.

**Owner.** Whoever adds DB-touching or cross-cutting code adds the matching
integration test here.

**Allowed content.**
- Integration and end-to-end tests, each guarded by the `integration` build tag:

  ```go
  //go:build integration
  ```
- Test-only helpers and fixtures for spinning up dependencies.

**Forbidden content.**
- **Unit tests** — those live next to the code they test as `*_test.go` (for
  example [`internal/service/user_test.go`](../internal/service/user_test.go)),
  using fakes for interfaces. Do not move them here.
- Production code of any kind.

**How to run.**
- `make test-integration` runs everything behind the `integration` tag. It needs
  **Docker** available for the backing Postgres/Redis.
- Plain `make test` runs the fast, unbuilt-tagged unit tests only and skips this
  directory, so the default loop stays quick and infra-free.

**Specifics.** See [`test/integration/user_repository_test.go`](integration/user_repository_test.go)
for the reference integration test, and **AI_PROJECT_STRUCTURE.md** for the
unit-vs-integration split.
