# ADR-007: Domain-driven multi-source architecture

**Status:** Accepted
**Date:** 2026-07-28
**Deciders:** @Jesse Molina

## Context

Pigskin's initial design centered the domain around Yahoo as the primary
source (League.Source enum, Player.ID = yahoo player key, PlayerListing
conflating per-league opinions with cross-league consensus). That
centering was source-shaped, not business-shaped.

Two forces have reframed the problem:

1. **Yahoo introduced a gated approval process for Fantasy Sports API
   access in 2026** (see ADR-008). Apps get tokens but every Fantasy
   endpoint returns 403 until Yahoo approves. Approval timeline is
   unknown.
2. **The pivot to alternative sources** (Sleeper for player universe,
   FantasyPros for consensus draft data, manual CSV for league imports)
   exposed that the domain was source-monogamous per aggregate — no
   vocabulary for "which source contributed which field," no way to
   swap sources without domain changes.

The correct DDD stance: sources are infrastructure. The domain expresses
the business problem (fantasy draft strategy). Sources plug in where
they fit. Sources changing year-to-year should not require domain
changes.

## Decision

Reshape the ontology around business concepts, not source availability.
Five specific choices:

### 1. Aggregate scope classified as cross-league (canonical/consensus) or per-league (competition-scoped)

| Cross-league | Per-league |
|---|---|
| Season | League |
| Player | Team |
| DraftProfile *(new)* | LeagueSettings |
| | Draft |
| | PlayerListing |

Cross-league aggregates can be built from sources like Sleeper +
FantasyPros without any specific-league-platform access. Per-league
aggregates require an adapter that speaks a specific competition
platform (Yahoo API, ESPN cookies, manual CSV import).

### 2. Player identity is a pigskin-owned synthetic UUID

`Player.ID` becomes `uuid.UUID`. Not source-anchored. Not Sleeper's key,
not Yahoo's key. Aliases live in `player_source_ids` (see #3).

Supersedes ADR-005's source-anchored identity — the pivot forces the
neutral-identity move earlier than v0.2.

### 3. Alias tables in the data layer resolve source IDs to canonical IDs

```sql
CREATE TABLE player_source_ids (
    source     TEXT NOT NULL,   -- 'sleeper', 'yahoo', 'espn', 'manual'
    source_id  TEXT NOT NULL,
    player_id  UUID NOT NULL REFERENCES players(id),
    PRIMARY KEY (source, source_id)
);

CREATE TABLE league_source_ids (
    source     TEXT NOT NULL,
    source_id  TEXT NOT NULL,
    league_id  UUID NOT NULL REFERENCES leagues(id),
    PRIMARY KEY (source, source_id)
);
```

Adapters resolve source IDs → canonical IDs via a private helper inside
each `internal/data/{source}/` package. Domain aggregates carry only
the canonical UUID; source IDs are infrastructure state, never exposed
on domain types.

**Alternative — a domain `identity.PlayerResolver` service** that
mediates resolution — is deferred to v0.2. Adopt when ≥3 adapters need
the same resolution logic OR when create-if-new requires business
rules. Migration path is straightforward (extract private helper into
interface).

### 4. Source is not a domain concept

Drop `League.Source` enum. Sources appear only:
- In adapter package names (`internal/data/sleeper`, `.../yahoo`, ...)
- In alias table `source` columns (data-layer state)
- In biz priority config (see #5)

Domain aggregates have no `Source` field, no `SourceKind` type, no
source vocabulary. If the business ever needs to know "which platform
does this league live on," that's a metadata query on the alias table
via a service method — not a domain aggregate field.

### 5. Composition of multi-source aggregates happens in biz, not in adapters or domain

Adapters remain single-source Readers. Each returns a domain-shaped
value populated only with the fields that source knows about. Biz owns
the merge:

- **Priority config per attribute** in biz — declarative:
  `player.injury_status: [sleeper, espn]` means "use Sleeper's value if
  present; else ESPN's; else zero."
- **Merge helper** in biz — walks priority list per field, first
  non-empty wins.
- **Single Writer call** — biz produces the merged aggregate; postgres
  Writer persists.

Adapters never call the Writer directly. Only biz does. This prevents
accidental last-write-wins across sources.

**Enforcement — start with convention (Level 1):** documented contract,
same domain type on both sides of biz. Upgrade to type-enforced
(Level 2 — introduce `PartialPlayer` etc.) when the first real
multi-source aggregate lands OR when an adapter accidentally writes
directly. Full mechanics in
`.claude/memory/notes/multi-source-composition.md`.

### 6. DraftProfile splits from PlayerListing

Previous PlayerListing conflated two business concepts under one
aggregate:
- **Per-league opinion** (my Yahoo league's ADP, ranking, availability)
  — requires league-platform access
- **Cross-league consensus** (public ADP, expert rank, projected
  points) — sourceable from FantasyPros / Sleeper trending / etc.

Split into two aggregates:

- **PlayerListing** *(scope reduced)* — competition-scoped only.
  Identity: `(league_id, player_id)`. Fields: league-specific
  availability, on_team_id, league-specific rank/ADP if the platform
  publishes them. Parked with League until a league adapter unblocks.
- **DraftProfile** *(new)* — cross-league consensus. Identity:
  `(player_id, season_id, scoring_format)`. Fields: consensus ADP,
  positional rank, projected season points, ownership %. Fed by
  FantasyPros and similar. Shippable in v0.1.0.

Field names may overlap (`adp` in both) — aggregate scope is the
disambiguator, documented via aggregate docstrings.

## Consequences

- **~60% of the Phase 3 code survives, ~40% gets revised.** Package
  structure, Reader/Writer split, aggregate boundary rules, sync-order
  concept, mirror-only stance, postgres impl pattern, migration/
  Taskfile patterns all unchanged. Player/League/Team/Draft IDs
  change from string to UUID; `League.Source` enum dropped; alias
  tables added; DraftProfile aggregate added; Yahoo adapter rewrites
  translation to use alias resolution.

- **The cross-league bucket ships in v0.1.0** with Sleeper (Player)
  and FantasyPros (DraftProfile) adapters. Draft prep tool is
  functional without any league-platform access.

- **The per-league bucket unblocks on the timeline of whichever league
  adapter arrives first** — Yahoo API approval, ESPN cookie adapter,
  or manual CSV import. No aggregate parking beyond what already
  applies.

- **ADR-005 (source-anchored player identity) is superseded.** Player
  identity is now synthetic UUID + alias table. The v0.2 aliasing
  work described in ADR-005 lands as part of v0.1.0.

- **`League.Source` removal simplifies the domain but shifts the
  "which platform does this league live on?" question to infrastructure
  metadata.** Any UI element that shows "this league is on Yahoo" queries
  `league_source_ids`, not the League aggregate.

- **Composition logic in biz doesn't exist yet** because v0.1.0 is
  single-source per aggregate. Anticipating multi-source keeps the
  seam clean — when it arrives, adapters/domain/postgres are unchanged;
  only biz gains a merge helper + priority config.

- **Sources can change without domain churn.** ESPN adds an adapter;
  Yahoo access lands; Sleeper deprecates a field — none of these
  require domain rewrites. Only adapters and biz priority config
  change. This is the payoff.

## Alternatives Considered

- **Sleeper-anchored Player identity** (Player.ID = sleeper_id) —
  rejected. Same class of source-leak as Yahoo-anchoring, just with
  a different favorite. Synthetic UUID keeps identity neutral.
- **Per-attribute source columns on domain aggregates** (fat
  aggregate, source recorded per field) — rejected as premature.
  Adds complexity without a business feature demanding it. Deferred;
  can be added as infrastructure sidecar without domain change.
- **Source as first-class domain type** (`Source` struct with
  capabilities, health, versioning) — rejected as premature. Source
  is infrastructure. Introduce when a business feature needs to
  reason about sources (e.g., "user selects which sources to trust").
- **Source-shadow tables** (`players_from_sleeper`, `players_from_yahoo`
  with raw ingests; merged canonical view) — deferred. Provides full
  audit + rollback at 2x storage cost. Adopt if audit becomes a
  business requirement.
- **Keep PlayerListing as-is with source-agnostic consensus data mixed
  in** — rejected. The two scopes have different data sources,
  different freshness cycles, different queries. Splitting is the
  honest model.

## References

- ADR-002 — bounded contexts + anti-corruption seam (unchanged; this
  ADR builds on it)
- ADR-003 — Reader/Writer capability split (unchanged; still applies
  per aggregate)
- ADR-005 — Player identity (superseded by this ADR's decision #2)
- ADR-006 — mirror-only scope (unchanged; adapters remain read-only)
- ADR-008 — Yahoo Fantasy API access gating (companion; explains the
  timeline that made this pivot necessary)
- `.claude/memory/notes/multi-source-composition.md` — deeper mechanics
  of composition, provenance options, enforcement levels, migration
  paths
- `docs/design/ontology.md` — requires revision to match this ADR
