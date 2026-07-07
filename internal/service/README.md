# internal/service — business logic

**Purpose** · Hold the application's business logic: input validation, rules, and orchestration between repositories and other dependencies.
**Owner** · Platform team (placeholder).
**Allowed content** · Service types (e.g. `UserService`), their constructors, and the **repository interfaces they declare themselves** (the consumer defines the contract).
**Forbidden content** · HTTP/transport concerns, direct SQL or pgx use, and importing a concrete repository package.

A service depends on persistence through an interface declared next to it (e.g. `UserRepository` in this package), so it can be unit-tested with fakes and never imports `internal/repository`. Methods validate input, return typed `apperr` for bad input (e.g. `KindInvalid`), and wrap downstream failures with context. In the chain `http → service → repository`, services are consumed by handlers and consume repositories via their own interfaces; they import `domain` and `apperr` only.
