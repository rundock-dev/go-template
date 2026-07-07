# cmd — application entry points

**Purpose.** Holds the executables (binaries) this repository builds. Each binary
is one subdirectory. Today that is `cmd/api`, the HTTP service.

**Owner.** Whoever adds or maintains a binary. The wiring in each `main` package
is the single place dependencies are constructed for that process.

**Allowed content.**
- One subdirectory per binary (`cmd/<name>`), each `package main`.
- A thin `main()` that calls `run() error` and maps failure to a non-zero exit.
- The explicit bootstrap ladder in `run()`: construct each dependency in order and
  pass it to the next stage (Config → Logger → … → Graceful shutdown).

**Forbidden content.**
- Business logic, SQL, or HTTP handling — those live in `internal/*`. `main`
  only *wires* them together.
- Reading the environment directly (use `internal/config`).
- Global mutable state, `init()` side effects, or a global logger.
- Calling `os.Exit` from deep in the logic — return an error so `defer`s run.

**Specifics.** See [`cmd/api/main.go`](api/main.go) for the reference `main()`/
`run()` split, **AI_BOOTSTRAP.md** for the ladder stage by stage, and
[`examples/cli-command.md`](../examples/cli-command.md) for a copy-paste skeleton
of a new binary. A recurring background task is **not** a new binary — implement a
`Worker` and register it with the `Manager` instead.
