# ADR-005: Player identity — source-anchored, aliases deferred

**Status:** Superseded by ADR-007 (2026-07-28)
**Date:** 2026-07-24
**Deciders:** @Jesse Molina

> **Superseded:** The "when a second source lands" trigger this ADR
> anticipated arrived earlier than expected (Yahoo API access gating
> per ADR-008 forced a pivot to Sleeper as primary Player source in
> v0.1.0). ADR-007 supersedes this decision: Player identity is now
> a pigskin-owned synthetic UUID from day one, with source keys in a
> `player_source_ids` alias table. The migration path this ADR
> anticipated is now the shipping design. Historical record preserved
> below for context.

## Context

A real NFL player (e.g., Patrick Mahomes) has different identifiers across fantasy platforms:

- Yahoo: `nfl.p.30977`
- ESPN: `3139477`
- Sleeper and others: different again

When pigskin only sources from one platform (v0.1.0: Yahoo only), the platform-native identifier is sufficient — one player, one key, no reconciliation needed. When a second source is added (potentially v0.2+), the same real player has two identifiers and pigskin must reconcile them to avoid duplication and enable cross-source reasoning.

The user has stated uncertainty about whether a second source will be added ("later we may or may not"). Building reconciliation infrastructure now costs code today for value that may never materialize.

## Decision

**v0.1.0**: Source-anchored player identity. `Player.ID = yahoo_player_key`. Single-source, no aliases, no reconciliation. The `players` table primary key is the yahoo key directly.

**Deferred (documented for future ADR)**: When a second source is added, introduce a synthetic `Player.ID` (UUID) and a `player_aliases` table:

```
player_aliases (
  player_id     UUID FK,
  source        TEXT,          -- 'yahoo' | 'espn' | ...
  external_key  TEXT,
  UNIQUE (source, external_key)
)
```

Migration path: add UUID column to `players`, backfill from yahoo keys, insert alias rows for existing data, add FK columns pointing to `players.id`, deprecate direct yahoo-key references.

Domain code should treat `Player.ID` as opaque so this migration doesn't ripple through the codebase.

**Status is Proposed**: the "when a second source lands" trigger is uncertain. If we commit to multi-source, this ADR gets ratified as Accepted (or superseded by a synthetic-IDs-from-day-one ADR).

## Consequences

- **v0.1.0 code is simpler** — no alias table, no lookup indirection, no synthetic ID generation.
- **Documented migration path** — not a rewrite, a known evolution.
- **Domain code that treats IDs as opaque strings is safe** across the migration.
- **Any code that assumes "player ID is the yahoo key" would be broken** by the migration — flag and refactor at that point.

## Alternatives Considered

- **Synthetic IDs + aliases from day one.** Rejected as premature. Costs code today for optionality that may never be exercised.
- **Composite key `(source, external_key)` as the primary identity.** Rejected — multi-column FKs are painful to work with in Go and in postgres query surface.

## References

- `docs/design/ontology.md` — Player aggregate section notes this identity strategy
- Related: ADR-002 (bounded contexts) — Player is a domain concept, not a Yahoo concept, even when the ID is Yahoo-derived
