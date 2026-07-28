# Pigskin Domain Ontology

Definitions of the concepts, boundaries, and aggregates that shape pigskin's code. This document is the ubiquitous language reference — code that contradicts what's here should be changed to match, or the ontology should be updated deliberately.

Scope: v0.1.0 aggregates in full detail; v0.2+ aggregates named but not detailed.

**Architectural stance:** Domain-driven, source-invisible. Sources are infrastructure — how we know things, not what we know. Sources plug in as adapters; the domain expresses the business problem (fantasy draft strategy). See ADR-007.

---

## Bounded contexts

```
┌─────────────────────────────────────────┐   ┌──────────────────────────────────┐
│  Source Integration Context             │   │  Fantasy Planning Context        │
│  (per source, infrastructure)           │   │  (pigskin's domain)              │
│                                         │   │                                  │
│  pkg/{source}/                          │   │  internal/domain/                │
│    Wire clients — HTTP, auth,           │   │    Season, Player, DraftProfile, │
│    pagination, wire types.              │   │    League, Team, LeagueSettings, │
│    Portable; no pigskin imports.        │   │    Draft, PlayerListing          │
│    (pkg/yahoo, pkg/sleeper, ...)        │   │                                  │
│               │                         │   │  Value objects: Position,        │
│               ▼                         │   │    NFLTeam, InjuryStatus,        │
│  internal/data/{source}/                │   │    ScoringFormat, Availability,  │
│    Adapters — implement domain Reader   │   │    DraftStatus, DraftType, ...   │
│    interfaces per aggregate. Own        │   │                                  │
│    identity resolution via alias        │   │  Repository interfaces:          │
│    tables (private per package).        │   │    Reader / Writer / ReadWriter  │
│    (sleeper/, fantasypros/, yahoo/,     │   │    per aggregate (ADR-003)       │
│     manual/, ...)                       │   │                                  │
│                                         │   │  No source vocabulary anywhere.  │
│  Vocabulary: source-native keys         │   │  Vocabulary: player_id (UUID),   │
│    (yahoo player_key, sleeper           │   │    league_id (UUID), season_id   │
│    player_id, ...)                      │   │    (int), aggregate scope        │
└────────────────┬────────────────────────┘   └──────────────────────────────────┘
                 │                                            ▲
                 │                                            │
                 └──────► internal/biz/ (orchestration) ──────┘
                            Invokes adapters, merges multi-source
                            partials by priority config, calls
                            single Writer per aggregate. Owns the
                            "which source wins for which field" logic.

Data layer state (postgres — infrastructure):
  players, leagues, teams, draft_profiles, drafts, draft_picks, player_listings,
  seasons, league_settings, player_source_ids, league_source_ids.
```

**Boundary rules:**

- `pkg/{source}/` know nothing about pigskin — no imports from `internal/`. Portable if we ever spin one out to its own repo.
- `internal/data/{source}/{aggregate}.go` is the only code that imports both `pkg/{source}/` and `internal/domain/{aggregate}/`. Translation lives here as private helpers. Identity resolution via alias tables (`player_source_ids`, `league_source_ids`) is a private concern of these adapters.
- `internal/domain/` never imports from `pkg/*` or `internal/data/`. No `Source` type. No source-tagged fields. No source vocabulary.
- `internal/biz/` (including sync) invokes adapters and postgres via constructor-injected interfaces. Biz owns multi-source composition — priority config per attribute, merge algorithm, single Writer call per aggregate. Biz knows sources (it wires them); domain does not.
- `internal/api/` never imports `pkg/{source}/` or `internal/data/{source}/` directly — reaches domain through biz.

---

## Ubiquitous language

| Term | Meaning | Notes |
|---|---|---|
| **Season** | NFL year (2026, 2027, ...) | Canonical; asserted by pigskin, not synced |
| **Week** | One week of NFL games within a season | 1-18 regular, then playoffs |
| **League** | Private competition under agreed rules | Season-scoped; competition-level aggregate |
| **Team** | A manager's roster within a league | One manager owns one team per league |
| **Manager** | The human running a team | Represented by name for now (v0.2+ user model) |
| **Player** | Real NFL player | Cross-season, cross-league; canonical `Player.ID` is a pigskin UUID |
| **Position** | Fantasy-eligible role | QB, RB, WR, TE, K, DEF |
| **NFLTeam** | Real NFL team | KC, BUF, SF, ... (abbreviation) |
| **ScoringFormat** | Rules variant for scoring | standard, ppr, half_ppr |
| **DraftProfile** | Consensus pre-draft outlook for a player | Cross-league; per `(player, season, scoring_format)` |
| **PlayerListing** | A player's status inside one specific league | Per-league opinion — availability, on-team, league-specific rank |
| **Availability** | Roster status in a league | drafted / available / on_waivers |
| **Draft** | Season-start selection event | One per league |
| **DraftPick** | Single selection in a draft | round + pick + team + player |
| **ADP** | Average Draft Position | May be source-specific or consensus depending on aggregate |
| **Ownership%** | Fraction of leagues where owned | Cross-league (in DraftProfile) or in-league (in PlayerListing) |
| **ScoringSettings** | Rules for stats → points | Per league (in LeagueSettings) |
| **RosterConfig** | Required positions and counts | Per league (in LeagueSettings) |
| **Adapter** | Source-scoped code that translates wire → domain | Lives in `internal/data/{source}/` |
| **Alias table** | Data-layer mapping from source ID to canonical UUID | `player_source_ids`, `league_source_ids`; adapter-only access |

**Naming discipline:** the domain never learns source vocabulary. A Sleeper `player_id` and a Yahoo `player_key` are both alias values stored in `player_source_ids`; the domain sees only `Player.ID` (UUID). Translation is explicit and lives in adapter code.

---

## Aggregate scope

Aggregates split cleanly by whether they are cross-league (canonical/consensus) or per-league (competition-scoped). This scoping determines which adapters can populate them and whether v0.1.0 ships them.

| Cross-league (canonical / consensus) | Per-league (competition-scoped) |
|---|---|
| Season | League |
| Player | Team |
| DraftProfile | LeagueSettings |
| | Draft |
| | PlayerListing |

- **Cross-league bucket** ships in v0.1.0 via Sleeper (Player) + FantasyPros (DraftProfile) adapters. No specific-league platform access required.
- **Per-league bucket** ships when a league adapter unblocks — Yahoo (pending API approval per ADR-008), ESPN (cookie-based, ToS-grey), or manual (user CSV import).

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
├── InjuryStatus  (value object)
├── ByeWeek       (season-scoped attribute — see nuance)
├── Active        (bool)
└── LastUpdatedAt (timestamp)
```

- **Identity**: synthetic UUID owned by pigskin. Source keys (`sleeper_id`, `yahoo_player_key`, `espn_id`) live in `player_source_ids`; adapters resolve them to Player.ID on translate.
- **Adapters that populate**: Sleeper (identity + injury + depth chart); Yahoo (when unblocked; adds league-context attributes); ESPN (potential future — news, tier).
- **Composition**: single source (Sleeper) in v0.1.0; multi-source via biz merge (ADR-007) when a second adapter arrives.
- **Provenance**: mirrored — pigskin does not assert player attributes independently
- **Mutability**: overwrite-on-sync
- **Nuance**: `ByeWeek` is a season-scoped attribute of a season-independent entity. For v0.1.0 (single active season), park it on Player. Multi-season live requires `player_season_attributes(player_id, season_id, bye_week, ...)`.

Supersedes ADR-005's source-anchored identity (per ADR-007).

---

### 3. DraftProfile (cross-league, consensus)

```
DraftProfile
├── PlayerID              (FK → Player)
├── SeasonID              (FK → Season)
├── ScoringFormat         (value object: standard | ppr | half_ppr)
├── ADP                   (float — average draft position, consensus)
├── OverallRank           (int)
├── PositionRank          (int)
├── ProjectedSeasonPoints (float)
├── OwnershipPct          (float 0.0..1.0)
├── ADPStdDev             (float — spread across drafts)
└── LastUpdatedAt         (timestamp)
```

- **Identity**: composite `(PlayerID, SeasonID, ScoringFormat)`. No separate synthetic ID; the natural key is the identity.
- **Adapters that populate**: FantasyPros (consensus ADP + rankings + projections); Sleeper trending (secondary, add/drop momentum); possibly ESPN (season-specific projections).
- **Composition**: multi-source likely from day one — FantasyPros for ADP, Sleeper for trending signals. Biz merges by priority (ADR-007).
- **Provenance**: mirrored — consensus data aggregated by external sources
- **Mutability**: overwrite-on-sync
- **Rationale for own aggregate**: cross-league consensus is a fundamentally different scope from per-league opinion. Same field names as PlayerListing (`adp`, `projected_season_points`) but different semantics — aggregate scope is the disambiguator. Extracting DraftProfile also lets v0.1.0 ship without any league adapter.

---

### 4. League (per-league, competition-scoped)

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
└── LastUpdatedAt   (timestamp)
```

- **Identity**: synthetic UUID owned by pigskin. Source keys (`yahoo_league_key`, ESPN league id, ...) live in `league_source_ids`. A single canonical League may have multiple source aliases if the same league is mirrored by more than one adapter.
- **No `Source` field**: which platform this league lives on is infrastructure metadata (via `league_source_ids`), not a domain attribute. If a UI needs to display "this league is on Yahoo," it queries the alias table via a service method, not a domain field.
- **Adapters that populate**: Yahoo (pending ADR-008 approval); ESPN (potential); manual CSV (offline path).
- **Composition**: single source per League instance (a specific league lives on one platform). Different League instances can be from different sources.
- **Provenance**: mirrored
- **Mutability**: overwrite-on-sync
- **Access rule**: Teams and LeagueSettings only reached through League (aggregate boundary)

Parked in v0.1.0 pending an adapter (Yahoo per ADR-008, or manual CSV).

---

### 5. Team (per-league, entity within League aggregate)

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

- **Identity**: synthetic UUID. Source key in `team_source_ids` if we later need per-team aliases (currently absorbed into `league_source_ids` scope; may extract).
- **Access**: only through League root. External aggregates reference Team by `Team.ID`.
- **Provenance**: mirrored (via League adapter)

---

### 6. LeagueSettings (per-league, entity within League aggregate)

```
LeagueSettings
├── ScoringSettings    (value object: map[stat_id]point_value)
└── RosterConfig       (value object: map[position]count)
```

- 1:1 with League; no independent identity
- Loaded through League
- Complex/irregular shape stored as JSONB per ADR-007 (hybrid schema: hot columns normalized, irregular config as JSONB)

---

### 7. Draft (per-league)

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

### 8. PlayerListing (per-league)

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
└── LastUpdatedAt           (timestamp)
```

- **Identity**: composite `(LeagueID, PlayerID)`
- **Scope narrowed to per-league only**: cross-league consensus fields (previously conflated here) moved to DraftProfile per ADR-007. Field names may overlap DraftProfile (`adp`, `projected_season_points`) — aggregate scope is the disambiguator.
- **Provenance**: mirrored (per-league opinion from source)
- **Mutability**: overwrite-on-sync

Parked with League in v0.1.0.

---

## Aggregates deferred to v0.2+

Named here so the ontology is complete; not scoped for v0.1.0.

- **Matchup** — head-to-head weekly, per league. `(league_id, week, home_team_id, away_team_id, home_score, away_score, projected_*)`.
- **RosterSnapshot** — a team's lineup for a given week. `(team_id, week, starters, bench)`. History-preserving.
- **Transaction** — audit of adds/drops/trades. Append-only. `(league_id, timestamp, type, player_ids, team_ids)`.
- **DraftProfileSnapshot** — history-preserving copy of DraftProfile per week (for trend queries). Alternative to appending versions on DraftProfile itself.
- **PlayerStats** — canonical weekly production (if pigskin ever grows into a stats engine). Not needed for the mirror-only shape.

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

Season 1 ─────── * DraftProfile     (per scoring format)
                    └── player_id  (→ Player)

Player  1 ─────── * PlayerListing   (across leagues)
Player  1 ─────── * DraftPick       (across leagues via Draft)
Player  1 ─────── * DraftProfile    (across seasons + formats)

Alias tables (data-layer, adapter-only):
  player_source_ids  (source, source_id) → player_id
  league_source_ids  (source, source_id) → league_id
```

Cross-aggregate references are always by ID. Never object references.

---

## Provenance & lifecycle classification

| Aggregate | Scope | Provenance | Temporal | Mutability | v0.1.0 status |
|---|---|---|---|---|---|
| Season | cross-league | canonical | cross-season | write-once | shippable |
| Player | cross-league | mirrored | cross-season | overwrite-on-sync | shippable (Sleeper) |
| DraftProfile | cross-league | mirrored (consensus) | per season+format | overwrite-on-sync | shippable (FantasyPros) |
| League | per-league | mirrored | season-scoped | overwrite-on-sync | parked (Yahoo per ADR-008, or manual) |
| Team | per-league (via League) | mirrored | season-scoped | overwrite-on-sync | parked |
| LeagueSettings | per-league (via League) | mirrored | season-scoped | write-once-ish | parked |
| PlayerListing | per-league | mirrored | season-scoped | overwrite-on-sync | parked |
| Draft | per-league | mirrored | season-scoped | overwrite-until-complete | parked |
| DraftPick | per-league (via Draft) | mirrored | season-scoped | write-once after draft ends | parked |

**Sync order** (biz orchestrator) — enforced by referential integrity:

1. Season (asserted, not synced)
2. Player (Sleeper adapter)
3. DraftProfile (FantasyPros adapter — depends on Player)
4. League (adapter TBD — Yahoo pending, or manual)
5. Team (via League adapter)
6. PlayerListing (adapter TBD — depends on League + Player)
7. Draft + DraftPick (via League adapter — depends on Team + Player)

Steps 1-3 form the cross-league bucket, always runnable. Steps 4-7 require a league adapter.

---

## Aggregate boundary rules

1. **Only aggregate roots have IDs referenced from outside.** DraftPick.id exists but only Draft.id is referenced by other aggregates.
2. **Cross-aggregate references are by ID.** PlayerListing holds `player_id`, not a `*Player`.
3. **Entities within an aggregate are accessed through the root.** No handler queries Teams directly — it queries via League.
4. **The domain never learns source vocabulary.** Source keys become aliases in `player_source_ids` / `league_source_ids`; domain sees UUIDs.
5. **Adapters own translation and identity resolution.** `internal/data/{source}/{aggregate}.go` is the only place that reads/writes alias tables. Domain code never touches them.
6. **Biz owns multi-source composition.** Adapters produce partial domain values (fields the source knows); biz merges by priority config; single Writer call per aggregate.
7. **`internal/domain/` has no `Source` type, no source-tagged fields.** Source concepts live in package names (`internal/data/{source}`) and in alias table `source` columns.

---

## Change protocol

This document is code-shaping. Changes require:
- An ADR under `docs/adr/` explaining the shift
- Code changes to match (interfaces, tables, tests)
- The ubiquitous language table updated first, then downstream sections
