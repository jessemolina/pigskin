# Pigskin Domain Ontology

Definitions of the concepts, boundaries, and aggregates that shape pigskin's code. This document is the ubiquitous language reference — code that contradicts what's here should be changed to match, or the ontology should be updated deliberately.

Scope: v0.1.0 aggregates in full detail; v0.2+ aggregates named but not detailed.

**Companion:** [`flow.md`](./flow.md) — event storm for the draft-day surface. Where this document names what things *are*, `flow.md` names how they *flow* (commands, events, policies, cross-context references).

**Architectural stance:** Domain-driven, source-invisible. Sources are infrastructure — how we know things, not what we know. Sources plug in as adapters; the domain expresses the business problem (fantasy football decision-making across a season). See ADR-002 for the bounded-context split, ADR-007 for multi-source composition.

---

## The season, in the user's words

Before the aggregates, the story that motivates them.

**July, draft prep.** *"Bijan Robinson is going in round 1. Some sites tier him Elite; others Above Average. What's his consensus ADP? What are experts projecting for the season? What's my scout's take on his workload risk?"*

*→ Cross-league analytical view of a player at the pre-draft snapshot. Rankings, ADP, tiers, projections, verdict.*

**September, draft day.** *"In my Yahoo league, I take Bijan at pick 1.8. Twelve teams, snake draft."*

*→ Per-league draft event; fantasy team filled with picks.*

**Week 3, game day.** *"Bijan just went for 145 rush yards + 2 TDs. In my Yahoo scoring, that's ~25 points (rushing @ 1/8 + 6-pt TD + explosive-play bonus). In my ESPN scoring, that's ~22.5 (standard 1/10 + 6-pt TD, no bonus)."*

*→ Universal NFL performance; per-league fantasy points computed from stats × rules.*

**Week 6, injury news.** *"Bijan questionable. Practice limited Wednesday. FantasyPros drops him RB6 → RB12. My scout says downgrade one tier if inactive. Start or sit?"*

*→ Same analytical shape as preseason, updated weekly. Injury news, ranking shifts.*

**Week 8, trade talk.** *"Is Puka still tier-one? What's his rest-of-season projection?"*

*→ Cross-league analytical view never stops mattering. Preseason → in-season is continuous.*

The aggregates below are the vocabulary this story requires. Nothing else.

---

## Bounded contexts

```
┌─────────────────────────────────────────┐   ┌─────────────────────────────────────┐
│  Source Integration Context             │   │  Fantasy Planning Context           │
│  (per source, infrastructure)           │   │  (pigskin's domain)                 │
│                                         │   │                                     │
│  pkg/{source}/                          │   │  internal/domain/                   │
│    Wire clients — HTTP, auth,           │   │    Season, Player                   │
│    pagination, wire types.              │   │    PlayerWeekView, PlayerWeekStat   │
│    Portable; no pigskin imports.        │   │    League, Team, LeagueSettings,    │
│    (pkg/yahoo, pkg/sleeper,             │   │    Draft, PlayerListing             │
│     pkg/fantasypros, ...)               │   │                                     │
│               │                         │   │  Value objects: Position, NFLTeam,  │
│               ▼                         │   │    InjuryStatus, ScoringFormat,     │
│  internal/data/{source}/                │   │    Availability, DraftStatus,       │
│    Adapters — implement domain Reader   │   │    DraftType, Grade, Tier, ...      │
│    interfaces per aggregate. Own        │   │                                     │
│    identity resolution via alias        │   │  Repository interfaces:             │
│    tables (private per package).        │   │    Reader / Writer / ReadWriter     │
│    (sleeper/, fantasypros/, yahoo/,     │   │    per aggregate (ADR-003)          │
│     claude/, chatgpt/, manual/, ...)    │   │                                     │
│                                         │   │  No source vocabulary anywhere.     │
│  Vocabulary: source-native keys         │   │  Vocabulary: player_id (UUID),      │
│    (yahoo player_key, sleeper           │   │    league_id (UUID), season_id      │
│    player_id, ...)                      │   │    (int), week (int), aggregate     │
│                                         │   │    scope                            │
└────────────────┬────────────────────────┘   └─────────────────────────────────────┘
                 │                                            ▲
                 │                                            │
                 └──────► internal/biz/ (orchestration) ──────┘
                            Invokes adapters, merges multi-source
                            partials by priority config, computes
                            fantasy points (ADR-010), calls single
                            Writer per aggregate.

Data layer state (postgres — infrastructure):
  players, seasons, leagues, teams, league_settings, drafts, draft_picks,
  player_listings, player_week_views, player_week_stats,
  player_source_ids, league_source_ids.
```

**Boundary rules:**

- `pkg/{source}/` know nothing about pigskin — no imports from `internal/`. Portable if we ever spin one out to its own repo.
- `internal/data/{source}/{aggregate}.go` is the only code that imports both `pkg/{source}/` and `internal/domain/{aggregate}/`. Translation lives here as private helpers. Identity resolution via alias tables (`player_source_ids`, `league_source_ids`) is a private concern of these adapters.
- `internal/domain/` never imports from `pkg/*` or `internal/data/`. No `Source` type. No source-tagged fields. No source vocabulary.
- `internal/biz/` invokes adapters and postgres via constructor-injected interfaces. Biz owns multi-source composition (ADR-007 §5) AND fantasy-points computation (ADR-010) — priority config per attribute, merge algorithm, single Writer call per aggregate. Biz knows sources (it wires them); domain does not.
- `internal/api/` never imports `pkg/{source}/` or `internal/data/{source}/` directly — reaches domain through biz.

---

## Ubiquitous language

Terms drawn from the fantasy-football business, mapped to aggregate / location.

| Term | Meaning | Where |
|---|---|---|
| **Season** | NFL year (2026, 2027, ...) | `Season` aggregate |
| **Week** | One week within a season; 0=preseason/draft, 1-18 regular, 19-22 playoffs | Identity component of `PlayerWeekView`, `PlayerWeekStat` |
| **League** | Private competition under agreed rules | `League` aggregate |
| **Team** *(fantasy)* | A manager's roster within a league | `Team` entity within `League` |
| **NFLTeam** | Real NFL team (Chiefs, Bills, ...) | Value object on `Player`; not a first-class aggregate |
| **Manager** | The human running a fantasy team | Represented by name for v0.1.0 |
| **Player** | Real NFL player | `Player` aggregate (cross-league identity) |
| **Position** | Fantasy-eligible role | QB, RB, WR, TE, K, DEF, IDP |
| **ScoringFormat** | Rules variant | standard, ppr, half_ppr; identity component of `PlayerWeekView` |
| **ADP** | Average draft position, consensus across drafts | `PlayerWeekView.adp` at week=0 |
| **Rank** *(ECR)* | Expert consensus ranking | `PlayerWeekView.rank_ecr` at current week |
| **Tier** | Coarse fantasy-value bucket | `PlayerWeekView.tier` (numeric) / `PlayerWeekView.narrative_tier` (enum) |
| **Projection** | Expected fantasy points | `PlayerWeekView.projected_points` |
| **Stats** | Real NFL performance (yards, TDs, ...) | `PlayerWeekStat` aggregate |
| **Fantasy points** | Stats × league scoring rules | Computed via `biz.ComputeFantasyPoints` (ADR-010) |
| **Draft** | Season-start selection event | `Draft` aggregate |
| **DraftPick** | Single selection in a draft | Entity within `Draft` |
| **PlayerListing** | Per-league status of a player | `PlayerListing` aggregate — availability, on-team |
| **Availability** | Roster status in a specific league | Value object: drafted / available / on_waivers |
| **Ownership%** | Fraction of leagues where owned | `PlayerWeekView.ownership_pct` (cross-league) or `PlayerListing.ownership_pct` (in one league) |
| **Injury status** | Availability for the upcoming game | Value on `Player`; per-week refinement via `PlayerWeekView` context |
| **Adapter** | Source-scoped code translating wire → domain | `internal/data/{source}/` |
| **Alias table** | Data-layer source→canonical UUID map | `player_source_ids`, `league_source_ids` |

**Naming discipline** *(unchanged, ADR-007):* the domain never learns source vocabulary. A Sleeper `player_id` and a Yahoo `player_key` are both alias values stored in `player_source_ids`; the domain sees only `Player.ID` (UUID). Translation is explicit and lives in adapter code.

---

## Aggregate scope + temporal cadence

Aggregates classify along two axes: **scope** (cross-league or per-league) and **cadence** (identity, season-scoped, week-scoped).

|  | Cross-league | Per-league |
|---|---|---|
| **Identity** *(rarely changes)* | Player, NFLTeam *(value)* | League, Team *(fantasy)* |
| **Season-scoped** *(week-independent within season)* | *(covered by week=0 on week-scoped)* | LeagueSettings, Draft |
| **Week-scoped** *(evolves through season)* | **PlayerWeekView**, **PlayerWeekStat**, PlayerNewsItem *(v0.2)* | PlayerListing, Roster *(v0.2)*, Matchup *(v0.2)* |

Notes:

- **Season** sits above the grid — a temporal root, not slotted into scope × cadence.
- **PlayerWeekView** unifies preseason and in-season analytical views via `week=0` for pre-draft, `week=1..N` for in-season (ADR-011). Same aggregate, different query filters. Matches the FantasyPros `consensus-rankings` shape.
- **PlayerWeekStat** is the calculate-path foundation (ADR-010) — universal weekly stats, league-agnostic.
- **PlayerListing** is deliberately per-league now (ADR-007 §6); cross-league consensus fields moved to `PlayerWeekView`.
- **Cross-league bucket** (Season, Player, PlayerWeekView) ships in v0.1.0 via Sleeper (Player) + FantasyPros (numeric) + Claude/ChatGPT scouts (analytical). No specific-league platform access required.
- **Per-league bucket** ships when a league adapter unblocks — Yahoo (pending ADR-008), ESPN (cookie-based, ToS-grey), or manual (user CSV import).

---

## Aggregates — v0.1.0 scope

### 1. Season (cross-league, canonical)

```
Season
├── ID            (int, e.g., 2026)
├── YahooGameKey  (string, e.g., "nfl.2026") — historical Yahoo alias, kept for adapter convenience
├── IsCurrent     (bool)
├── RegularWeeks  (int, e.g., 18)
├── PlayoffStart  (int, e.g., 15)
└── UpdatedAt     (timestamp)
```

- **Provenance**: canonical (we assert it via migration or admin action, not synced)
- **Mutability**: essentially write-once per year
- **Invariant**: at most one season may have `IsCurrent = true` (enforced by partial unique index)

---

### 2. Player (cross-league, canonical identity from many sources)

```
Player
├── ID            (UUID, pigskin-owned)
├── FullName / FirstName / LastName
├── Position      (value object)
├── NFLTeam       (value object)
├── InjuryStatus  (value object — snapshot; per-week refinement lives in PlayerWeekView context)
├── ByeWeek       (season-scoped attribute — see nuance)
├── Active        (bool)
└── LastSyncedAt  (timestamp)
```

- **Identity**: synthetic UUID owned by pigskin (ADR-007 §2). Source keys (`sleeper_id`, `yahoo_player_key`, `espn_id`) live in `player_source_ids`; adapters resolve them to `Player.ID` on translate.
- **Adapters that populate**: Sleeper (identity + injury + depth chart); Yahoo (when unblocked; adds league-context attributes); ESPN (potential future — news, tier).
- **Composition**: single source (Sleeper) in v0.1.0; multi-source via biz merge (ADR-007) when a second adapter arrives.
- **Provenance**: mirrored — pigskin does not assert player attributes independently
- **Mutability**: overwrite-on-sync
- **Nuance**: `ByeWeek` is a season-scoped attribute of a season-independent entity. For v0.1.0 (single active season), park it on Player. Multi-season live requires `player_season_attributes(player_id, season_id, bye_week, ...)`.

Supersedes ADR-005's source-anchored identity (per ADR-007).

---

### 3. PlayerWeekView (cross-league, week-scoped analytical)

```
PlayerWeekView
├── SeasonID              (FK → Season)
├── Week                  (int; 0=preseason/draft, 1..18 regular, 19..22 playoffs)
├── PlayerID              (FK → Player)
├── ScoringFormat         (value object: standard | ppr | half_ppr)
│
│  # Ranking (universal across weeks)
├── RankECR               (float — expert consensus rank)
├── RankMin / RankMax     (int — expert-panel spread)
├── RankStdDev            (float)
├── PositionRank          (int)
├── NumericTier           (int — FantasyPros k-means tier at this grain; disambiguated from the narrative Tier value object below)
│
│  # Draft-only (populated week=0)
├── ADP                   (float — consensus average draft position)
├── ADPStdDev             (float — spread across drafts)
│
│  # Projections
├── ProjectedPoints       (float — week or season-remaining, per week context)
│
│  # Analytical (LLM scouts + expert notes)
├── NarrativeTier         (Tier value object: elite | starter1 | starter2 | flex | handcuff | streaming | avoid)
├── Commentary            (string — prose)
├── VerdictTag            (string — short label)
├── IsBreakout            (bool)
│
│  # Ownership signal
├── OwnershipPct          (float — cross-league %-of-rosters)
│
│  # Team context (denormalized from team-level analysis)
├── TeamOLGrade           (Grade value object)
├── TeamDefenseGrade      (Grade value object)
├── TeamFantasyEnvGrade   (Grade value object)
│
└── LastSyncedAt         (timestamp)
```

- **Identity**: composite `(SeasonID, Week, PlayerID, ScoringFormat)`. See ADR-011 for the week=0/N unification.
- **Adapters that populate** (multi-source composable per ADR-007 §5):
  - **FantasyPros** — numeric ranking, ADP, projection, ownership, FantasyPros tier
  - **Sleeper** — trending signals (rising/falling, secondary contribution)
  - **Claude scout / ChatGPT scout** — narrative_tier, commentary, verdict_tag, is_breakout
  - **Future: PFF** — team grades, expert grades
- **Composition**: multi-source is the norm. Biz merges partial contributions per priority config; single Writer call per aggregate.
- **Provenance**: mirrored (aggregators + LLM opinion)
- **Mutability**: overwrite-on-sync for each `(season, week, format)` combination; historical weeks preserved (never deleted). Querying "how did Bijan's tier evolve week-over-week" is `WHERE player_id=? AND scoring_format=? ORDER BY week`.
- **Rationale for unified aggregate**: same analytical shape evolves across weeks. Preseason and in-season are the same query with different filters. FantasyPros' `consensus-rankings` endpoint validates the shape.

Supersedes ADR-007 §6's `DraftProfile` (per ADR-011).

---

### 4. PlayerWeekStat (cross-league, week-scoped stats)

```
PlayerWeekStat
├── SeasonID           (FK → Season)
├── Week               (int; 1..22 — no week=0 for real-game stats)
├── PlayerID           (FK → Player)
│
│  # Passing
├── PassAttempts / PassCompletions
├── PassYards / PassTDs / PassInts
│
│  # Rushing
├── RushAttempts / RushYards / RushTDs
│
│  # Receiving
├── Targets / Receptions / RecYards / RecTDs
│
│  # Misc offense
├── FumblesLost / TwoPointConversions
│
│  # Kicking (populated for K)
├── FGMade / FGAttempts / XPMade
│  (per-distance buckets if a league scoring rule requires them)
│
│  # Defense/ST (populated for DST)
├── Sacks / Ints / FumRec / TDsDefensive
├── Safeties / PointsAllowed / YardsAllowed
│
└── LastSyncedAt      (timestamp)
```

- **Identity**: composite `(SeasonID, Week, PlayerID)`. Not `ScoringFormat`-scoped — raw stats are league-agnostic.
- **Adapters that populate**: FantasyPros `/nfl/{season}/player-points` (primary); Sleeper stats (fallback / cross-check).
- **Provenance**: mirrored (aggregators wrap primary NFL data — pigskin does not scrape primary sources per ADR-006 as amended by ADR-010)
- **Role**: foundation of the **calculate path** — combined with `League.Settings.Scoring` in `biz.ComputeFantasyPoints`, produces per-league fantasy points.
- **Mutability**: overwrite-on-sync during and shortly after a game week; stats stabilize once the week is scored.
- **v0.1.0 status**: aggregate defined; not populated (v0.1.0 is preseason-only). First real ingest happens when in-season concerns land in v0.2.

Introduced by ADR-010.

---

### 5. League (per-league, competition-scoped)

```
League
├── ID              (UUID, pigskin-owned)
├── SeasonID        (FK → Season)
├── Name
├── NumTeams
├── CurrentWeek
├── DraftStatus     (value object: predraft | in_progress | complete)
├── Settings        (LeagueSettings entity, embedded)
├── Teams           ([]Team entities)
└── LastSyncedAt   (timestamp)
```

- **Identity**: synthetic UUID owned by pigskin (ADR-007). Source keys (`yahoo_league_key`, ESPN league id) live in `league_source_ids`. A single canonical League may have multiple source aliases if mirrored by more than one adapter.
- **No `Source` field**: which platform this league lives on is infrastructure metadata (via `league_source_ids`), not a domain attribute.
- **Adapters that populate**: Yahoo (pending ADR-008 approval); ESPN (potential); manual CSV (offline path).
- **Composition**: single source per League instance. Different League instances can be from different sources.
- **Provenance**: mirrored
- **Mutability**: overwrite-on-sync
- **Access rule**: Teams and LeagueSettings only reached through League (aggregate boundary)

Parked in v0.1.0 pending an adapter (Yahoo per ADR-008, or manual CSV).

---

### 6. Team (per-league, entity within League aggregate)

```
Team
├── ID              (UUID)
├── LeagueID        (FK → League)
├── Name
├── ManagerName
├── Wins / Losses / PointsFor / PointsAgainst
├── PlayoffSeed
└── DraftPosition
```

- **Identity**: synthetic UUID. Source key in `team_source_ids` if we later need per-team aliases (currently absorbed into `league_source_ids` scope).
- **Access**: only through League root. External aggregates reference Team by `Team.ID`.
- **Provenance**: mirrored (via League adapter)

---

### 7. LeagueSettings (per-league, entity within League aggregate)

```
LeagueSettings
├── ScoringSettings    (value object — see ADR-010 note)
└── RosterConfig       (value object: map[position]count)
```

- 1:1 with League; no independent identity
- Loaded through League
- Complex/irregular shape stored as JSONB (hybrid schema per ADR-007: hot columns normalized, irregular config as JSONB)
- **Shape**: source-neutral structured value object — flat fields for per-yard rates, TD values, reception value, PPR modifiers, kicker distance buckets, defense counters; `Bracket` slices for yardage-threshold bonuses (Yahoo 400+ pass, 125+ rush, 145+ rec) and points-allowed tables. Explosive-play (40-yd) bonuses are flat fields per event category. Each source adapter (file YAML, Yahoo, ESPN) translates its native vocabulary into this shape in `internal/data/{source}/league.go`.

---

### 8. Draft (per-league)

```
Draft
├── ID             (UUID)
├── LeagueID       (FK → League, unique — one Draft per League)
├── Status         (DraftStatus)
├── Type           (DraftType: snake | auction)
├── StartedAt
├── CompletedAt
└── Picks          ([]DraftPick entities, ordered by PickNumber)
```

- **Identity**: synthetic UUID (no longer equals `League.ID`; identity is independent even though relationship is 1:1)
- **Provenance**: mirrored
- **Mutability**: overwrite-on-sync while in-progress; effectively write-once after completion

---

### 9. PlayerListing (per-league)

```
PlayerListing
├── LeagueID                (FK → League)
├── PlayerID                (FK → Player)
├── Ranking                 (league-specific rank, if platform publishes)
├── PositionRank            (league-specific)
├── ADP                     (league-specific ADP, if platform publishes)
├── ProjectedSeasonPoints   (league-specific projection under THIS league's scoring)
├── OwnershipPct            (fraction of THIS league's teams that own them)
├── Availability            (Availability value object)
├── OnTeamID                (FK → Team, nullable — set when drafted)
└── LastSyncedAt           (timestamp)
```

- **Identity**: composite `(LeagueID, PlayerID)`
- **Scope narrowed to per-league only** (ADR-007 §6): cross-league consensus fields moved to `PlayerWeekView`. Field names may overlap `PlayerWeekView` (`adp`, `projected_season_points`) — aggregate scope is the disambiguator.
- **Provenance**: mirrored (per-league opinion from source)
- **Mutability**: overwrite-on-sync

Parked with League in v0.1.0.

---

## Calculate path (biz-layer service, not aggregate)

Fantasy points are computed, not imported (ADR-010).

```go
package biz

// ComputeFantasyPoints applies a league's scoring rules to a player's
// week stat line. Arithmetic over mirrored data — pigskin owns
// neither the stats (mirrored from FantasyPros / Sleeper) nor the
// rules (mirrored from Yahoo / ESPN / hand-authored). Only the
// multiplication is pigskin's.
func ComputeFantasyPoints(
    stat *playerweekstat.PlayerWeekStat,
    scoring *league.ScoringSettings,
) float64
```

Lives under `internal/biz/scoring/`. Unit-tested against both leagues' rules (`.claude/memory/notes/2026-leagues-scoring.md`).

Platform-imported scores (Yahoo's team_points, ESPN equivalent) become validation-only in v0.2 — cross-check the compute path, don't drive it.

Not an aggregate — a service. Aggregates model business entities; the calculate path is an operation over them.

---

## Aggregates deferred to v0.2+

Named for completeness; not scoped for v0.1.0.

- **Roster** *(per-league, week-scoped)* — team's starting lineup + bench for a given week. `(team_id, week, starters[], bench[])`. History-preserving.
- **Matchup** *(per-league, week-scoped)* — team-vs-team fantasy competition. `(league_id, week, home_team_id, away_team_id, home_score, away_score, projected_*)`. Contains both platform-imported scores and pigskin-computed points for validation (ADR-010).
- **Transaction** *(per-league, timestamped)* — audit of adds/drops/trades. Append-only.
- **PlayerNewsItem** *(cross-league, timestamped)* — rolling player news feed. `(player_id, timestamp, category, title, body)`. Categories: injury / recap / transaction / rumor / breaking.
- **TeamWeekView** *(cross-league, week-scoped)* — optional. Only if team-level query pattern emerges independently of per-player queries. FantasyPros doesn't have a first-class team-analytical aggregate; grades ride on `PlayerWeekView` for now.
- **PlayerStats** *(canonical primary-source stats)* — pigskin does not own these per ADR-006; `PlayerWeekStat` mirrors aggregator-provided stats instead.

---

## Relationships map

```
Season 1 ─────── * League
                    │
                    ├─── * Team
                    ├─── 1 LeagueSettings
                    ├─── 1 Draft
                    │       └─── * DraftPick
                    │               ├── team_id   (→ Team)
                    │               └── player_id (→ Player)
                    └─── * PlayerListing
                            ├── player_id  (→ Player)
                            └── on_team_id (→ Team, nullable)

Season 1 ─────── * PlayerWeekView    (per week × player × scoring_format)
                    └── player_id   (→ Player)

Season 1 ─────── * PlayerWeekStat    (per week × player)
                    └── player_id   (→ Player)

Player  1 ─────── * PlayerListing    (across leagues)
Player  1 ─────── * DraftPick        (across leagues via Draft)
Player  1 ─────── * PlayerWeekView   (across weeks × formats)
Player  1 ─────── * PlayerWeekStat   (across weeks)

Correlation (not FK; join at query time):
  (season, week, player) → PlayerWeekView × PlayerWeekStat

Alias tables (data-layer, adapter-only):
  player_source_ids  (source, source_id) → player_id
  league_source_ids  (source, source_id) → league_id
```

Cross-aggregate references are always by ID. Never object references.

---

## Multi-source composition

Aggregates that ship in v0.1.0 with multiple contributing sources:

- **PlayerWeekView** — canonical multi-source composable aggregate. FantasyPros numeric + Sleeper trending + Claude/ChatGPT scout narrative. Biz merges by priority config.
- **Player** — Sleeper primary; Yahoo (when unblocked) secondary. Multi-source resolution via `player_source_ids` alias table.
- **PlayerWeekStat** (deferred population) — FantasyPros primary, Sleeper fallback / cross-check.

Composition mechanics per ADR-007 §5 and `.claude/memory/notes/multi-source-composition.md`. Adapters return partial domain values populated only with fields their source knows; biz merges per priority config; single Writer call per aggregate. Adapters never call the Writer directly.

---

## Provenance & lifecycle classification

| Aggregate | Scope | Provenance | Temporal | Mutability | v0.1.0 status |
|---|---|---|---|---|---|
| Season | cross-league | canonical | cross-season | write-once | shippable |
| Player | cross-league | mirrored | cross-season | overwrite-on-sync | shippable (Sleeper) |
| PlayerWeekView | cross-league | mirrored (multi-source) | per season+week+format | overwrite-on-sync | shippable at week=0 (FantasyPros + Claude scout) |
| PlayerWeekStat | cross-league | mirrored | per season+week | overwrite-on-sync | defined; not populated in v0.1.0 (preseason-only) |
| League | per-league | mirrored | season-scoped | overwrite-on-sync | parked (Yahoo per ADR-008, or manual) |
| Team | per-league (via League) | mirrored | season-scoped | overwrite-on-sync | parked |
| LeagueSettings | per-league (via League) | mirrored | season-scoped | write-once-ish | parked |
| PlayerListing | per-league | mirrored | season-scoped | overwrite-on-sync | parked |
| Draft | per-league | mirrored | season-scoped | overwrite-until-complete | parked |
| DraftPick | per-league (via Draft) | mirrored | season-scoped | write-once after draft ends | parked |

**Sync order** (biz orchestrator) — enforced by referential integrity:

1. Season (asserted, not synced)
2. Player (Sleeper adapter)
3. PlayerWeekView at week=0 (FantasyPros → numeric; Claude scout → analytical — depends on Player)
4. League (adapter TBD — Yahoo pending, or manual)
5. Team (via League adapter)
6. PlayerListing (adapter TBD — depends on League + Player)
7. Draft + DraftPick (via League adapter — depends on Team + Player)
8. *(in-season, v0.2+)* PlayerWeekStat (FantasyPros / Sleeper — depends on Player; unlocks calculate path)

Steps 1-3 form the cross-league preseason bucket, always runnable. Steps 4-7 require a league adapter. Step 8 unlocks the calculate path (ADR-010).

---

## Aggregate boundary rules

1. **Only aggregate roots have IDs referenced from outside.** DraftPick.id exists but only Draft.id is referenced by other aggregates.
2. **Cross-aggregate references are by ID.** PlayerListing holds `player_id`, not a `*Player`.
3. **Entities within an aggregate are accessed through the root.** No handler queries Teams directly — it queries via League.
4. **The domain never learns source vocabulary.** Source keys become aliases in `player_source_ids` / `league_source_ids`; domain sees UUIDs.
5. **Adapters own translation and identity resolution.** `internal/data/{source}/{aggregate}.go` is the only place that reads/writes alias tables. Domain code never touches them.
6. **Biz owns multi-source composition AND fantasy-points computation.** Adapters produce partial domain values (fields the source knows); biz merges by priority config; single Writer call per aggregate. Biz applies scoring rules to stats via `ComputeFantasyPoints` (ADR-010).
7. **`internal/domain/` has no `Source` type, no source-tagged fields.** Source concepts live in package names (`internal/data/{source}`) and in alias table `source` columns.

---

## Cross-context data flow

The Fantasy Planning context (`internal/domain`) and the Source Integration context (`pkg/{source}` + `internal/data/{source}`) meet at exactly one seam: the **adapter**. This section makes the seam mechanics explicit; boundary rules alone don't convey the shape of a single fetch.

**Rule:** wire types do not leak into the domain. Domain types do not leak into wire code. Identity translation happens once per fetch, at the adapter.

### The dance for one adapter fetch

```
1. pkg/{source}/*.go              HTTP call → wire types
   (source-native vocabulary)      (source-native identifiers)

              │
              ▼

2. internal/data/{source}/{aggregate}.go
   for each wire item:
     canonicalID = resolvePlayerID(source, wire.SourceID)
                   ↑ private helper: queries player_source_ids,
                     inserts new row if not found
     return &domain.Aggregate{
       ID:      canonicalID,       ← domain UUID
       FieldA:  wire.FieldA,       ← translated fields
       // fields this source doesn't populate: left zero
     }

              │
              ▼

3. Adapter returns partial []*domain.Aggregate to biz
   (domain types only; no wire vocabulary crosses this boundary)

              │
              ▼

4. Biz collects partials from other adapters (if multi-source),
   merges per priority config, writes via single Writer call.
```

### Enforcement

Three import rules enforce the seam:

- `pkg/{source}/` MUST NOT import from `internal/`. Wire code is portable and pigskin-agnostic.
- `internal/data/{source}/*.go` is the ONLY code that may import both `pkg/{source}/` and `internal/domain/*`. Translation lives here as private helpers (`translatePlayer`, `resolvePlayerID`).
- `internal/domain/` MUST NOT import from `pkg/*` or `internal/data/*`. Domain code is source-agnostic; it does not know that FantasyPros or Sleeper exists.

Violations are caught at review. A future `go vet` custom lint or `go-arch-lint` config could enforce automatically.

### Alias resolution is private to the adapter

The `player_source_ids` and `league_source_ids` tables are **not** part of the domain interface. Adapter packages own read/write access to their own source rows. Domain code does not query the alias tables; it holds only canonical UUIDs.

If we ever need a shared resolver used by ≥3 adapters (ADR-007 §3 anticipates this), the escape hatch is a `identity.PlayerResolver` service in a shared package — still not in domain, still not shared with wire code.

---

## Accepted v0.1.0 simplifications

These are deliberate design compromises the current shape tolerates. Named here so future contributors know the difference between "unintentional gap" and "we made this call knowingly."

### 1. Partial-value contract is convention, not type-enforced

**What it is:** When an adapter returns a `*PlayerWeekView` with `Commentary: ""`, that means "this source doesn't populate commentary" by convention documented in the adapter's doc comment. Biz's merge respects the priority list even for zero-valued fields.

**Ambiguity risk:** A Claude scout adapter returning `Commentary: ""` could mean "the player has no commentary" (rare but real). Same zero value, different meaning.

**What would fix it:** Level 2 per ADR-007 §5 — introduce `PartialPlayerWeekView` type with explicit `Present bool` flag (or `*string` pointer) per field. Adapters explicitly declare which fields they populate.

**When to fix:** the first time convention-drift causes a real bug OR when the second multi-source aggregate lands (currently only `PlayerWeekView` composes multiple sources).

### 2. Cross-aggregate saves are eventually consistent

**What it is:** Each aggregate has its own Writer with its own transaction. If biz needs to update `PlayerWeekView` and `PlayerListing` for the same player, that's two separate Writer calls, two separate transactions. If the second fails, the first already committed.

**Risk today:** low. Mirror-only overwrite semantics + single-source-per-aggregate means "eventually" is really "milliseconds later on the same sync run." No user-visible inconsistency window.

**What would fix it:** a biz-level Unit-of-Work — biz opens a transaction, hands it to each Writer, commits at the end. Or full domain-events + reconciler (heavier).

**When to fix:** the first cross-aggregate invariant that must hold atomically (e.g., "adding a DraftPick MUST invalidate PlayerListing.availability atomically"). None exist yet.

### 3. No domain events, no propagation

**What it is:** Aggregates don't publish updates. Biz orchestrates in sequence. Nothing subscribes to state changes.

**What we lose:** cache invalidation, downstream webhooks, async materialized views. All deferred.

**What would fix it:** standard domain-events pattern — Writer emits events on save, biz dispatches, subscribers react. Or postgres LISTEN/NOTIFY for lightweight fan-out.

**When to fix:** first real consumer that needs to react to aggregate updates. YAGNI for v0.1.0.

### 4. Alias resolution is get-or-create with no reconciliation

**What it is:** When an adapter sees a source ID it doesn't recognize, it inserts a new `player_source_ids` row pointing at a freshly-generated canonical UUID. No cross-source reconciliation happens — if Sleeper's `player_id=4046` and FantasyPros's `player_id=12345` both refer to Patrick Mahomes, they get different canonical UUIDs unless something explicitly links them.

**Bootstrap fix:** import the `mayscopeland/ffb_ids` CSV as seed data — populates cross-source alias rows day one, guarantees canonical-UUID convergence for players present in that mapping.

**Runtime fix:** name-match reconciliation service — when a new alias row is created, check if `(name, team, position)` matches an existing canonical player; if so, link to the existing UUID instead of minting a new one.

**When to fix:** as soon as a second source populates `Player` (which is v0.1.0 scope — the moment FantasyPros or ChatGPT scout adapters land alongside Sleeper). Recommend seed-CSV path unless it turns out to be stale.

---

## Design decisions log

One-line back-reference per ADR that shapes this ontology.

- **ADR-001** — Framework stack pinned on alpha releases
- **ADR-002** — Bounded contexts + anti-corruption seam (source integration vs. fantasy planning)
- **ADR-003** — Reader/Writer capability split on domain repos *(amended by ADR-013 — introduces Upstream as a third interface for source adapters)*
- **ADR-004** — POST as sole v0.1.0 trigger
- **ADR-005** — Player identity source-anchored *(SUPERSEDED by ADR-007 §2)*
- **ADR-006** — Mirror-only scope *(amended by ADR-010 to permit computed points from mirrored stats + rules)*
- **ADR-007** — Domain-driven multi-source architecture; UUID identity, alias tables, DraftProfile split, no Source in domain
- **ADR-008** — Yahoo Fantasy Sports API access gating (motivates parking per-league bucket + reducing platform dependence)
- **ADR-010** — Calculate-path fantasy points; introduces `PlayerWeekStat` + `biz.ComputeFantasyPoints` *(amended by ADR-012 — FantasyPros-as-raw-stats claim retracted; source deferred to v0.2)*
- **ADR-011** — `PlayerWeekView` supersedes `DraftProfile`; week=0/N unification
- **ADR-012** — FantasyPros Premium API as primary numeric source for `PlayerWeekView`; retracts ADR-010's FantasyPros-as-raw-stats claim
- **ADR-013** — Splits `Reader` into `Reader` (canonical-store) + `Upstream` (source-adapter, List-only); amends ADR-003
- **Additive reconcile (2026-07)** — this doc's aggregate diagrams renamed `LastUpdatedAt` → `LastSyncedAt` across every aggregate (mirror-only semantics make "synced" the truer verb; code was already right) and `PlayerWeekView.Tier` → `NumericTier` (disambiguates from the narrative `Tier` value object). No ADR — additive naming alignment per this doc's change protocol.

Any claim in this document should trace to one of the ADRs above (or the change protocol below).

---

## Change protocol

This document is code-shaping. Change classes:

- **Aggregate-shape changes** (new aggregate, new identity, new field on existing aggregate, boundary shift): require a new ADR under `docs/adr/` explaining the shift. This doc updates to match after the ADR is Accepted.
- **Additive changes** (new source contributing to an existing aggregate, new v0.2 aggregate named but not detailed, new value in an existing enum): update this doc directly; no ADR required.
- **Every change**: update the ubiquitous language table first, then downstream sections.

ADRs are the ledger of record; this document reflects them.
