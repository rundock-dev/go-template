# Prompt: make an architectural decision

Copy the block below. Use it when a choice is significant enough that a future
maintainer will ask "why was it done this way?" — the output is a recorded ADR,
not just a chat answer.

---

You are helping make an architectural decision for the Go service
`github.com/rundock-dev/go-template`, and recording it as an Architecture
Decision Record (ADR). Read `docs/adr/README.md` and `docs/adr/template.md`
first, and skim the existing ADRs so your decision is consistent with them.

## The decision

- **Question:** `<the architectural choice to be made>`
- **Context / forces:** `<constraints, requirements, and pressures that make this a real decision>`

## What to do

1. **Frame the problem.** State the decision to be made and the forces at play —
   requirements, constraints, and what we're optimising for.
2. **Lay out the options.** Identify at least two realistic alternatives
   (including "do nothing" if relevant). For each, give the honest pros and cons
   in this codebase's context.
3. **Check it against our principles.** This template values explicit wiring over
   magic, standard library and small well-chosen dependencies over frameworks,
   clear layering, and testability. It forbids DI frameworks, ORMs, globals,
   `init()` side effects, `panic` as flow, and reflection-based DI. A proposal
   that fights these needs a strong, explicit justification — or it's the wrong
   proposal.
4. **Recommend and justify.** Pick one option and explain why it wins given the
   forces, and what we accept as the trade-off.
5. **Record it as an ADR.** Create `docs/adr/NNNN-<kebab-title>.md` using the
   next number in sequence, based on `docs/adr/template.md`. Fill in **Title,
   Status, Context, Decision, Consequences (good and bad), and Alternatives
   considered.** Set **Status: Proposed** for me to review; I'll move it to
   **Accepted** once agreed. If it replaces an earlier decision, set the old
   ADR's status to **Superseded by NNNN** and reference it.

## Guardrails

- An ADR records *why*, not a tutorial. Keep it concise and durable — it should
  still make sense in two years.
- Don't implement the decision in this step. Propose the ADR first; implementation
  is a separate task once the ADR is accepted.

## Report back with

- The recommended decision and a one-paragraph rationale.
- The new ADR file, ready for review.
