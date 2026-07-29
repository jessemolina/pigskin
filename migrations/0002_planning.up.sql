-- 0002_planning.sql
--
-- The per-league planning context: League (with Teams and JSONB-embedded
-- LeagueSettings), PlayerListing, Draft (with DraftPicks), and the
-- league-side source-alias table.
--
-- Aggregates here are all League-scoped — the ID chain reads
-- Season → League → { Team, PlayerListing, Draft → DraftPick }.
--
-- Design choices:
--   * League and Draft use synthetic UUIDs per ADR-007.
--   * Draft.league_id UNIQUE enforces one Draft per League.
--   * Composite natural keys for PlayerListing (league_id, player_id)
--     and DraftPick (draft_id, pick_number).
--   * Hot fields (adp, availability, ranking) are normalized columns for
--     direct filter/sort; irregular league configuration (scoring +
--     roster) stays as JSONB per ADR-007's hybrid schema call.
--   * ON DELETE CASCADE follows aggregate boundaries: dropping a League
--     cascades to Teams, and transitively to Drafts + PlayerListings.
--   * Sync order is enforced by referential integrity — Season before
--     League before Team before PlayerListing/Draft.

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

-- ─────────────────────────────────────────────────────────
-- League source-id alias table (ADR-007)
-- ─────────────────────────────────────────────────────────

CREATE TABLE league_source_ids (
    source    TEXT NOT NULL,
    source_id TEXT NOT NULL,
    league_id UUID NOT NULL REFERENCES leagues(id) ON DELETE CASCADE,
    PRIMARY KEY (source, source_id)
);

CREATE INDEX league_source_ids_league ON league_source_ids (league_id);
