# Security

This template ships secure defaults and documents the decisions behind them. The
guidance below is the baseline; revisit it whenever you add authentication,
new inputs, or new dependencies.

## Secret management

- Secrets (DSNs, passwords, API keys) come from the **environment**, read only by
  `internal/config`. See [CONFIGURATION.md](CONFIGURATION.md).
- A `.env` file is a **local developer convenience only**. It must never be
  committed — keep it in `.gitignore` and ship secrets to deployed environments
  through your platform's secret store (Kubernetes Secrets, cloud secret manager,
  CI-injected environment variables).
- Do not put real secrets in `configs/`; that directory holds examples/templates.
- Log fields never include secret values. Be careful not to log a DSN or password
  when adding new log lines.

## Config validation as a trust boundary

`config.Load()` validates every setting at startup and refuses to run on bad
input (see [CONFIGURATION.md](CONFIGURATION.md)). Treat configuration as untrusted
until it passes this boundary: fail fast and loudly rather than starting in a
half-configured, insecure state.

## Why chi's `RealIP` is omitted

The router deliberately does **not** use chi's `RealIP` middleware. `RealIP`
trusts client-supplied `X-Forwarded-For` / `X-Real-IP` headers, which any client
can forge, so it would let callers spoof their apparent source address — poisoning
logs and any IP-based logic. The router comment records this decision.

If you run behind a **trusted** reverse proxy, parse the forwarded header
explicitly against your proxy's contract (known proxy IPs, expected header shape),
rather than blindly trusting it.

## Password hashing (when you add auth)

The template has no authentication yet. When you add it:

- Hash passwords with a slow, salted, memory-hard algorithm — **bcrypt** or
  **argon2id**. Never store plaintext, and never use a fast general-purpose hash
  (MD5, SHA-256) for passwords.
- Use `golang.org/x/crypto/bcrypt` or `golang.org/x/crypto/argon2`.
- Compare using the library's constant-time verification, and keep the cost factor
  tunable so it can rise over time.

## TLS and termination

- Terminate TLS at a reverse proxy or load balancer in front of the service
  (nginx, a cloud load balancer, an ingress controller). The Go server listens on
  plain HTTP behind it.
- Enforce HTTPS end to end; redirect HTTP → HTTPS at the edge.
- Keep the plain-HTTP listener on an internal network only.

## Secure HTTP headers

The response layer is small and explicit. When exposing the service publicly, add
security headers (via middleware or the edge proxy):

- `Strict-Transport-Security` (HSTS)
- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY` (or a `Content-Security-Policy` `frame-ancestors`)
- a restrictive `Content-Security-Policy` for any HTML surface

CORS is already configured on the router; in production set
`HTTP_CORS_ALLOWED_ORIGINS` to an explicit allow-list rather than the `*` default.

## Dependency updates and scanning

- **Dependabot** (`.github`) opens PRs for outdated modules and GitHub Actions.
- **govulncheck** scans for known vulnerabilities in your dependency graph and
  flags only the ones your code actually reaches. Run it in CI and locally.
- **CodeQL** (`.github`) runs static security analysis on each push/PR.
- Keep `go.mod` / `go.sum` tidy (`make tidy`) so the scanned graph matches reality.

Together these give three layers: keep dependencies current (Dependabot), catch
reachable vulnerabilities (govulncheck), and catch code-level issues (CodeQL).
