# Architecture Decision Records

This directory holds the **Architecture Decision Records (ADRs)** for
`github.com/rundock-dev/go-template`. An ADR is a short document that captures one
significant architectural decision: the context that forced it, the decision we
made, and the consequences we accept as a result.

We record decisions so that the *reasoning* survives — six months later, "why is
there no DI framework?" has a written answer instead of a shrug. Code shows what
we did; ADRs explain why.

## When to write one

Write an ADR when a decision is **significant and hard to reverse**, or when it
constrains future work. For example:

- Choosing (or rejecting) a framework, library, or major dependency.
- Establishing a structural rule — layering, dependency direction, error model.
- A cross-cutting convention every contributor must follow.
- Anything you'd expect a newcomer to ask "why is it done this way?" about.

You do **not** need an ADR for routine, easily-reversed choices — a variable
name, a local refactor, or adding one more field to a struct.

## Naming & numbering

- One file per decision: `NNNN-title-in-kebab-case.md`.
- `NNNN` is a zero-padded, monotonically increasing number
  (`0001`, `0002`, …). Numbers are never reused, even if an ADR is superseded.
- The title is a short noun phrase describing the decision, e.g.
  `0002-no-dependency-injection-framework.md`.
- Start each new ADR from [`template.md`](template.md).

## Lifecycle

An ADR moves through these statuses:

- **Proposed** — drafted and under discussion; not yet in force.
- **Accepted** — agreed and in effect. This is the steady state.
- **Superseded by NNNN** — replaced by a later decision. The ADR stays in the
  directory (we never delete history); update its status to point at the ADR that
  replaced it, and reference this one from the new ADR.
- **Deprecated** — no longer relevant, but not directly replaced.

ADRs are immutable once accepted: to change a decision, write a **new** ADR that
supersedes the old one rather than editing the original. Small clarifications
(typos, links) are fine.

## Index

| ADR | Title | Status |
|-----|-------|--------|
| [0001](0001-record-architecture-decisions.md) | Record architecture decisions | Accepted |
| [0002](0002-no-dependency-injection-framework.md) | No dependency-injection framework | Accepted |

## Creating a new ADR

Use the [architecture prompt](../prompts/architecture.md) to work through the
decision and generate the record, or copy [`template.md`](template.md) by hand.
Give it the next number, set the status to **Proposed**, and add a row to the
index above.
