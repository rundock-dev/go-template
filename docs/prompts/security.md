# Prompt: security pass

Copy the block below. Point it at a change or the whole service. It hunts for the
security issues this template's design is meant to prevent, and reports them by
severity.

---

You are running a security review of the Go service
`github.com/rundock-dev/go-template`. Read `docs/SECURITY.md` and
`docs/ARCHITECTURE.md` first. Review `<the diff / branch / whole service>` and
report findings grouped as **Critical**, **High**, **Medium**, **Low**, each
with file:line, the risk, and a concrete remediation.

## Checklist

1. **Secrets.** No credentials, API keys, tokens, or connection strings hard-coded
   in source, tests, or fixtures. Secrets come only through `internal/config`
   from the environment. `.env` is developer-only and never committed with real
   values. Secrets never appear in logs or error messages returned to clients.
2. **Input validation at boundaries.** Every external input (HTTP body, path,
   query, headers) is validated in the service layer before use. Numeric IDs are
   range-checked; strings are length- and format-checked. Reject unexpected
   fields rather than silently accepting them. Malformed JSON returns a typed
   `KindInvalid`, not a 500.
3. **Authorisation.** Endpoints that touch user-owned or privileged data enforce
   an authorisation check. A valid identity is not sufficient — verify the caller
   may act on *this* resource. Flag any handler that reads/writes data with no
   authz check.
4. **Injection.** All SQL is parameterised (`$1`, `$2`, …) over `pgx` — no string
   concatenation or `fmt.Sprintf` into queries. No shell-out with unsanitised
   input. No user input reflected unescaped into responses.
5. **HTTP headers & CORS.** Review the middleware stack in
   `internal/http/router.go`. CORS `AllowedOrigins` should not be `*` in
   production (it defaults to `*` via `HTTP_CORS_ALLOWED_ORIGINS` — flag if a
   production deployment leaves it open). Confirm `AllowCredentials` stays
   `false` while origins are wildcarded. Consider security headers
   (HSTS, `X-Content-Type-Options`, etc.) if this service is edge-facing.
6. **Trusted-proxy / client IP.** chi's `RealIP` middleware is **deliberately
   omitted** because it trusts spoofable client headers
   (`X-Forwarded-For` / `X-Real-IP`). Do **not** add it back blindly. If the
   service needs the real client IP (rate limiting, audit), parse the forwarded
   header explicitly against the known contract of your trusted proxy, and only
   trust it when running behind that proxy. Flag any code that trusts these
   headers unconditionally.
7. **Dependency vulnerabilities.** Run `govulncheck ./...` and report any
   findings that affect reachable code. Note stale or unusually old direct
   dependencies in `go.mod`.
8. **Error & log hygiene.** Client-facing error messages use
   `apperr.UserMessage` and never leak internal detail, stack traces, SQL, or DSN
   strings. Verify wrapped causes stay in logs only.

## Output

- Findings grouped by severity, each with file:line, the concrete risk, and the
  fix.
- The `govulncheck` result summary.
- A one-line overall risk assessment.

Report only — do not change code unless I ask you to fix a specific finding.
