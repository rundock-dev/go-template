# internal/repository — persistence with hand-written SQL over pgx

**Purpose** · The persistence layer: read and write domain entities using hand-written SQL on the pgx pool.
**Owner** · Platform team (placeholder).
**Allowed content** · One repository type per aggregate (e.g. `UserRepository`), its constructor, and data-access methods; mapping storage errors to typed `apperr`.
**Forbidden content** · Business logic, validation, or decision-making — and no ORM or query builder.

Each method (e.g. `GetByID`, `Create`) runs explicit SQL over the `*pgxpool.Pool` and scans into `domain` types. Not-found is translated to `apperr.New(apperr.KindNotFound, …)` so upper layers stay storage-agnostic; other errors are wrapped with `fmt.Errorf`. In the chain `service → repository → database`, repositories are consumed through interfaces the service declares — this package imports `domain`, `apperr`, and pgx, but never `internal/service` or `internal/http`.
