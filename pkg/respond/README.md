# pkg/respond — stdlib-only JSON response helper

**Purpose** · Write JSON HTTP responses. It lives in `pkg/` because it is generic and safe for external reuse.
**Owner** · Platform team (placeholder).
**Allowed content** · Small, generic response helpers such as `JSON(w, status, v)` that depend only on the standard library.
**Forbidden content** · Any import of `internal/*`, and any knowledge of this application's domain, error types, or config.

`JSON` sets the content type, writes the status, and encodes `v` (a nil `v` writes only the status, useful for 204). Because it takes `any` and touches no application types, it stays import-safe: as a `pkg/*` package it **must not import `internal/*`**, so both the transport layer and outside consumers can use it freely.
