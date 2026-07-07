# Documentation

Guides for working in this template. Each covers one concern; read them in the
order below if you are new.

## Start here

1. [ARCHITECTURE.md](ARCHITECTURE.md) — the layers, dependency direction, request lifecycle, and error model.
2. [PROJECT_STRUCTURE.md](PROJECT_STRUCTURE.md) — where every kind of code lives and where new code belongs.
3. [BOOTSTRAP.md](BOOTSTRAP.md) — how `cmd/api` wires everything together and shuts down cleanly.
4. [CONFIGURATION.md](CONFIGURATION.md) — the full environment-variable reference.

## Reference

| Guide | Covers |
|-------|--------|
| [ARCHITECTURE.md](ARCHITECTURE.md) | Layers, dependency direction, request lifecycle, error model, why no DI framework, forbidden patterns. |
| [PROJECT_STRUCTURE.md](PROJECT_STRUCTURE.md) | Annotated directory tree and where new code of each kind belongs. |
| [BOOTSTRAP.md](BOOTSTRAP.md) | The ten-stage startup ladder and graceful shutdown. |
| [CONFIGURATION.md](CONFIGURATION.md) | Every environment variable, defaults, validation, and the single-reader rule. |
| [TESTING.md](TESTING.md) | The testing pyramid, build tags, fakes, coverage, and testcontainers. |
| [LOGGING.md](LOGGING.md) | Structured `slog` usage, request fields, formats, levels. |
| [SECURITY.md](SECURITY.md) | Secrets, trust boundaries, hashing, TLS, headers, dependency scanning. |
| [RELEASE.md](RELEASE.md) | Branching, versioning, Conventional Commits, tagging, release CI. |
| [DEPLOYMENT.md](DEPLOYMENT.md) | Building images, running the stack, production env, health probes. |
| [TROUBLESHOOTING.md](TROUBLESHOOTING.md) | Common problems and their fixes. |
