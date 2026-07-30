-- 0004_projections.sql
--
-- ProjectedPlayerWeek per ADR-014's calculate path for projections. Keyed
-- on (season, week, player) — projections are league-neutral raw stat
-- lines. Multiplying against league.ScoringSettings via
-- biz.ComputeProjectedFantasyPoints produces per-league projected points
-- on demand.
--
-- Design choices:
--   * All numeric columns are DOUBLE PRECISION — projections are
--     expected values (e.g., 4287.3 pass yds).
--   * Fumbles stores total projected fumbles per the source publication;
--     scoring rules treat it as the fumbles-lost approximation (see the
--     aggregate doc for the semantic caveat).
--   * Kicking is totals only (fg_made / fg_attempts / xp_made);
--     distance-split kicker projections are a future extension.
--   * Defense/ST fields cover sacks/ints/fumble-recovery/def_td/safety;
--     points-allowed is omitted because the source publishes a 7-bucket
--     distribution rather than a single integer, and biz's compute path
--     wants an integer (issue #58 skips DEF override for that reason).
--   * Week=0 is permitted — the FantasyPros preseason snapshot is the
--     season-remaining projection, the shape used at draft time.
--   * Indexes support two dominant query shapes: the draft-board join
--     (given season+week, all players) and the player timeline.

CREATE TABLE projected_player_weeks (
    season_id           INT NOT NULL REFERENCES seasons(id),
    week                INT NOT NULL,
    player_id           UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,

    -- Passing.
    pass_attempts       DOUBLE PRECISION NOT NULL DEFAULT 0,
    pass_completions    DOUBLE PRECISION NOT NULL DEFAULT 0,
    pass_yards          DOUBLE PRECISION NOT NULL DEFAULT 0,
    pass_tds            DOUBLE PRECISION NOT NULL DEFAULT 0,
    pass_ints           DOUBLE PRECISION NOT NULL DEFAULT 0,

    -- Rushing.
    rush_attempts       DOUBLE PRECISION NOT NULL DEFAULT 0,
    rush_yards          DOUBLE PRECISION NOT NULL DEFAULT 0,
    rush_tds            DOUBLE PRECISION NOT NULL DEFAULT 0,

    -- Receiving.
    targets             DOUBLE PRECISION NOT NULL DEFAULT 0,
    receptions          DOUBLE PRECISION NOT NULL DEFAULT 0,
    rec_yards           DOUBLE PRECISION NOT NULL DEFAULT 0,
    rec_tds             DOUBLE PRECISION NOT NULL DEFAULT 0,

    -- Misc offense.
    fumbles                  DOUBLE PRECISION NOT NULL DEFAULT 0,
    two_point_conversions    DOUBLE PRECISION NOT NULL DEFAULT 0,

    -- Kicking (totals; distance-split is a future extension).
    fg_made             DOUBLE PRECISION NOT NULL DEFAULT 0,
    fg_attempts         DOUBLE PRECISION NOT NULL DEFAULT 0,
    xp_made             DOUBLE PRECISION NOT NULL DEFAULT 0,

    -- Defense / Special Teams.
    sacks               DOUBLE PRECISION NOT NULL DEFAULT 0,
    ints                DOUBLE PRECISION NOT NULL DEFAULT 0,
    fum_rec             DOUBLE PRECISION NOT NULL DEFAULT 0,
    defensive_tds       DOUBLE PRECISION NOT NULL DEFAULT 0,
    safeties            DOUBLE PRECISION NOT NULL DEFAULT 0,

    last_synced_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

    PRIMARY KEY (season_id, week, player_id),

    CHECK (week BETWEEN 0 AND 22)
);

-- Weekly grid: all projections for a given season+week (draft board).
CREATE INDEX projected_player_weeks_by_week
    ON projected_player_weeks (season_id, week);

-- Player timeline: how did this player's projected line evolve week over
-- week?
CREATE INDEX projected_player_weeks_by_player
    ON projected_player_weeks (player_id, season_id, week);
