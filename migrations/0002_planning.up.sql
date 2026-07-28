-- 0002_planning.sql
--
-- The v0.1.0 planning-context schema: Season, Player, League (with Teams
-- and LeagueSettings), PlayerListing, Draft (with DraftPicks).
--
-- Design choices:
--   * Canonical UUID ids per ADR-007 (Player, League, Team, Draft).
--     Source-native external keys (Yahoo player keys, Sleeper player ids,
--     etc.) live in the alias tables introduced by migration 0003; no
--     source vocabulary appears in these tables.
--   * Season keeps a natural int primary key (the four-digit year).
--   * Composite natural keys for PlayerListing (league_id, player_id) and
--     DraftPick (draft_id, pick_number).
--   * Hot fields (position, adp, availability, ranking) are normalized
--     columns for direct filter/sort; irregular configuration (league
--     scoring/roster) stays as JSONB.
--   * ON DELETE CASCADE follows aggregate boundaries: dropping a League
--     cascades to its Teams and (transitively) its Drafts + PlayerListings.
--   * Sync order is enforced by referential integrity: Season before
--     League before Team before PlayerListing/Draft.

-- ─────────────────────────────────────────────────────────
-- Seasons
-- ─────────────────────────────────────────────────────────

CREATE TABLE seasons (
    id             INT PRIMARY KEY,
    yahoo_game_key TEXT UNIQUE NOT NULL,
    is_current     BOOLEAN NOT NULL DEFAULT FALSE,
    regular_weeks  INT NOT NULL,
    playoff_start  INT NOT NULL,
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- At most one season may be flagged current.
CREATE UNIQUE INDEX seasons_only_one_current
    ON seasons ((TRUE)) WHERE is_current;

-- ─────────────────────────────────────────────────────────
-- Players
-- ─────────────────────────────────────────────────────────

CREATE TABLE players (
    id             UUID PRIMARY KEY,
    full_name      TEXT NOT NULL,
    first_name     TEXT NOT NULL,
    last_name      TEXT NOT NULL,
    position       TEXT NOT NULL,
    nfl_team       TEXT NOT NULL,
    injury_status  TEXT NOT NULL DEFAULT 'healthy',
    bye_week       INT,
    last_synced_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX players_position ON players (position);
CREATE INDEX players_nfl_team ON players (nfl_team);

-- ─────────────────────────────────────────────────────────
-- Leagues (+ LeagueSettings inline via JSONB)
-- ─────────────────────────────────────────────────────────

CREATE TABLE leagues (
    id             UUID PRIMARY KEY,
    season_id      INT NOT NULL REFERENCES seasons(id),
    name           TEXT NOT NULL,
    num_teams      INT NOT NULL,
    current_week   INT NOT NULL DEFAULT 0,
    draft_status   TEXT NOT NULL DEFAULT 'predraft',
    settings       JSONB NOT NULL DEFAULT '{}'::jsonb,
    last_synced_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX leagues_season ON leagues (season_id);

-- ─────────────────────────────────────────────────────────
-- Teams (entities within League aggregate)
-- ─────────────────────────────────────────────────────────

CREATE TABLE teams (
    id             UUID PRIMARY KEY,
    league_id      UUID NOT NULL REFERENCES leagues(id) ON DELETE CASCADE,
    name           TEXT NOT NULL,
    manager_name   TEXT NOT NULL DEFAULT '',
    wins           INT NOT NULL DEFAULT 0,
    losses         INT NOT NULL DEFAULT 0,
    points_for     DOUBLE PRECISION NOT NULL DEFAULT 0,
    points_against DOUBLE PRECISION NOT NULL DEFAULT 0,
    playoff_seed   INT,
    draft_position INT
);

CREATE INDEX teams_league ON teams (league_id);

-- ─────────────────────────────────────────────────────────
-- PlayerListings (per-league view of a Player)
-- ─────────────────────────────────────────────────────────

CREATE TABLE player_listings (
    league_id                UUID NOT NULL REFERENCES leagues(id) ON DELETE CASCADE,
    player_id                UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    ranking                  INT NOT NULL DEFAULT 0,
    position_rank            INT NOT NULL DEFAULT 0,
    adp                      DOUBLE PRECISION NOT NULL DEFAULT 0,
    projected_season_points  DOUBLE PRECISION NOT NULL DEFAULT 0,
    ownership_pct            DOUBLE PRECISION NOT NULL DEFAULT 0,
    availability             TEXT NOT NULL DEFAULT 'available',
    on_team_id               UUID REFERENCES teams(id) ON DELETE SET NULL,
    last_synced_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (league_id, player_id)
);

-- Hot draft-planning query: available players in a league, sorted by ADP.
CREATE INDEX player_listings_available_by_adp
    ON player_listings (league_id, availability, adp);

-- Position-scoped queries.
CREATE INDEX player_listings_league_player
    ON player_listings (league_id, player_id);

-- ─────────────────────────────────────────────────────────
-- Drafts (+ DraftPicks)
-- ─────────────────────────────────────────────────────────

CREATE TABLE drafts (
    id           UUID PRIMARY KEY,
    league_id    UUID NOT NULL UNIQUE REFERENCES leagues(id) ON DELETE CASCADE,
    status       TEXT NOT NULL DEFAULT 'predraft',
    draft_type   TEXT NOT NULL DEFAULT 'snake',
    started_at   TIMESTAMPTZ,
    completed_at TIMESTAMPTZ
);

CREATE TABLE draft_picks (
    draft_id    UUID NOT NULL REFERENCES drafts(id) ON DELETE CASCADE,
    pick_number INT NOT NULL,
    round       INT NOT NULL,
    team_id     UUID NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    player_id   UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    cost        DOUBLE PRECISION NOT NULL DEFAULT 0,
    picked_at   TIMESTAMPTZ,
    PRIMARY KEY (draft_id, pick_number)
);

CREATE INDEX draft_picks_team   ON draft_picks (team_id);
CREATE INDEX draft_picks_player ON draft_picks (player_id);
