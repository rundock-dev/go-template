# internal/redis — the Redis client

**Purpose** · Create and verify the go-redis client used for caching and other Redis-backed features.
**Owner** · Platform team (placeholder).
**Allowed content** · `New(ctx, config.RedisConfig)` — client construction from config and a startup ping.
**Forbidden content** · Business logic or domain concerns; global client state.

`New()` builds a `*goredis.Client` from `Addr`/`Password`/`DB` and pings on startup so a bad address fails fast, closing the client on failure. The client is created once in the bootstrap and passed explicitly to whatever needs it — no package-level singleton. This package imports only `internal/config` and go-redis, and is used by higher layers (service/handlers) that receive the client, never the reverse.
