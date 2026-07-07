# cmd/api — the HTTP service binary entry point

**Purpose** · The `main` package for the `./cmd/api` binary. `main()` is deliberately thin: it calls `run()` and maps any returned error to a non-zero exit code.
**Owner** · Platform team (placeholder).
**Allowed content** · The bootstrap ladder — constructing each dependency explicitly and passing it to the next, plus signal-driven graceful shutdown.
**Forbidden content** · Business logic, request handling, SQL, or reading the environment directly. No DI framework, no service locator, no global state.

`run()` performs the ladder in order: Config → Logger → Metrics → Database → Redis → Repositories → Services → HTTP → Workers → graceful shutdown. The root context is cancelled on SIGINT/SIGTERM to wind everything down. This is the top of the dependency chain — `cmd` imports the `internal/*` packages; nothing imports `cmd`. Keep new wiring here in ladder order and delegate the actual work to the layer it belongs in.
