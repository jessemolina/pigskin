# ADR-011: PlayerWeekView supersedes DraftProfile; week=0 unifies preseason and in-season

**Status:** Accepted
**Date:** 2026-07-28
**Deciders:** @Jesse Molina
**Amends:** ADR-007 §6 (DraftProfile naming + identity)

## Context

ADR-007 §6 introduced `DraftProfile` as the cross-league consensus
aggregate — identity `(player_id, season_id, scoring_format)`, fields
covering ADP, positional rank, projected season points, ownership
percentage. The intent was to separate cross-league analytical data
from per-league `PlayerListing`.

Two forces have surfaced since:

1. **The name `DraftProfile` implies a scope narrower than the
   aggregate actually needs to cover.** Draft-prep is week zero; the
   same analytical shape (rank, projection, tier, verdict, matchup
   context) evolves week-by-week through the season. Under
   "DraftProfile" naming, an in-season week-3 ranking has no natural
   home — either shoehorned into DraftProfile (wrong name) or
   duplicated into a parallel aggregate (redundant).

2. **The industry benchmark validates a unified week-scoped shape.**
   FantasyPros' `/nfl/{season}/consensus-rankings` endpoint keys on
   `(season, week, position, scoring, type)` where `week=0` is the
   season/draft snapshot and `week=1..18` are in-season snapshots.
   Same response envelope, same fields, different query. Their whole
   product model rests on this equivalence. Sleeper's trending endpoints
   follow the same pattern. Yahoo/ESPN internally do the same, but
   don't publicly expose the week=0 concept because their platforms
   dispose of pre-draft data once the draft completes.

The user's own framing during the design conversation independently
converged on "draft = week 0." That framing is not novel; it's the
standard the mature aggregators already implement.

Additionally, in-season "scout data" (injury context, snap-count
trend, matchup outlook) has the same identity grain and update
cadence as in-season rankings — combining them into one weekly view
of a player is the natural DDD read, not two parallel aggregates.

## Decision

Rename `DraftProfile` to `PlayerWeekView` and extend its identity to
include `week`. Absorb analytical fields (tier, commentary, verdict,
breakout indicator, team-context grades) into the same aggregate.
Week=0 populated pre-draft; weeks 1..N populated in-season.

### 1. Rename and identity

- `DraftProfile` → **`PlayerWeekView`**
- Package: `internal/domain/draftprofile/` → `internal/domain/playerweekview/`
- Identity: `(season_id, week, player_id, scoring_format)` where
  `week` is `int` with `0` reserved for the preseason/draft snapshot
  and `1..22` covering regular season + playoffs

### 2. Field shape

Extended from ADR-007 §6's original list to cover both preseason and
in-season use cases:

```
PlayerWeekView
  identity: (season_id, week, player_id, scoring_format)

  # Ranking (universal across preseason + in-season)
  rank_ecr, rank_min, rank_max, rank_stddev
  position_rank
  tier                          # numeric per FantasyPros; enum overlay optional

  # Draft-only (week=0)
  adp, adp_stddev

  # Projections (universal)
  projected_points              # weekly or season, per week context

  # Analytical (from LLM scouts + expert notes)
  narrative_tier                # "elite" | "starter1" | ... enum
  commentary                    # prose
  verdict_tag                   # short label
  is_breakout                   # bool

  # Ownership / market signal
  ownership_pct                 # from FantasyPros player_owned_avg

  # Team context (denormalized from team-level analysis)
  team_ol_grade, team_defense_grade, team_fantasy_env_grade

  last_synced_at
```

Fields are optional per source contribution. Biz merges partial
`PlayerWeekView` values from multiple Reader adapters per ADR-007 §5's
composition pattern.

### 3. Week semantics

- `week = 0` — preseason snapshot. ADP is populated; weekly-specific
  fields (matchup rating if we add it) are not.
- `week = 1..18` — regular-season weekly snapshot. ADP is stale/null;
  ranking + projection reflect that week's context.
- `week = 19..22` — playoff weeks (wildcard through Super Bowl).
  Populated only for playoff-eligible players in leagues whose
  playoffs extend that far.

Historical weeks are never deleted. Querying "how did Bijan's tier
evolve week-over-week" is a straightforward `WHERE player_id = ? ORDER
BY week` query.

### 4. Relationship to `PlayerWeekStat`

`PlayerWeekView` (analytical view — rank, projection, opinion) and
`PlayerWeekStat` (real NFL stats — introduced by ADR-010) share the
`(season_id, week, player_id)` correlation but are separate aggregates:

- Different update cadences — rankings shift with news; stats update
  post-game
- Different sources — FantasyPros consensus vs. FantasyPros / Sleeper
  stats
- Different queries — draft prep uses view; scoring compute uses stat

Join at query time when needed ("show me week 3 projections
side-by-side with actual points"). Aggregates stay separate.

### 5. Relationship to `PlayerListing`

Unchanged from ADR-007 §6. `PlayerListing` remains per-league
(`(league_id, player_id)`, per-league availability + on_team_id +
league-published per-league ADP if any). `PlayerWeekView` remains
cross-league. The two answer different questions ("is this player on
my Yahoo league's waiver wire?" vs. "what's this player's consensus
tier this week?").

## Consequences

- **`internal/domain/draftprofile/`** package is renamed to
  `internal/domain/playerweekview/` before the aggregate ships. Since
  ADR-007 §6 was never implemented, this is a pre-code rename — no
  migration, no rename churn in downstream code.
- **Postgres table**: `draft_profiles` → `player_week_views`. Column
  `week INT NOT NULL DEFAULT 0` added to primary key. Migration
  `0004_player_week_view` (or wherever the sequential number lands
  when it's written).
- **Ontology doc** (`docs/design/ontology.md`) updated to reflect the
  rename + new aggregate boundary. Section rewrite, not a new
  section.
- **`.claude/skills/loading-scout`** — the deferred loader targets
  `PlayerWeekView` (not `DraftProfile`). Skeleton body updated.
- **Analytical scout data (tier, commentary, verdict, breakout)
  becomes fields on `PlayerWeekView`, not their own aggregates.**
  Aligned with the DDD walk conclusion that scout-shaped aggregates
  weren't in the ubiquitous language.
- **`(season, week, player, scoring_format)` composite key is wide but
  correct.** Alternative single-UUID surrogate was considered; the
  composite is more informative and matches how the data is queried
  (always by some subset of the composite).
- **`scoring_format` in the identity means preseason ADP for PPR and
  Half-PPR are separate rows.** Analytical fields (tier, commentary)
  may be identical across formats — some duplication is accepted.
  Alternative was splitting into two aggregates (numeric-per-format,
  analytical-per-season); rejected as premature optimization.

## Alternatives Considered

- **Keep `DraftProfile` naming; add a sibling `WeeklyView`
  aggregate.** Rejected. Two aggregates with the same identity grain
  and similar fields, split only by "when in the season" — that's the
  data driving the aggregate shape, not the business. FantasyPros'
  unified shape validates the single-aggregate move.
- **Combine `PlayerWeekView` and `PlayerWeekStat` into one wide
  aggregate.** Rejected. Different cadences, different sources, and
  different consumers argue for separation. The identity overlap is
  handled by join at query time.
- **Drop `scoring_format` from identity; store scoring-specific data
  as denormalized columns (adp_std, adp_ppr, adp_half).** Rejected.
  Explodes the column count and makes future format additions (SuperFlex,
  Dynasty) invasive.
- **Rename to `PlayerProfile` (drop the `Week`).** Considered.
  Rejected because dropping `Week` obscures the week-scoped identity
  and reads like "static player profile" — same trap `DraftProfile`
  falls into, different word.

## References

- ADR-002 — bounded contexts (domain layer aggregate discipline)
- ADR-003 — Reader/Writer split (`PlayerWeekView` has adapter-per-source
  Readers; postgres is ReadWriter)
- ADR-006 — mirror-only scope (as amended by ADR-010)
- ADR-007 §6 — original DraftProfile split from PlayerListing; this
  ADR extends the identity and renames
- ADR-010 — calculate-path fantasy points; introduces sibling
  `PlayerWeekStat` aggregate
- FantasyPros `/nfl/{season}/consensus-rankings` endpoint — industry
  benchmark for the week=0/N unification
- `.claude/memory/notes/multi-source-composition.md` — how biz merges
  partial contributions from multiple Reader adapters
