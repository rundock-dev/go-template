# Prompt: performance work

Copy the block below. The rule is simple: measure first, change one thing, measure
again. No speculative optimisation.

---

You are improving the performance of the Go service
`github.com/rundock-dev/go-template`. Read `docs/ARCHITECTURE.md` first. Never
optimise on a hunch — establish a baseline measurement, form a hypothesis, make
one targeted change, and re-measure to prove it helped.

## Target

- **What is slow / expensive:** `<endpoint, query, or code path>`
- **Symptom & goal:** `<e.g. p99 latency, throughput, allocations/op, memory — and the target>`

## Method

1. **Benchmark first.** Write a Go benchmark (`func BenchmarkXxx(b *testing.B)`)
   or a load test that reproduces the hot path, and capture a baseline:
   `go test -bench=<Name> -benchmem -run=^$ ./<pkg>`. Record ns/op, B/op, and
   allocs/op. For allocation and CPU questions, capture a profile
   (`-cpuprofile` / `-memprofile`) and read it with `go tool pprof`. Do not
   proceed until you have numbers.
2. **Find the real cost.** Let the profile — not intuition — point to the
   bottleneck. State the hypothesis explicitly before changing anything.
3. **Apply one change, then re-measure.** Change a single thing and re-run the
   same benchmark. Compare before/after and keep the change only if it measurably
   helps. Revert changes that don't.

## Where the wins usually are here

- **Avoid N+1 queries.** Fetch sets in one round trip (`WHERE id = ANY($1)` /
  a join) instead of a query per row in a loop. This is the most common win.
- **pgx pool tuning.** The pool is configured in `internal/config`
  (`DB_MAX_CONNS`, `DB_MIN_CONNS`, `DB_MAX_CONN_LIFETIME`, `DB_CONNECT_TIMEOUT`).
  Size `MaxConns` to the database's capacity and the workload — too few starves
  concurrency, too many overwhelms Postgres. Measure pool wait time before
  changing it.
- **Context deadlines.** Ensure every query and outbound call carries the request
  context so slow work is cancelled rather than piling up. Add explicit
  `context.WithTimeout` for operations that must not run unbounded.
- **Allocation reduction.** Preallocate slices with a known capacity
  (`make([]T, 0, n)`), reuse buffers, avoid unnecessary interface boxing and
  per-request allocation in hot paths. Stream large result sets rather than
  loading them fully into memory.
- **Indexes.** Confirm the query planner uses an index (`EXPLAIN ANALYZE`); add a
  migration for a missing index rather than working around it in Go.

## Guardrails

- Do not sacrifice correctness, readability, or the layering for a micro-win.
  A change that violates the architecture is not worth the nanoseconds.
- Keep `go test ./...` (and integration tests) green.
- No new caching layer or premature abstraction without evidence it's needed.

## Report back with

- Baseline numbers, the hypothesis, the change, and the after numbers
  (before → after, with the benchmark command used).
- Any change you tried and reverted because it didn't help.
