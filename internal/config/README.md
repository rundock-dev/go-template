# internal/config — typed application configuration

**Purpose** · Load, default, and validate all configuration once at startup into a typed `Config` struct. This is the single source of truth.
**Owner** · Platform team (placeholder).
**Allowed content** · The `Config` struct and its nested sections (`HTTPConfig`, `LogConfig`, `DatabaseConfig`, `RedisConfig`, `MetricsConfig`), env tags, defaults, validation rules, and small helpers like `IsProduction()`.
**Forbidden content** · Anything beyond configuration. No other behaviour, and no dependencies on other internal packages.

`Load()` is the only entry point: it reads an optional `.env` (its absence is not an error), parses the environment via struct tags, applies defaults, then validates. **This package is the ONLY place that reads the environment** — every other package receives typed config values passed down from the bootstrap. Reading env anywhere else is forbidden.
