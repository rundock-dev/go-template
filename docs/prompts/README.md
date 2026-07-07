# Prompt library

Reusable, copy-paste prompt templates for driving an AI coding agent through
common tasks in this template. Each prompt encodes the architecture, conventions,
and review bar of `github.com/rundock-dev/go-template` so the agent stays inside
the guardrails instead of reinventing them.

## How to use

1. Open the prompt that matches your task.
2. Copy it into your agent session.
3. Replace every `<placeholder>` (for example `<feature-name>`, `<bug-summary>`)
   with the specifics of your task.
4. Delete any steps that genuinely do not apply, but keep the reminders about
   forbidden patterns and the review checklist.

These prompts assume the agent can read the repository, including
[`docs/ARCHITECTURE.md`](../ARCHITECTURE.md) and the other guides in
[`docs/`](../README.md). They are guidance, not a substitute for review — always
read the diff before merging.

## Index

| Prompt | Use it when you want to… |
|--------|--------------------------|
| [feature.md](feature.md) | Implement a new feature or module end to end, layer by layer. |
| [bugfix.md](bugfix.md) | Fix a bug: reproduce, find the root cause, add a failing test, fix at the choke point. |
| [refactor.md](refactor.md) | Restructure code safely without changing behaviour or leaking scope. |
| [review.md](review.md) | Review a change against architecture, tests, docs, errors, logging, performance, and security. |
| [security.md](security.md) | Run a security pass over a change or the whole service. |
| [performance.md](performance.md) | Investigate and improve performance, measuring before and after. |
| [migration.md](migration.md) | Write a database migration and wire the schema change through the repository. |
| [release.md](release.md) | Cut a versioned release with a changelog and a green CI gate. |
| [architecture.md](architecture.md) | Make an architectural decision and record it as an ADR. |

Architectural decisions produced via [architecture.md](architecture.md) are
stored as ADRs under [`docs/adr/`](../adr/README.md).
