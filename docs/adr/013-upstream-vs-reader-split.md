# ADR-013: Upstream vs Reader — split canonical-store reads from source ingestion

**Status:** Accepted
**Date:** 2026-07-29
**Deciders:** @Jesse Molina
**Amends:** ADR-003 (Reader/Writer capability split)

## Context

ADR-003 introduced `Reader` / `Writer` / `ReadWriter` per aggregate.
Every backing store — postgres (canonical) and every source adapter
(Yahoo, FantasyPros, Sleeper, ...) — is asked to implement `Reader`.

Postgres satisfies `Reader` naturally: a `Get(canonicalUUID)` is a
primary-key lookup; `List(filter)` is a canonical-store scan; both
are cheap and cache-friendly.

Source adapters do not satisfy `Reader` naturally:

- The upstream API is keyed on wire-native identifiers, not pigskin's
  canonical UUIDs. `Get(canonicalUUID)` requires an alias-table lookup
  to recover the wire ID, then a wire fetch. FantasyPros in particular
  has no single-item endpoint — you fetch a position slice and filter,
  which is O(N).
- The upstream API is what pigskin syncs *from*, not what pigskin
  serves reads *from*. Nothing in biz or api asks a source adapter
  for a specific canonical UUID — biz calls `Reader.List` during a
  sync to receive partials, merges them (per ADR-007 §5), and writes
  through postgres. Query-side reads always hit postgres (or, later,
  a cache in front of postgres).

The `Yahoo` precedent — `Reader.Get(uuid)` returning `"not supported"`
— documented the mismatch honestly but forced source adapters through
an interface shape that does not fit them. Adding FantasyPros as a
second source made the smell obvious: the two adapters have zero
callers of `Get` and both would have to carry the `NotSupported` hack.

Cache and event futures make the mismatch worse:

- **Cache decorator (Redis, future v0.2+)** sits in front of postgres,
  satisfying the same `Reader` interface. `Get` is the cache's
  primary access pattern. If source adapters also claim to satisfy
  `Reader`, the interface conflates two very different guarantees.
- **Events (v0.2+)** fire from `Writer.Save`. They do not affect the
  read side, but they make clear that source ingestion is a
  *command-side* activity — not a query-side one.

## Decision

Split `Reader` into two distinct interfaces per aggregate:

### 1. `Reader` — canonical-store reader

Unchanged shape; unchanged consumers. Postgres implements it; a future
cache decorator will implement it too.

```go
type Reader interface {
    Get(ctx context.Context, k <Key>)   (*T, error)
    List(ctx context.Context, f Filter) ([]*T, error)
}
```

### 2. `Upstream` — source-adapter reader

`List`-only. Returns partial `*T` values populated with only the
fields the source knows about; biz merges partials per ADR-007 §5.

```go
type Upstream interface {
    List(ctx context.Context, f Filter) ([]*T, error)
}
```

### 3. `Writer` and `ReadWriter` unchanged

Postgres continues to satisfy `Writer` (upsert of merged values) and
`ReadWriter` (`Reader` + `Writer`). Source adapters have no `Writer`
counterpart — they don't originate data.

### 4. Which aggregates get `Upstream`?

Only aggregates with source adapters in v0.1.0+ scope:

- `player` — Sleeper (Phase 4+), FantasyPros (this ADR), Yahoo (parked)
- `playerweekview` — FantasyPros primary, Claude/ChatGPT scouts (v0.2)
- `league`, `draft`, `playerlisting` — Yahoo (parked); add `Upstream`
  when the adapter unblocks
- `season`, `playerweekstat` — no source adapters yet (canonical /
  v0.2 deferred); no `Upstream` interface required

Aggregates that do not need `Upstream` today do not get one. Adding
one later is trivial.

## Consequences

- **Domain layer** — each `Upstream`-shaped aggregate gains one type
  in `repository.go`. `Reader` stays as-is; postgres impls unchanged.
- **Source adapters** — the "Reader with Get returning NotSupported"
  hack disappears. Yahoo's `PlayerReader.Get` retracted; FantasyPros'
  adapter satisfies `Upstream` directly with no forced no-op methods.
- **Biz layer** — Phase 4e's `SyncService` constructor accepts
  `Upstream` (not `Reader`) for its source parameters. Registry's
  `*aggregate.Service` field types unchanged — they wrap the postgres
  `ReadWriter`.
- **Cache decorator (v0.2+)** — wraps `Reader`, does not touch
  `Upstream`. Same shape as postgres — a drop-in.
- **Documentation** — `docs/design/ontology.md` §"Multi-source
  composition" already describes the pattern in prose; the interface
  split makes the pattern type-enforced.
- **Migration cost paid now** — two-interface split touches:
  - Domain: `player/repository.go`, `playerweekview/repository.go` —
    add `Upstream` (small, no logic change).
  - Adapter: `internal/data/yahoo/player.go` — drop `Get`; declare
    `Upstream` conformance via a `_ = (Upstream)(nil)` assertion.
  - No biz-layer changes required in this ADR — `Registry` still
    holds `Service` wrappers around `ReadWriter`. `SyncService` is a
    Phase 4e concern.
  - Postgres impls unchanged — they satisfy the unchanged `Reader`
    interface identically.

## Alternatives Considered

- **Keep the single `Reader` interface; document that source adapters'
  `Get` returns `NotSupported`.** Rejected. The precedent already
  exists (Yahoo) and the smell has already been noted. Two sources
  makes the smell too loud to keep ignoring.
- **Uniform "everything is a store" — source adapters implement `Get`
  via alias lookup + wire fetch.** Rejected. FantasyPros has no
  single-item endpoint, so `Get(uuid)` would require a `List` and
  filter — expensive and wasteful. And there are no callers.
- **CQRS split at the biz layer.** Considered. The split proposed
  here is CQRS-lite — `Upstream` is command-side (source of new
  state), `Reader` is query-side. Full CQRS (separate write model,
  event sourcing) is deferred.

## References

- ADR-002 — Bounded contexts + anti-corruption seam (adapter is the
  seam; `Upstream` names the seam's shape)
- ADR-003 — Reader/Writer split (**this ADR amends** — introduces the
  third interface `Upstream`)
- ADR-006 — Mirror-only scope (source adapters carry no write
  capability regardless)
- ADR-007 — Multi-source architecture (§5's biz merge over partials
  is exactly what `Upstream.List` returns)
- ADR-012 — FantasyPros Premium API as primary numeric source (the
  second source that made this split necessary)
- `.claude/memory/notes/multi-source-composition.md` — the design
  discussion that shaped `Upstream` in prose form
