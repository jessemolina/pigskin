# ADR-002: Bounded contexts and anti-corruption seam

**Status:** Accepted
**Date:** 2026-07-24
**Deciders:** @Jesse Molina

## Context

pigskin integrates with Yahoo Fantasy (v0.1.0) and potentially ESPN (v0.2+). Yahoo's wire model is dense: nested JSON with numbered string keys (`fantasy_content.league[0].players.{index}.player[0]`), platform-specific identifiers (`game_key`, `league_key`, `player_key`), and vocabulary that reflects Yahoo's implementation rather than the fantasy football domain we want to reason about. Adopting Yahoo's shape directly would leak platform vocabulary into every layer and make future source integration require pervasive rewrites.

The mentaurolabs `service/internal/internal.md` rule pattern (reference: `fun/internal/data/dfhack/`) shows external HTTP APIs implementing domain repository interfaces, with translation happening inside the adapter package.

## Decision

Split into two bounded contexts, physically separated by top-level directory:

1. **Source integration context** (per platform):
   - `pkg/{platform}/` — raw wire client (OAuth, rate limiting, pagination, wire types like `yahoo.Player`, `yahoo.League`). Portable, no pigskin imports.
   - `internal/data/{platform}/` — per-aggregate adapters that implement domain repository interfaces. Translation from wire types to domain models lives here as private helpers.

2. **Fantasy planning context**:
   - `internal/domain/` — aggregates in pigskin's vocabulary (Season, League, Player, PlayerListing, Draft). One directory per aggregate root, per rules.
   - `internal/biz/sync/` — orchestrator that consumes domain interfaces only. Never imports `pkg/yahoo/`.

`internal/data/{platform}/{aggregate}.go` is the only code that imports both `pkg/{platform}/` and `internal/domain/{aggregate}/`. This is the sole anti-corruption seam.

Full aggregate model, vocabulary table, and boundary rules are in `docs/design/ontology.md`.

## Consequences

- **Adding ESPN in v0.2+ is symmetric**: new `pkg/espn/` + `internal/data/espn/` adapters implementing the same domain interfaces. Zero changes to domain, biz, or api layers.
- **Handlers and biz never see Yahoo vocabulary** — reduces cognitive load and prevents Yahoo's quirks from spreading.
- **`pkg/yahoo/` stays portable** — could be extracted as a standalone library if that becomes valuable.
- **Slight adapter proliferation** — one file per aggregate per platform. Cost is modest and cohesive.

## Alternatives Considered

- **Single-context (pigskin adopts Yahoo's vocabulary directly).** Rejected: locks us to Yahoo forever; ESPN integration would be a rewrite.
- **Translation in `internal/biz/sync/translate.go` (anti-corruption owned by biz).** Rejected: puts wire-model knowledge in the wrong layer per the fun/dfhack precedent; sync becomes bigger than it needs to be.
- **`pkg/yahoo/` implements domain interfaces directly (no `internal/data/yahoo/` layer).** Rejected: forces `pkg/yahoo/` to import domain packages, losing portability.

## References

- `docs/design/ontology.md` — full domain model and vocabulary
- MentauroLabs `dot-claude/rules/service/internal/internal.md` — data-layer implementation pattern
- `fun/internal/data/dfhack/` — reference implementation of external-API-as-repository
