# ADR-012: FantasyPros Premium API as primary source for PlayerWeekView

**Status:** Accepted
**Date:** 2026-07-29
**Deciders:** @Jesse Molina
**Amends:** ADR-010 (retracts the FantasyPros-as-raw-stats-source claim)

## Context

Pigskin needs a canonical cross-league numeric source for the
`PlayerWeekView` aggregate — expert consensus ranks, ADP, projections,
ownership, positional tier. Yahoo is gated (ADR-008); Sleeper's public
API biases toward player identity + trending; scout adapters (Claude,
ChatGPT) cover narrative fields but not numeric ones.

The FantasyPros Premium API (`api.fantasypros.com/public/v2/json/nfl/`)
publishes exactly the shape `PlayerWeekView` was designed for — one
endpoint per aggregate concern, keyed on `(season, week, position,
scoring_format)`. ADR-011 already validated that FantasyPros'
`consensus-rankings` shape matches the `(season, week, player,
scoring_format)` identity of `PlayerWeekView`.

Before filing this ADR, Phase 4b (issue #43) captured live responses
from four candidate endpoints. Seven discrepancies vs the plan's
Phase 4c assumptions surfaced. This ADR cites the observed behavior,
not the assumed behavior, and the amendment section retracts the
FantasyPros-as-raw-stats claim from ADR-010.

Full shape observations live in
`.claude/memory/notes/fantasypros-api-shape.md`; fixtures are gitignored
under `pkg/fantasypros/testdata/*.json` per the `/data/` convention.

## Decision

FantasyPros Premium API is the **primary numeric source** for
`PlayerWeekView` — rankings, ADP, projections, ownership, tier, and
the cross-source-alias bootstrap. Sleeper (identity + trending) and
LLM scouts (narrative fields) compose on top per ADR-007 §5.

FantasyPros is **not** the source for `PlayerWeekStat`. See § 6 below;
that decision retracts ADR-010's assumption and defers the calculate
path's stats source to v0.2.

### 1. Endpoint inventory

Four endpoints observed to return 200s on the Premium tier:

| Path | Returns | Cache-Control |
|---|---|---|
| `/players` | Full player universe (identity + pre-computed ranks) | not observed |
| `/{year}/consensus-rankings` | Ranked draft board per position slice | 20 min |
| `/{year}/projections` | Projected stat lines + points per position | 3 min |
| `/{year}/player-points` | Computed fantasy points per week — NOT raw stats | 1 hr |

Endpoints that 403 on this tier (either non-existent or not scoped
into Premium): `/{year}/stats`, `/{year}/player-stats`,
`/{year}/game-logs`, `/{year}/box-scores`.

### 2. Auth transport

- Header: `x-api-key: <key>` — Bearer / OAuth not observed
- HTTP/2 via CloudFront + API Gateway
- Correlation id: `x-amzn-requestid` per call
- No `x-ratelimit-*` headers observed on the 4b sweep; real rate-limit
  tuning waits until a 429 actually surfaces

Config lands as `PIGSKIN_FANTASYPROS_API_KEY` in `.env`, mirrors the
Yahoo secret pattern. `Config.FantasyPros.APIKey` in
`cmd/pigskin/main.go`.

### 3. Wire client shape (Phase 4c preview)

`pkg/fantasypros/` composes on `go-web`'s outbound HTTP client
middleware stack — rate-limit + retry + backoff + timeout + logging
+ OTel (ADR-001). One shared client; one method per endpoint.

Wire types are **per-endpoint** — there is no shared `wire.Player`
type — because field names drift across endpoints (Phase 4b D7).
Concrete types:

- `RankingsPlayer`   — `consensus-rankings` row
- `ProjectionsPlayer` — `projections` row
- `UniversePlayer`   — `/players` row
- `PointsPlayer`     — `player-points` row (deferred; see § 6)

Numeric fields that arrive as JSON strings (Phase 4b D3 — `rank_min`,
`rank_max`, `rank_ave`, `rank_std`) use `json.Number` or a
`stringInt` / `stringFloat` newtype with custom `UnmarshalJSON`.
Compound fields (`pos_rank` = `"QB1"`) parse into a `(Position, int)`
pair.

### 4. Adapter sequence (Phase 4d)

Different from the plan's original ordering. Phase 4b D4 —
cross-source IDs (`player_yahoo_id`, `cbs_player_id`, `sportsdata_id`)
are ONLY on `consensus-rankings`, not `/players` — inverts the
adapter's fetch order:

1. **`consensus-rankings` per position slice** (`OP` for the overall
   pool of QB+RB+WR+TE; `K` and `DST` are separate calls). Bootstraps
   `Player` rows + `player_source_ids` for Yahoo/CBS/SportRadar in
   one pass. Populates `PlayerWeekView` numeric fields.
2. **`projections`** per position. Enriches
   `PlayerWeekView.ProjectedPoints`; the `stats.points`,
   `stats.points_ppr`, `stats.points_half` fields all sit on every
   row, so scoring format is a display concern picked by the adapter,
   not a filter passed to the endpoint.
3. **`/players`** — only if `birthdate` or the pre-computed
   `rank_adp_ppr` is needed. Post-bootstrap enrichment; unlikely in
   v0.1.0.
4. **`player-points`** — deferred (see § 6).

### 5. What the adapter DOES NOT do

- Does not write directly. Adapters return partial `*PlayerWeekView`
  contributions; biz merges via `MergePlayerWeekView` (ADR-007 §5)
  and calls the single postgres `Writer`.
- Does not carry narrative fields — those come from Claude / ChatGPT
  scout adapters. FantasyPros contributions leave
  `Commentary` / `VerdictTag` / `IsBreakout` / `NarrativeTier` /
  `TeamOLGrade` / `TeamDefenseGrade` / `TeamFantasyEnvGrade`
  zero-valued.
- Does not know about `League.ScoringSettings`. Scoring format is a
  string param on the `consensus-rankings` and `projections` calls;
  interpreting it against a specific league happens later.

### 6. Amendment to ADR-010 — FantasyPros is NOT the raw-stats source

ADR-010 assumed `/player-points` returns raw per-player-per-week
stat lines (`pass_yds`, `rush_tds`, `receptions`, ...) that
`biz.ComputeFantasyPoints` would multiply against
`League.ScoringSettings`. Phase 4b D5 shows the endpoint returns
already-multiplied fantasy POINTS under one chosen scoring format,
plus season aggregates. No raw stats.

Every other candidate FantasyPros endpoint (`/stats`,
`/player-stats`, `/game-logs`, `/box-scores`) returns 403 on the
Premium tier we hold.

**Impact on v0.1.0**: none. The plan and ADR-010 already state
`PlayerWeekStat` is not populated in v0.1.0 (preseason-only). The
schema, aggregate, and postgres impls all land shape-first per Phase 2.

**Impact on ADR-010**: the "sourced from FantasyPros API's
`player-points`" clause under § 1 is retracted. The § references at
the bottom of ADR-010 that name `player-points` as primary source are
retracted. Candidate replacements to research in v0.2:

- **Sleeper stats endpoint** — the ADR-010 fallback plan; needs a
  probe pass analogous to Phase 4b before v0.2 planning
- **nflverse / nflreadr** — community CSV mirror of primary NFL
  stats; heavier ingest but no license concerns
- **SportsData.io** — commercial, has raw stats, adds vendor cost

Whichever wins, the `PlayerWeekStat` aggregate shape and the
`biz.ComputeFantasyPoints` signature don't change — only the adapter
plugged into `PlayerWeekStat.Reader`.

## Consequences

- **Wire client (Phase 4c)** implements four endpoint methods with
  per-endpoint wire types; string-shaped numeric fields carry a
  custom unmarshal.
- **Adapter (Phase 4d)** walks `consensus-rankings` first for the
  identity + alias bootstrap; `projections` second. `player-points`
  is not called in v0.1.0.
- **Config**: `PIGSKIN_FANTASYPROS_API_KEY` joins `PIGSKIN_YAHOO_*`
  in `.env` + the `Config` struct in `cmd/pigskin/main.go`.
- **Cache-Control** is aggressive on FantasyPros' side (20 min
  rankings, 1 hr points). The wire client SHOULD honor it — a naive
  loop that hammers the endpoint at 10 Hz gets no fresher data than
  a call every 20 min.
- **License**: pigskin holds a Premium personal subscription
  ($8.99/mo). Terms permit personal use; the fixtures under
  `pkg/fantasypros/testdata/` are gitignored per the `/data/`
  convention, and CI does not fetch live.
- **Fixture drift**: the shape is a moving target. When FantasyPros
  changes a field, the wire client's parser test fails against the
  next capture. Regeneration recipe lives in
  `pkg/fantasypros/testdata/README.md`.
- **Amendment mechanics**: ADR-010's status stays `Accepted`, with
  an amendment block naming ADR-012 as the amender. That mirrors
  the ADR-006 → ADR-010 pattern already in the repo.

## Alternatives Considered

- **Sleeper as primary numeric source.** Rejected. Sleeper publishes
  identity + trending but doesn't offer consensus rankings, ADP, or
  projections at the depth `PlayerWeekView` needs. Would leave every
  numeric field either zero or hand-authored.
- **Scrape FantasyPros' `ecrData` JS variable from the public
  rankings pages.** Rejected. Fragile (HTML shape change breaks
  the parser), against ToS, and the Premium API is $8.99/mo. The
  original Phase 4c plan considered this — no longer relevant.
- **Sleeper + hand-authored preseason CSV.** Rejected. Cross-league
  comparison hinges on the same expert consensus applied to both
  leagues; hand-authored data undermines the "one source, two
  leagues" claim.
- **Wait until Yahoo API access clears (ADR-008).** Rejected.
  Yahoo's `player_ranks` endpoint is per-league, not cross-league —
  it doesn't answer `PlayerWeekView`'s cross-league consensus
  question even when it unblocks.
- **Do not amend ADR-010; treat FantasyPros' `points` as if they
  were `PlayerWeekStat.points`.** Rejected. Conflates aggregate
  identity — `PlayerWeekStat` is defined as raw stats, not points.
  Storing points under the stats aggregate breaks the calculate
  path's whole premise. The clean call is to retract the claim and
  defer.

## References

- ADR-001 — Framework stack (`go-web` v0.4.0-alpha.4 outbound HTTP
  client middleware — rate limit + retry + backoff + timeout + OTel)
- ADR-002 — Bounded contexts + anti-corruption seam (wire types
  never leak into domain; adapter is the seam)
- ADR-003 — Reader/Writer split (FantasyPros implements
  `PlayerWeekView.Reader` and `Player.Reader` as partial
  contributions)
- ADR-004 — POST as sole v0.1.0 trigger (`/admin/sync` invokes the
  FantasyPros adapter)
- ADR-006 — Mirror-only scope (FantasyPros is upstream; we do not
  originate ranks, ADP, or projections)
- ADR-007 — Multi-source architecture (FantasyPros joins Sleeper +
  Claude scouts via biz merge per §5)
- ADR-010 — Calculate-path fantasy points (**this ADR amends**
  ADR-010 §1 and the References section — see § 6)
- ADR-011 — `PlayerWeekView` supersedes `DraftProfile`, week=0/N
  unification (FantasyPros' `consensus-rankings` shape is the
  industry benchmark cited there)
- `.claude/memory/notes/fantasypros-api-shape.md` — the observation
  log capturing every discrepancy vs the plan's assumptions
- `.claude/memory/plans/domain-alignment-and-fantasypros.md` —
  Phase 4a filed by this ADR; Phase 4c + 4d scope this ADR governs
