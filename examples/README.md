# examples — copy-paste skeletons

**Purpose.** Minimal, annotated skeletons for the recurring patterns in this
template — handler, service, repository, worker, middleware, CLI command, and
background job. Copy one, rename it, and fill in your types.

**Owner.** Whoever adds or changes a pattern in the real code keeps the matching
skeleton honest.

**Allowed content.** Markdown only. Each file is a short skeleton plus the rules
for that layer and a link to the real, working implementation it mirrors.

**Forbidden content.** No compiled `.go` files, no `go.mod`/`go.sum` changes, no
business logic. These are documentation, not a second copy of the code.

## Single source of truth

The real implementations in the repo are the source of truth — the skeletons here
only mirror them. When the two disagree, the code wins; update the skeleton to match.
Keeping the examples as Markdown (rather than compiled Go) is deliberate: a second
set of `.go` files would drift from the originals and quietly rot.

## The patterns

| Pattern | Skeleton | Real implementation |
|---------|----------|---------------------|
| HTTP handler | [handler.md](handler.md) | [`internal/http/user_handler.go`](../internal/http/user_handler.go) |
| Service (business logic) | [service.md](service.md) | [`internal/service/user.go`](../internal/service/user.go) |
| Repository (SQL over pgx) | [repository.md](repository.md) | [`internal/repository/user.go`](../internal/repository/user.go) |
| Worker | [worker.md](worker.md) | [`internal/worker/heartbeat.go`](../internal/worker/heartbeat.go) |
| Middleware | [middleware.md](middleware.md) | [`internal/http/middleware/middleware.go`](../internal/http/middleware/middleware.go) |
| CLI command | [cli-command.md](cli-command.md) | [`cmd/api/main.go`](../cmd/api/main.go) |
| Background job | [background-job.md](background-job.md) | [`internal/worker/`](../internal/worker/) |

## How to use a skeleton

1. Open the skeleton for the layer you are adding to, and open the real file it
   links to alongside it.
2. Copy the skeleton into the correct package (see **AI_PROJECT_STRUCTURE.md** for
   where each layer lives) and rename the types to your feature.
3. Fill in the body, keeping the layer's rules — a handler translates only, a
   service owns the rules, a repository owns the SQL.
4. Wire it up last in `cmd/api/main.go`, following the bootstrap ladder order.
5. Run **AI_REVIEW.md** before declaring the work done.

To add a whole feature end to end (migration → domain → repository → service →
handler → wiring → tests), follow **CLAUDE.md → "How to add a module"**, using each
skeleton for the corresponding layer.
