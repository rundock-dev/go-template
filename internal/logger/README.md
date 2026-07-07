# internal/logger — the structured slog logger builder

**Purpose** · Build the application's `*slog.Logger` from configuration — JSON in production, human-readable text in development.
**Owner** · Platform team (placeholder).
**Allowed content** · `New(config.LogConfig)` and log-level parsing; handler and format selection.
**Forbidden content** · A package-level or global logger, `init()` side effects, or any logging state held in the package.

`New()` returns a logger that the bootstrap creates once and passes explicitly to everything that needs it. Level comes from config (`debug`/`info`/`warn`/`error`); format is `json` or `text`. This package imports only `internal/config` and the standard library; it sits near the bottom of the dependency chain and knows nothing about transport, storage, or the domain.
