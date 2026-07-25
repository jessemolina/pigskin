# Pigskin Domain Ontology

Definitions of the concepts, boundaries, and aggregates that shape pigskin's code. This document is the ubiquitous language reference — code that contradicts what's here should be changed to match, or the ontology should be updated deliberately.

Scope: v0.1.0 aggregates in full detail; v0.2+ aggregates named but not detailed.

---

## Bounded contexts

```
┌────────────────────────────────────┐   ┌────────────────────────────────────┐
│  Source Integration Context        │   │  Fantasy Planning Context          │
│  (per platform)                    │   │  (pigskin's domain)                │
│                                    │   │                                    │
│  pkg/yahoo/                        │   │  internal/domain/                  │
│    Wire client — OAuth, rate       │   │    Season, League, Team,           │
│    limit, pagination, wire types   │   │    Player, PlayerListing,          │
│    (yahoo.League, yahoo.Player).   │   │    Draft, DraftPick                │
│    Portable; no pigskin imports.   │   │                                    │
│               │                    │   │                                    │
│               ▼ used by            │   │                                    │
│  internal/data/yahoo/              │──▶│  Domain interfaces satisfied       │
│    Adapters — implement domain     │   │  (yahoo returns domain models via  │
│    Reader interfaces. Translation  │   │   internal/data/yahoo/ adapters).  │
│    lives here (private per file).  │   │                                    │
│                                    │   │                                    │
│  Vocabulary: game_key,             │   │  Vocabulary: season_id,            │
│  league_key, player_key,           │   │  league_id, player_id,             │
│  editorial_team_abbr               │   │  Position, NFLTeam                 │
└────────────────────────────────────┘   └────────────────────────────────────┘

Translation seam: internal/data/yahoo/{aggregate}.go (private helper per adapter).
SyncService in internal/biz/ (flat package: sync.go alongside registry.go,
reads.go, doc.go) is a thin orchestrator — consumes domain interfaces only;
never imports pkg/yahoo/.
```

**Boundary rules:**
- `pkg/yahoo/` (and future `pkg/espn/`) know nothing about pigskin — no imports from `internal/`
- `internal/data/yahoo/{aggregate}.go` is the only code that imports both `pkg/yahoo/` and `internal/domain/{aggregate}/` — translation lives here as a private helper
- `internal/domain/` never imports from `pkg/*` or `internal/data/`
- `internal/biz/` (including sync) never imports from `pkg/yahoo/` — it consumes domain interfaces only, receiving concrete implementations via constructor injection at `cmd/`
- `internal/api/` never imports `pkg/yahoo/` or `internal/data/` directly — reaches domain through biz

---

## Ubiquitous language

| Term | Meaning | Notes |
|---|---|---|
| **Season** | NFL year (2026, 2027, ...) | Maps to Yahoo `game_key` |
| **Week** | One week of NFL games within a season | 1-18 regular, then playoffs |
| **Source** | External fantasy provider | Yahoo, ESPN (future) |
| **League** | Private competition under agreed rules | Season-scoped |
| **Team** | A manager's roster within a league | One manager owns one team per league |
| **Manager** | The human running a team | Represented by name for now (v0.2+ for user model) |
| **Player** | Real NFL player | Spans seasons and leagues |
| **Position** | Fantasy-eligible role | QB, RB, WR, TE, K, DEF |
| **NFLTeam** | Real NFL team | KC, BUF, SF, ... (abbreviation) |
| **PlayerListing** | A player as seen inside one league | Where per-league opinions land (ADP, ranking, availability) |
| **Availability** | Roster status in a league | drafted / available / on-waivers |
| **Draft** | Season-start selection event | One per league |
| **DraftPick** | Single selection in a draft | round + pick + team + player |
| **ADP** | Average Draft Position | Source-provided |
| **Ownership%** | Fraction of leagues where owned | Source-provided |
| **ScoringSettings** | Rules for stats → points | Per league |
| **RosterConfig** | Required positions and counts | Per league (QB×1, RB×2, WR×2, FLEX×1, ...) |

**Naming discipline**: never call a Yahoo model a domain term. It is `yahoo.Player` in the source context; `player.Player` in the domain. Translation is explicit, not implicit.

---

## Aggregates — v0.1.0 scope

### 1. Season (aggregate root)

```
Season
├── id            (int, e.g., 2026)
├── yahoo_game_key (string, e.g., "nfl.2026")
├── is_current    (bool)
├── regular_weeks (int, e.g., 18)
└── playoff_start (int, e.g., 15)
```

- **Entities**: none
- **Value objects**: none
- **Provenance**: canonical (we assert it), cross-season
- **Mutability**: essentially write-once per year

---

### 2. League (aggregate root, season-scoped)

```
League
├── id                (UUID)
├── season_id         (FK → Season)
├── source            (enum: yahoo, espn)
├── external_key      (string, e.g., "nfl.l.12345")
├── name
├── num_teams
├── current_week
├── draft_status      (enum: predraft, in_progress, complete)
├── LeagueSettings    (entity within)
│   ├── ScoringSettings (value object)
│   └── RosterConfig    (value object)
└── Teams              (entity list within)
    └── Team
        ├── id
        ├── external_key
        ├── name
        ├── manager_name
        ├── wins / losses / points_for / points_against
        └── playoff_seed
```

- **Entities**: Team, LeagueSettings
- **Value objects**: ScoringSettings, RosterConfig, DraftStatus
- **Provenance**: mirrored from source
- **Mutability**: overwrite-on-sync
- **Access rule**: Teams and LeagueSettings only reached through League

---

### 3. Player (aggregate root, cross-season)

```
Player
├── id                (source-anchored today: yahoo_player_key. Upgradeable to synthetic + aliases.)
├── full_name / first_name / last_name
├── position          (Position value object)
├── nfl_team          (NFLTeam value object)
├── injury_status     (enum: healthy, questionable, doubtful, out, IR)
├── bye_week          (season-scoped attribute — nuance below)
└── last_synced_at
```

- **Entities**: none (v0.1.0); PlayerAlias added in v0.2+ if multi-source
- **Value objects**: Position, NFLTeam, InjuryStatus
- **Provenance**: mirrored (identity + attributes from Yahoo)
- **Mutability**: overwrite-on-sync
- **Nuance**: `bye_week` is a season-scoped attribute of a season-independent entity. For v0.1.0, park it on Player (only one season active). If we go multi-season live, move to `player_season_attributes(player_id, season_id, bye_week, ...)`.

---

### 4. PlayerListing (aggregate root, per-league view)

```
PlayerListing
├── id                       (UUID)
├── league_id                (FK → League)
├── player_id                (FK → Player)
├── ranking                  (source-provided overall rank)
├── position_rank            (source-provided position rank)
├── adp                      (Average Draft Position)
├── projected_season_points  (source projection under this league's scoring)
├── ownership_pct
├── availability             (enum: drafted, available, on_waivers)
├── on_team_id               (FK → Team, nullable — set when drafted)
└── last_synced_at
```

- **Entities**: none
- **Value objects**: Availability
- **Provenance**: mirrored (per-league opinion from source)
- **Mutability**: overwrite-on-sync
- **Rationale for own aggregate**: heavily queried as top-level ("give me available WRs in league X ranked by ADP"). Cross-aggregate references by ID only.

---

### 5. Draft (aggregate root, per-league)

```
Draft
├── id                (UUID)
├── league_id         (FK → League)
├── status            (DraftStatus)
├── draft_type        (enum: snake, auction)
├── started_at
├── completed_at
└── DraftPicks        (entity list within, ordered by pick_number)
    └── DraftPick
        ├── pick_number
        ├── round
        ├── team_id
        ├── player_id
        ├── cost         (for auction, else null)
        └── picked_at
```

- **Entities**: DraftPick
- **Value objects**: DraftStatus, DraftType
- **Provenance**: mirrored
- **Mutability**: overwrite-on-sync while in-progress; effectively write-once after completion

---

## Aggregates deferred to v0.2+

Named here so the ontology is complete; not scoped for v0.1.0.

- **Matchup** — head-to-head weekly, per league. `(league_id, week, home_team_id, away_team_id, home_score, away_score, projected_*)`.
- **RosterSnapshot** — a team's lineup for a given week. `(team_id, week, starters, bench)`. History-preserving.
- **Transaction** — audit of adds/drops/trades. Append-only. `(league_id, timestamp, type, player_ids, team_ids)`.
- **PlayerListingSnapshot** — history-preserving copy of PlayerListing per week (for trend queries). Alternative to appending versions on PlayerListing itself.
- **PlayerStats** — canonical weekly production (if pigskin ever grows into a stats engine). Not needed for the mirror-only shape.

---

## Relationships map

```
Season 1 ────────── * League
                       │
                       ├─── * Team
                       ├─── 1 LeagueSettings
                       ├─── 1 Draft
                       │        └─── * DraftPick
                       │                  ├── team_id  (→ Team)
                       │                  └── player_id (→ Player)
                       └─── * PlayerListing
                                  ├── player_id (→ Player)
                                  └── on_team_id (→ Team, nullable)

Player  1 ────────── * PlayerListing          (across leagues)
Player  1 ────────── * DraftPick              (across leagues via Draft)
```

Cross-aggregate references are always by ID. Never object references.

---

## Provenance & lifecycle classification

| Aggregate | Provenance | Temporal | Mutability | Sync order |
|---|---|---|---|---|
| Season | canonical | cross-season | write-once | 1 |
| Player | mirrored | cross-season | overwrite-on-sync | 2 |
| League | mirrored | season-scoped | overwrite-on-sync | 3 |
| Team | mirrored (via League) | season-scoped | overwrite-on-sync | 3 |
| LeagueSettings | mirrored (via League) | season-scoped | write-once-ish | 3 |
| PlayerListing | mirrored | season-scoped (via League) | overwrite-on-sync | 4 |
| Draft | mirrored | season-scoped (via League) | overwrite-until-complete | 5 |
| DraftPick | mirrored (via Draft) | season-scoped | write-once after draft ends | 5 |

**Sync order matters** because of referential integrity: PlayerListing.player_id and PlayerListing.league_id both must exist before the listing lands. This is why sync is orchestrated (serial by aggregate class, not naively parallelized).

---

## Aggregate boundary rules

1. **Only aggregate roots have IDs referenced from outside.** DraftPick.id exists but only Draft.id is referenced by other aggregates.
2. **Cross-aggregate references are by ID.** PlayerListing holds `player_id`, not a `*Player`.
3. **Entities within an aggregate are accessed through the root.** No handler queries Teams directly — it queries via League.
4. **The domain never learns platform vocabulary.** `yahoo_player_key` becomes `player_id` at the sync boundary. `game_key` becomes `season.yahoo_game_key` attribute.
5. **`internal/data/yahoo/` is the only bridge between contexts.** Translation from wire types to domain models lives inside per-aggregate adapter files there as private helpers. `internal/biz/`, `internal/domain/`, and `internal/api/` never import `pkg/yahoo/`.

---

## Change protocol

This document is code-shaping. Changes require:
- An ADR under `docs/adr/` explaining the shift
- Code changes to match (interfaces, tables, tests)
- The ubiquitous language table updated first, then downstream sections
