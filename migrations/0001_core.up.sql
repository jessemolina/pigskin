-- 0001_core.sql
--
-- The cross-league identity spine: Season, Player, and the source-alias
-- table that maps source-native player identifiers to pigskin's canonical
-- UUIDs (ADR-007).
--
-- Aggregates in this migration are the ones every downstream aggregate
-- references (Season by ID; Player by UUID; aliases by adapter code).
-- Splitting them out from planning-context aggregates keeps this file
-- small enough to review whole and makes the ordering constraint
-- explicit: nothing else can migrate until the identity tables exist.
--
-- Design choices:
--   * Season keeps a natural int primary key (the four-digit year).
--   * Player uses a synthetic UUID owned by pigskin (ADR-007). Source
--     keys never surface in the domain; they live in player_source_ids.
--   * Player.active carries roster-status (retired vs. active). Distinct
--     from injury_status, which is per-game availability.
--   * The (source, source_id) primary key on player_source_ids rejects
--     duplicate mappings within one source; a single canonical player_id
--     may appear under multiple (source, source_id) rows — that is the
--     intended shape when a Player is mirrored from more than one source.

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
    active         BOOLEAN NOT NULL DEFAULT TRUE,
    last_synced_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX players_position ON players (position);
CREATE INDEX players_nfl_team ON players (nfl_team);
CREATE INDEX players_active   ON players (active) WHERE active;

-- ─────────────────────────────────────────────────────────
-- Player source-id alias table (ADR-007)
-- ─────────────────────────────────────────────────────────

CREATE TABLE player_source_ids (
    source    TEXT NOT NULL,
    source_id TEXT NOT NULL,
    player_id UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    PRIMARY KEY (source, source_id)
);

CREATE INDEX player_source_ids_player ON player_source_ids (player_id);
