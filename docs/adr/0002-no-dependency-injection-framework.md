# 0002. No dependency-injection framework

- **Status:** Accepted
- **Date:** 2026-07-07
- **Deciders:** Template maintainers

## Context

The service is composed of layered components — configuration, logger, metrics,
database pool, Redis client, repositories, services, HTTP router, and workers —
that must be constructed in a specific order and passed to one another. Something
has to decide *how* those dependencies are created and connected.

The Go ecosystem offers several tools for this: compile-time wiring generators
(Google Wire), reflection-based containers (Uber Dig, Facebook/Uber FX), and
service locators. They promise to remove boilerplate from the composition root as
an application grows.

Against that, this template optimises for a codebase that is **explicit,
readable, and easy to reason about** for both humans and AI agents. The wiring
today is small and lives in one place: `run()` in `cmd/api/main.go` constructs
each dependency in order and hands it down. We need to decide whether to keep
wiring by hand or adopt a framework as the service grows.

## Decision

We will **wire dependencies explicitly in `main()`** (specifically the `run()`
function in `cmd/api/main.go`) and will **not** adopt a dependency-injection
framework or service locator.

- Each dependency is constructed with a plain constructor
  (`New…`) and passed to the next as an ordinary function argument or struct
  field (for example `RouterDeps`).
- The composition root is the single, ordered bootstrap ladder in `run()`:
  Config → Logger → Metrics → Database → Redis → Repositories → Services → HTTP
  → Workers → graceful shutdown.
- Consumers depend on **interfaces they declare themselves** (e.g. a service
  defines the repository contract it needs), which keeps components decoupled and
  testable without any container.
- Wire, Dig, FX, service locators, reflection-based injection, and package-level
  global singletons are forbidden (this is also listed among the template's
  forbidden patterns in `docs/ARCHITECTURE.md`).

## Consequences

**Positive**

- The entire object graph and its construction order are visible in one file,
  read top to bottom. There is no hidden magic, code generation step, or
  reflection to trace.
- Compilation catches wiring mistakes directly: a missing or mistyped dependency
  is a plain type error, not a runtime container panic.
- Testing is trivial — construct the exact fakes you need and pass them in; no
  framework setup, no container overrides.
- Startup order, resource lifetimes, and shutdown (`defer db.Close()`, etc.) are
  explicit and correct by construction.
- Lower cognitive load and no extra dependency to learn, upgrade, or debug — which
  also makes the codebase more predictable for AI agents working in it.

**Negative / trade-offs**

- The composition root grows as the application grows; `run()` gets longer with
  each new dependency. We accept this — a long but linear, explicit function is
  easier to understand than concise magic.
- Some manual boilerplate (writing constructors and passing arguments) that a
  framework would generate must be written by hand.
- Reordering the bootstrap ladder is a manual, careful edit rather than something
  a tool resolves.

**Neutral / follow-ups**

- If `run()` ever becomes unwieldy, the response is to extract small, explicit
  helper constructors (still plain functions) — not to introduce a container.
  Revisiting this decision would require a new ADR superseding this one.

## Alternatives considered

- **Google Wire (compile-time DI).** Generates the wiring code from provider
  sets. Rejected: adds a code-generation step and a `//go:build wireinject` dance,
  and the generated graph is less immediately readable than the hand-written
  ladder. The boilerplate it removes is small at this scale.
- **Uber Dig / FX (reflection containers).** Resolve dependencies at runtime via
  reflection. Rejected: wiring errors surface at startup rather than compile time,
  the control flow is implicit, and reflection-based DI is explicitly against this
  template's principles.
- **A hand-rolled service locator / global registry.** A package other code pulls
  dependencies from. Rejected: it reintroduces global mutable state, hides the
  dependency graph, and makes tests order-dependent.
- **Do nothing / decide later.** Rejected: leaving the composition style
  unspecified invites inconsistent ad-hoc wiring and globals to creep in. The
  constraint is worth stating up front.
