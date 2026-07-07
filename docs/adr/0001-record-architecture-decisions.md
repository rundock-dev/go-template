# 0001. Record architecture decisions

- **Status:** Accepted
- **Date:** 2026-07-07
- **Deciders:** Template maintainers

## Context

This repository is a template that other projects fork and grow. Over time it
accumulates deliberate architectural choices — explicit wiring instead of a DI
framework, hand-written SQL instead of an ORM, a typed error model, strict
layering. Those choices are only visible in the code as their *result*; the
*reasoning* is invisible and easily lost when the people who made the decision
move on.

Without a durable record, teams re-litigate settled questions, accidentally
undo decisions whose rationale they never saw, and cannot tell whether a
constraint is load-bearing or incidental. We need a lightweight, version-
controlled way to capture the "why" next to the code, without adopting heavy
process.

## Decision

We will record significant architectural decisions as **Architecture Decision
Records (ADRs)**, following the lightweight format popularised by Michael Nygard.

- ADRs live in `docs/adr/` as Markdown files named `NNNN-title.md` with a
  zero-padded, monotonically increasing number.
- Each ADR captures **Title, Status, Context, Decision, Consequences, and
  Alternatives considered**, using [`template.md`](template.md).
- ADRs follow a lifecycle: **Proposed → Accepted**, and later
  **Superseded** (by a newer ADR) or **Deprecated**. Accepted ADRs are
  immutable; a decision is changed by writing a new ADR that supersedes the old
  one, never by rewriting history.
- We write an ADR when a decision is significant or hard to reverse — not for
  routine, easily-changed choices. See [`README.md`](README.md) for the full
  convention.

This ADR is itself the first record, establishing the practice.

## Consequences

**Positive**

- The reasoning behind architectural constraints is preserved and discoverable.
- Newcomers can read *why* the template is shaped as it is, reducing repeated
  debates.
- Decisions are reviewed deliberately (via the Proposed → Accepted flow) rather
  than drifting in silently.

**Negative / trade-offs**

- A small ongoing discipline cost: significant decisions must be written up.
- Judgement is required about what counts as "significant"; some borderline
  decisions may be recorded that need not have been, and vice versa.

**Neutral / follow-ups**

- The [architecture prompt](../prompts/architecture.md) helps produce ADRs
  consistently.
- The ADR index in [`README.md`](README.md) must be kept current as ADRs are
  added.

## Alternatives considered

- **No formal record (status quo).** Rely on code, commit messages, and tribal
  knowledge. Rejected: rationale is not durable and is repeatedly lost.
- **A single running design document.** One growing file describing the
  architecture. Rejected: it blends current state with history, is prone to
  merge conflicts, and loses the "decision at a point in time" framing that makes
  superseding clear.
- **A wiki or external tool.** Rejected: it lives outside version control, drifts
  from the code, and is not reviewed alongside changes in pull requests.
