# internal/apperr — the centralised typed application error

**Purpose** · One error type for the whole application, carrying a `Kind` that maps to an HTTP status, a user-safe `Message`, an `Op` for logs, and an optional wrapped cause.
**Owner** · Platform team (placeholder).
**Allowed content** · The `Error{Kind,Message,Op,Err}` type, the `Kind` constants (`KindInvalid`…`KindInternal`), and helpers `New`, `Wrap`, `HTTPStatus`, and `UserMessage`.
**Forbidden content** · Transport, storage, or domain logic. It depends only on the standard library.

Below the transport layer, code creates errors with `New(kind, message)` or annotates a cause with `Wrap(err, kind, op, message)`; `Unwrap` keeps `errors.Is`/`errors.As` working. Handlers translate an error into a response with `HTTPStatus(err)` (defaults to 500) and `UserMessage(err)` (generic fallback so internal details never leak). Any internal package may import `apperr`.
