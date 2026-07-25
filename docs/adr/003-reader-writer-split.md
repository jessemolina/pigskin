# ADR-003: Reader/Writer capability split on domain repos

**Status:** Accepted
**Date:** 2026-07-24
**Deciders:** @Jesse Molina

## Context

Two implementations satisfy each aggregate's domain repository interface:

- **Yahoo** — read-only from pigskin's perspective (v0.1.0 does not write back to Yahoo)
- **Postgres** — read-write (canonical storage for synced data)

If both must satisfy a single fat `Repository` interface that includes `Save(ctx, T) error`, the Yahoo implementation has to either no-op or panic on `Save`. That is an interface lie — the type system says "this can save" but the reality is "not really." Consumers cannot type-check capability without inspecting the concrete implementation.

## Decision

Split each aggregate's repository into three interfaces:

```go
type Reader interface {
    Get(ctx context.Context, id string) (T, error)
    List(ctx context.Context, filter Filter) ([]T, error)
}

type Writer interface {
    Save(ctx context.Context, t T) error
    Delete(ctx context.Context, id string) error
}

type ReadWriter interface {
    Reader
    Writer
}
```

Yahoo adapters implement `Reader` only. Postgres adapters implement `ReadWriter`. Consumers declare the minimum capability they need in their constructors — e.g., `sync.Service` takes yahoo-side `Reader`s and postgres-side `Writer`s explicitly.

## Consequences

- **Compile-time capability enforcement** — the type system knows which impls can write.
- **Sync's constructor is honest** — source-side and sink-side are visibly distinct arguments.
- **Slight interface proliferation** — 3 interfaces per aggregate instead of 1. Modest overhead; each is small.
- **Domain-service constructors** typically take `ReadWriter` (they read to validate, write to persist). Handlers typically take `Reader`.

## Alternatives Considered

- **Fat single interface with `Save()` no-op on Yahoo.** Rejected: surprising failure mode; no way to prevent a caller from getting a "silent success" write to Yahoo.
- **Two separate concrete types (`yahoo.LeagueSource` vs `postgres.LeagueRepository` with unrelated types).** Rejected: sync would need two type systems for the same conceptual entity, and translation would need to happen at every call site instead of once inside the adapter.

## References

- `docs/design/ontology.md` — aggregate list; interfaces defined per aggregate
- Related: ADR-002 (bounded contexts) — translation happens inside `internal/data/{platform}/{aggregate}.go` before the Reader returns domain values
