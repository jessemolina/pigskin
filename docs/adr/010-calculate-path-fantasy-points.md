# ADR-010: Calculate-path fantasy points

**Status:** Accepted (amended by ADR-012)
**Date:** 2026-07-28
**Deciders:** @Jesse Molina
**Amends:** ADR-006 (mirror-only scope)
**Amended by:** ADR-012 — retracts the FantasyPros-as-raw-stats-source
claim in §1 and the References section. Phase 4b (#43) surfaced that
`/nfl/{season}/player-points` returns computed fantasy points, not raw
stats, and no other raw-stats endpoint is exposed on the Premium tier.
The `PlayerWeekStat` aggregate shape and `biz.ComputeFantasyPoints`
signature stay as designed; the source becomes an open question deferred
to v0.2 (Sleeper stats probe, nflverse, or commercial fallback).

## Context

Pigskin manages two leagues on different platforms with materially
different scoring rules — see `.claude/memory/notes/2026-leagues-scoring.md`:

- **Yahoo "Tacos & Cerveza"** — rushing @ 1/8 yd, passing TDs @ 6,
  explosive-play bonuses, IDP slot
- **ESPN "Fratasy League"** — standard full-PPR, 4-pt passing TDs, no
  bonuses, no IDP

Under ADR-006's original "mirror-only" stance, pigskin surfaces each
platform's own scoring output — Yahoo tells us the Tacos team scored
137.4 this week; ESPN tells us the Fratasy team scored 118.2. Those
imported scores work fine per-league but produce **incomparable
numbers across leagues**, because the same player at the same
performance is worth different points in each league.

This becomes a real problem for the core JTBD:

- "Was Bijan a better week-3 pick than Achane?" — needs the same player
  scored under a comparable ruleset
- "How would my Fratasy roster have done under Tacos & Cerveza scoring?"
  — needs to apply an arbitrary league's rules to arbitrary player stats
- "Which of my two leagues is Bijan more valuable in?" — same as above
- ADR-008 additionally means Yahoo's imported scores aren't reliably
  available anyway

Reliance on platform-imported scores also couples pigskin to the
platforms' availability. If Yahoo access lapses, all Tacos historical
scores become opaque. Recomputing from stats + rules is deterministic
and doesn't depend on any single platform staying up.

The FantasyPros API (see the research walk in the design conversation
preceding this ADR) publishes per-player-per-week stats at
`/nfl/{season}/player-points` — the raw stat lines are mirror data,
sourceable from an external aggregator. What differs across leagues is
only the multiplication of stats × scoring rules.

## Decision

Pigskin computes fantasy points from **mirrored player stats × per-league
scoring rules** via a biz-layer service. Platform-imported scores are
kept where available but become **validation-only** — they cross-check
the compute path, they don't drive it.

Concretely:

### 1. New aggregate: `PlayerWeekStat` (cross-league)

Universal per-player-per-week stat lines. Identity `(season_id, week,
player_id)`. Position-conditional stat columns (`pass_yds`, `pass_tds`,
`rush_yds`, `rush_tds`, `rec`, `rec_yds`, `rec_tds`, `fumbles_lost`,
`sacks`, `ints`, ..., plus explosive-play flags for leagues that need
them). Not scoring-format-scoped — the raw stats are league-agnostic.

Sourced from FantasyPros API's `player-points` endpoint in v0.1.0
in-season. Sleeper's stats endpoint is a fallback / secondary source.

*Amended by ADR-012:* the `player-points` endpoint was verified during
Phase 4b to return computed fantasy points per week under one scoring
format — not the raw stats this ADR assumed. No other raw-stats
endpoint is exposed on the Premium tier held. The
`PlayerWeekStat` aggregate stays defined as designed; the source is
open for v0.2 (Sleeper probe, nflverse, or commercial fallback). v0.1.0
does not populate `PlayerWeekStat` anyway (preseason-only), so the
schema and the biz surface land unchanged.

### 2. Biz service: `biz.ComputeFantasyPoints`

```go
package biz

// ComputeFantasyPoints applies a league's scoring rules to a player's
// week stat line and returns the resulting fantasy points.
//
// This is arithmetic over mirrored data — pigskin owns neither the
// stats (mirrored from FantasyPros/Sleeper) nor the rules (mirrored
// from Yahoo/ESPN/hand-authored league config). Only the multiplication
// is pigskin's.
func ComputeFantasyPoints(stat *playerweekstat.PlayerWeekStat, scoring *league.ScoringSettings) float64
```

Lives under `internal/biz/scoring/`. Testable in isolation. Unit tests
cover both Tacos & Cerveza and Fratasy scoring across representative
stat lines.

### 3. Boundary — what stays out of scope per ADR-006

Explicitly still forbidden:

- **Projecting future stats.** Pigskin does not compute its own
  weekly or season projections. Projections stay mirrored from
  FantasyPros / expert consensus.
- **Fabricating stats not sourced from a mirror.** If FantasyPros or
  Sleeper doesn't publish a stat category, pigskin doesn't invent it.
- **Scraping primary sources.** Pigskin does not run its own game-log
  ingestion from nflverse, Sportradar, or NFL Game Statistics
  Information System (GSIS). It consumes stats via aggregator APIs
  that themselves handle primary-source integration.

Newly in scope after this ADR:

- Storing mirrored player-week stats in a canonical aggregate
  (`PlayerWeekStat`) — the aggregate wraps mirror data, doesn't
  originate it.
- Computing fantasy points from those stats + a league's mirrored
  scoring rules.

### 4. Validation path

Where a platform publishes computed points (Yahoo's `team_points` for
a week, ESPN equivalents), pigskin stores those alongside its own
computed value and surfaces the delta. Non-trivial deltas trigger a
warning — either the imported score is wrong (rare), the stat mirror
is stale, or pigskin's scoring rule interpretation is off.

Validation is a v0.2 feature; not implemented in v0.1.0 (which is
preseason-only and has no in-season computed points yet).

## Consequences

- **Cross-league comparison becomes trivial.** Any player's stats
  can be re-scored under any league's rules on demand. "How would
  Bijan have scored in my other league?" is a function call, not a
  scraping exercise.
- **Platform independence for computed points.** Yahoo access lapses
  no longer create opaque holes in historical Tacos scoring — as long
  as stat mirrors are intact, points are recomputable.
- **Scoring rule quality becomes a first-class concern.** The
  hand-authored Yahoo and ESPN scoring configs (per
  `2026-leagues-scoring.md`) need to be complete and accurate enough
  to reproduce platform-computed scores within a small tolerance. A
  bootstrap step ("import one week's actual Yahoo scores, tune the
  scoring config until compute matches within ε") is a v0.2 task.
- **`League.Settings.Scoring` shape needs to be expressive enough to
  encode both leagues' rules.** Tacos & Cerveza has explosive-play
  bonuses at 40-yard thresholds; the current `ScoringSettings.StatModifiers
  map[int]float64` may need extension to a richer per-rule shape
  (bonus tables, distance buckets). Field-shape decision deferred to
  when the in-season stats work begins.
- **`PlayerWeekStat` is a new aggregate under `internal/domain/`.**
  Reader implementations per source (FantasyPros primary, Sleeper
  secondary), Postgres as ReadWriter. Follows the ADR-003 split.
- **ADR-006 is amended, not superseded.** The mirror-only philosophy
  holds; the "own scoring engine" prohibition is relaxed to permit
  arithmetic over mirrored stats + mirrored rules. Owning
  projections and originating stats remain out of scope.

## Alternatives Considered

- **Continue relying on platform-imported scores.** Rejected. Yahoo's
  gating makes it unreliable; cross-league comparison is impossible
  without a common scoring basis.
- **Import both stats AND platform-computed points, ignore rules.**
  Doesn't answer "how would Bijan have scored under my other league's
  rules?" — the core cross-league question.
- **Build a projection model, not just a scoring engine.** Real scope
  explosion. Rejected — projections stay mirrored (ADR-006 upheld on
  that point).
- **Delegate scoring compute to a dedicated tool (nflverse, custom
  script, third-party API).** Adds a dependency for arithmetic that's
  a ~200-line Go function. Rejected as overkill.

## References

- ADR-002 — bounded contexts + anti-corruption seam (biz layer
  responsibilities)
- ADR-003 — Reader/Writer split (applies to `PlayerWeekStat`)
- ADR-006 — mirror-only scope (this ADR amends its "own scoring
  engine" prohibition)
- ADR-007 — multi-source architecture (stats are multi-source
  composable per §5)
- ADR-008 — Yahoo Fantasy Sports API access gating (motivating
  factor for reducing platform dependence on computed scores)
- ADR-012 — FantasyPros Premium API as primary for `PlayerWeekView`;
  **amends this ADR** by retracting the FantasyPros-as-raw-stats claim
- `.claude/memory/notes/2026-leagues-scoring.md` — the two leagues'
  scoring rules that motivate the cross-league comparison requirement
- ~~FantasyPros API `/nfl/{season}/player-points` endpoint — primary
  source for `PlayerWeekStat` in v0.1.0~~ *(retracted; see amendment
  and ADR-012 §6)*
