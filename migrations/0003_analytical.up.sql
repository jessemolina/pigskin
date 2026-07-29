-- 0003_analytical.sql
--
-- The cross-league week-scoped analytical context: PlayerWeekView per
-- ADR-011 and PlayerWeekStat per ADR-010. Both aggregates are keyed on
-- (season, week, player, ...) and evolve week-over-week; historical
-- rows are never deleted.
--
-- PlayerWeekView unifies preseason and in-season analytical views:
-- week=0 is the draft snapshot (ADP + projections + rankings under
-- pre-draft conditions), weeks 1..22 hold in-season snapshots (rankings
-- shift with news; ADP is stale). PlayerWeekStat holds the raw
-- league-agnostic NFL stat line — biz.ComputeFantasyPoints multiplies
-- it against a League.ScoringSettings to produce per-league points on
-- demand (the calculate path).
--
-- Design choices:
--   * scoring_format is TEXT constrained by CHECK — sidesteps ALTER TYPE
--     friction if SuperFlex / Dynasty is added later.
--   * Grade columns store the raw enum string ("Elite", "Above Average",
--     ...) — the ordinal encoding lives on the domain value object as a
--     computed view, not a persisted column.
--   * Narrative + team-grade fields default to '' / FALSE. In v0.1.0 no
--     source populates them; they light up when a scout adapter lands.
--   * PlayerWeekStat has no week=0 — real-game stats do not exist for
--     a preseason snapshot. The CHECK constraint enforces it.
--   * Indexes support two dominant query shapes: the draft board (given
--     season + week + format, top-N by rank_ecr) and the trend timeline
--     (given player + format, ordered by week).

-- ─────────────────────────────────────────────────────────
-- PlayerWeekView (per ADR-011)
-- ─────────────────────────────────────────────────────────

CREATE TABLE player_week_views (
    season_id              INT NOT NULL REFERENCES seasons(id),
    week                   INT NOT NULL,
    player_id              UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    scoring_format         TEXT NOT NULL,

    -- Ranking — universal across weeks.
    rank_ecr               DOUBLE PRECISION NOT NULL DEFAULT 0,
    rank_min               INT NOT NULL DEFAULT 0,
    rank_max               INT NOT NULL DEFAULT 0,
    rank_stddev            DOUBLE PRECISION NOT NULL DEFAULT 0,
    position_rank          INT NOT NULL DEFAULT 0,
    numeric_tier           INT NOT NULL DEFAULT 0,

    -- Draft-only — populated at week=0.
    adp                    DOUBLE PRECISION NOT NULL DEFAULT 0,
    adp_stddev             DOUBLE PRECISION NOT NULL DEFAULT 0,

    -- Projections — weekly at week=1..N, season-remaining at week=0.
    projected_points       DOUBLE PRECISION NOT NULL DEFAULT 0,

    -- Analytical — populated by future scout adapters.
    narrative_tier         TEXT NOT NULL DEFAULT '',
    commentary             TEXT NOT NULL DEFAULT '',
    verdict_tag            TEXT NOT NULL DEFAULT '',
    is_breakout            BOOLEAN NOT NULL DEFAULT FALSE,

    -- Ownership signal — cross-league fraction of rosters.
    ownership_pct          DOUBLE PRECISION NOT NULL DEFAULT 0,

    -- Team-context grades — populated by future scout adapters.
    team_ol_grade          TEXT NOT NULL DEFAULT '',
    team_defense_grade     TEXT NOT NULL DEFAULT '',
    team_fantasy_env_grade TEXT NOT NULL DEFAULT '',

    last_synced_at         TIMESTAMPTZ NOT NULL DEFAULT now(),

    PRIMARY KEY (season_id, week, player_id, scoring_format),

    CHECK (week BETWEEN 0 AND 22),
    CHECK (scoring_format IN ('standard', 'ppr', 'half_ppr'))
);

-- Hot draft-board query: top-N by consensus rank in a given season+week+format.
CREATE INDEX player_week_views_draft_board
    ON player_week_views (season_id, week, scoring_format, rank_ecr);

-- Player timeline: how did this player's tier/rank evolve week-over-week?
CREATE INDEX player_week_views_trend
    ON player_week_views (player_id, scoring_format, week);

-- ─────────────────────────────────────────────────────────
-- PlayerWeekStat (per ADR-010)
-- ─────────────────────────────────────────────────────────

CREATE TABLE player_week_stats (
    season_id       INT NOT NULL REFERENCES seasons(id),
    week            INT NOT NULL,
    player_id       UUID NOT NULL REFERENCES players(id) ON DELETE CASCADE,

    -- Passing.
    pass_attempts     INT NOT NULL DEFAULT 0,
    pass_completions  INT NOT NULL DEFAULT 0,
    pass_yards        INT NOT NULL DEFAULT 0,
    pass_tds          INT NOT NULL DEFAULT 0,
    pass_ints         INT NOT NULL DEFAULT 0,

    -- Rushing.
    rush_attempts     INT NOT NULL DEFAULT 0,
    rush_yards        INT NOT NULL DEFAULT 0,
    rush_tds          INT NOT NULL DEFAULT 0,

    -- Receiving.
    targets           INT NOT NULL DEFAULT 0,
    receptions        INT NOT NULL DEFAULT 0,
    rec_yards         INT NOT NULL DEFAULT 0,
    rec_tds           INT NOT NULL DEFAULT 0,

    -- Misc offense.
    fumbles_lost           INT NOT NULL DEFAULT 0,
    two_point_conversions  INT NOT NULL DEFAULT 0,

    -- Kicking — populated for K.
    fg_made           INT NOT NULL DEFAULT 0,
    fg_attempts       INT NOT NULL DEFAULT 0,
    xp_made           INT NOT NULL DEFAULT 0,
    fg_made_0_39      INT NOT NULL DEFAULT 0,
    fg_made_40_49     INT NOT NULL DEFAULT 0,
    fg_made_50_plus   INT NOT NULL DEFAULT 0,

    -- Defense / Special Teams — populated for DEF.
    sacks             INT NOT NULL DEFAULT 0,
    ints              INT NOT NULL DEFAULT 0,
    fum_rec           INT NOT NULL DEFAULT 0,
    defensive_tds     INT NOT NULL DEFAULT 0,
    safeties          INT NOT NULL DEFAULT 0,
    points_allowed    INT NOT NULL DEFAULT 0,
    yards_allowed     INT NOT NULL DEFAULT 0,

    last_synced_at    TIMESTAMPTZ NOT NULL DEFAULT now(),

    PRIMARY KEY (season_id, week, player_id),

    CHECK (week BETWEEN 1 AND 22)
);

-- Weekly grid: all stats for a given season+week.
CREATE INDEX player_week_stats_by_week
    ON player_week_stats (season_id, week);

-- Player timeline: how did this player's stats trend across weeks?
CREATE INDEX player_week_stats_by_player
    ON player_week_stats (player_id, season_id, week);
