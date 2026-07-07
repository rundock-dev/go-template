# internal/domain — core business entities

**Purpose** · Hold the application's core entities (e.g. `User`), free of any transport, storage, or framework concern.
**Owner** · Platform team (placeholder).
**Allowed content** · Plain entity types and pure, entity-level behaviour that depends on nothing but the standard library.
**Forbidden content** · HTTP, SQL, pgx/redis, config, logging, or any framework code — and **no imports of any other internal package**.

`User` is the worked example: an `ID`, `Email`, `Name`, and timestamps. Both `internal/service` and `internal/repository` import `domain` and pass these values across layers, but `domain` imports nothing internal itself — it is the innermost, dependency-free layer. Keep it small and behaviour-light; validation and persistence live in the service and repository layers respectively.
