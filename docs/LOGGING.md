# Logging

Logging uses the standard library's `log/slog`. The logger is built once in the
bootstrap (`logger.New`, stage 2 of the ladder) and passed explicitly to whatever
needs it. There is **no package-level logger and no global**.

## Building the logger

`logger.New(cfg.Log)` returns a `*slog.Logger` configured from
[`LOG_LEVEL` and `LOG_FORMAT`](CONFIGURATION.md):

```go
opts := &slog.HandlerOptions{
    Level:     parseLevel(cfg.Level),
    AddSource: true, // include file:line of the call site
}
// text handler when LOG_FORMAT=text, JSON handler otherwise
```

- **`AddSource: true`** — every line records the source file and line.
- Output goes to `os.Stdout`, so a container runtime or log shipper collects it.

## JSON vs text

| Format | When | Why |
|--------|------|-----|
| `json` (default) | production, staging | Machine-parseable; log aggregators index the fields. |
| `text` | local development | Human-readable in a terminal. |

Set with `LOG_FORMAT=json` or `LOG_FORMAT=text`. The convention: JSON in deployed
environments, text at your desk.

## Log levels

`LOG_LEVEL` sets the minimum level emitted — one of `debug`, `info`, `warn`,
`error` (anything below the threshold is dropped):

- `debug` — verbose, development detail (e.g. the heartbeat worker's tick).
- `info` — normal lifecycle and one line per HTTP request. **Default.**
- `warn` — recoverable problems worth noticing.
- `error` — failures, e.g. a worker stopping with a non-context error.

## Structured fields

Always attach context as **key/value attributes**, never by formatting values
into the message string. This keeps messages groupable and fields queryable:

```go
log.Info("starting application", "env", cfg.Env)
log.Error("worker stopped with error", "worker", w.Name(), "error", err)
```

## The request logger

`internal/http/middleware` provides `RequestLogger`, which emits exactly **one
structured line per request** after the handler returns. It uses `LogAttrs` with
the request context so the fields are typed and cheap:

| Field | Source |
|-------|--------|
| `method` | `r.Method` |
| `path` | `r.URL.Path` |
| `status` | wrapped `ResponseWriter` |
| `bytes` | wrapped `ResponseWriter` |
| `request_id` | `chimw.GetReqID(ctx)` — set by chi's `RequestID` middleware |
| `remote` | `r.RemoteAddr` |
| `duration` | `time.Since(start)` |

The `request_id` ties a log line back to a specific request (chi also returns it
in the `X-Request-Id` response header), and `duration` gives per-request latency
alongside the aggregate `http_request_duration_seconds` metric.

## The no-global rule

The logger is a dependency like any other: constructed in `run()` and passed down
(to the router, middleware, workers, server). Reasons:

- **Testability** — a test can pass its own logger (or a discard handler).
- **Explicit configuration** — level and format come from config, not from
  whatever a global was last set to.
- **No init ordering hazards** — nothing logs before the configured logger exists.

If a function needs to log, give it a `*slog.Logger` parameter or field. Never
reach for a package-level default.
