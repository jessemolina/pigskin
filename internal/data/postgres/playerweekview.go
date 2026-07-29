package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
)

// PlayerWeekViewRepository satisfies playerweekview.ReadWriter.
type PlayerWeekViewRepository struct {
	db  *sql.DB
	log *slog.Logger
}

// NewPlayerWeekViewRepository constructs a postgres-backed PlayerWeekView
// repository.
func NewPlayerWeekViewRepository(db *sql.DB, log *slog.Logger) *PlayerWeekViewRepository {
	return &PlayerWeekViewRepository{db: db, log: log}
}

const playerWeekViewColumns = `
	season_id, week, player_id, scoring_format,
	rank_ecr, rank_min, rank_max, rank_stddev, position_rank, numeric_tier,
	adp, adp_stddev,
	projected_points,
	narrative_tier, commentary, verdict_tag, is_breakout,
	ownership_pct,
	team_ol_grade, team_defense_grade, team_fantasy_env_grade,
	last_synced_at`

func scanPlayerWeekView(rs interface {
	Scan(dest ...any) error
}) (*playerweekview.PlayerWeekView, error) {
	var (
		v             playerweekview.PlayerWeekView
		scoringFormat string
		narrativeTier string
		olGrade       string
		defGrade      string
		envGrade      string
	)
	if err := rs.Scan(
		&v.SeasonID, &v.Week, &v.PlayerID, &scoringFormat,
		&v.RankECR, &v.RankMin, &v.RankMax, &v.RankStdDev, &v.PositionRank, &v.NumericTier,
		&v.ADP, &v.ADPStdDev,
		&v.ProjectedPoints,
		&narrativeTier, &v.Commentary, &v.VerdictTag, &v.IsBreakout,
		&v.OwnershipPct,
		&olGrade, &defGrade, &envGrade,
		&v.LastSyncedAt,
	); err != nil {
		return nil, err
	}
	v.ScoringFormat = playerweekview.ScoringFormat(scoringFormat)
	v.NarrativeTier = playerweekview.Tier(narrativeTier)
	v.TeamOLGrade = playerweekview.Grade(olGrade)
	v.TeamDefenseGrade = playerweekview.Grade(defGrade)
	v.TeamFantasyEnvGrade = playerweekview.Grade(envGrade)
	return &v, nil
}

// Get implements playerweekview.Reader.
func (r *PlayerWeekViewRepository) Get(ctx context.Context, k playerweekview.Key) (*playerweekview.PlayerWeekView, error) {
	const q = `SELECT ` + playerWeekViewColumns + `
		FROM player_week_views
		WHERE season_id = $1 AND week = $2 AND player_id = $3 AND scoring_format = $4`
	v, err := scanPlayerWeekView(r.db.QueryRowContext(ctx, q, k.SeasonID, k.Week, k.PlayerID, string(k.ScoringFormat)))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, playerweekview.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("postgres playerweekview get: %w", err)
	}
	return v, nil
}

// List implements playerweekview.Reader. Draft-day callers pass
// (SeasonID, Week=0, ScoringFormat, MaxRankECR); trend callers pass
// (PlayerID, ScoringFormat). Position filtering joins against players
// (per the aggregate-silo convention — the field lives on Player).
func (r *PlayerWeekViewRepository) List(ctx context.Context, filter playerweekview.Filter) ([]*playerweekview.PlayerWeekView, error) {
	var (
		wheres []string
		args   []any
		joins  string
	)

	prefixed := func(col string) string { return "pwv." + col }

	if filter.SeasonID != 0 {
		args = append(args, filter.SeasonID)
		wheres = append(wheres, fmt.Sprintf("pwv.season_id = $%d", len(args)))
	}
	if filter.Week != 0 {
		args = append(args, filter.Week)
		wheres = append(wheres, fmt.Sprintf("pwv.week = $%d", len(args)))
	}
	if filter.PlayerID != ([16]byte{}) {
		args = append(args, filter.PlayerID)
		wheres = append(wheres, fmt.Sprintf("pwv.player_id = $%d", len(args)))
	}
	if filter.ScoringFormat != "" {
		args = append(args, string(filter.ScoringFormat))
		wheres = append(wheres, fmt.Sprintf("pwv.scoring_format = $%d", len(args)))
	}
	if filter.Position != "" {
		joins = ` JOIN players p ON p.id = pwv.player_id`
		args = append(args, filter.Position)
		wheres = append(wheres, fmt.Sprintf("p.position = $%d", len(args)))
	}
	if filter.MaxRankECR > 0 {
		args = append(args, filter.MaxRankECR)
		wheres = append(wheres, fmt.Sprintf("pwv.rank_ecr <= $%d", len(args)))
	}

	// SELECT list needs the pwv. prefix once the players JOIN is in play.
	cols := playerWeekViewColumns
	if joins != "" {
		var parts []string
		for raw := range strings.SplitSeq(playerWeekViewColumns, ",") {
			parts = append(parts, prefixed(strings.TrimSpace(raw)))
		}
		cols = strings.Join(parts, ", ")
	}

	q := `SELECT ` + cols + ` FROM player_week_views pwv` + joins
	if len(wheres) > 0 {
		q += ` WHERE ` + strings.Join(wheres, " AND ")
	}
	q += ` ORDER BY pwv.rank_ecr, pwv.player_id`

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("postgres playerweekview list: %w", err)
	}
	defer rows.Close()

	var out []*playerweekview.PlayerWeekView
	for rows.Next() {
		v, err := scanPlayerWeekView(rows)
		if err != nil {
			return nil, fmt.Errorf("postgres playerweekview scan: %w", err)
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// Save implements playerweekview.Writer.
func (r *PlayerWeekViewRepository) Save(ctx context.Context, v *playerweekview.PlayerWeekView) error {
	return r.saveOne(ctx, r.db, v)
}

// SaveBatch implements playerweekview.Writer. Full-week ingest from
// FantasyPros lands here — one transaction, many upserts.
func (r *PlayerWeekViewRepository) SaveBatch(ctx context.Context, vs []*playerweekview.PlayerWeekView) error {
	if len(vs) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("postgres playerweekview batch begin: %w", err)
	}
	defer tx.Rollback()

	for _, v := range vs {
		if err := r.saveOne(ctx, tx, v); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("postgres playerweekview batch commit: %w", err)
	}
	return nil
}

func (r *PlayerWeekViewRepository) saveOne(ctx context.Context, ex execer, v *playerweekview.PlayerWeekView) error {
	const q = `
		INSERT INTO player_week_views (
			season_id, week, player_id, scoring_format,
			rank_ecr, rank_min, rank_max, rank_stddev, position_rank, numeric_tier,
			adp, adp_stddev,
			projected_points,
			narrative_tier, commentary, verdict_tag, is_breakout,
			ownership_pct,
			team_ol_grade, team_defense_grade, team_fantasy_env_grade,
			last_synced_at
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7, $8, $9, $10,
			$11, $12,
			$13,
			$14, $15, $16, $17,
			$18,
			$19, $20, $21,
			now()
		)
		ON CONFLICT (season_id, week, player_id, scoring_format) DO UPDATE SET
			rank_ecr               = EXCLUDED.rank_ecr,
			rank_min               = EXCLUDED.rank_min,
			rank_max               = EXCLUDED.rank_max,
			rank_stddev            = EXCLUDED.rank_stddev,
			position_rank          = EXCLUDED.position_rank,
			numeric_tier           = EXCLUDED.numeric_tier,
			adp                    = EXCLUDED.adp,
			adp_stddev             = EXCLUDED.adp_stddev,
			projected_points       = EXCLUDED.projected_points,
			narrative_tier         = EXCLUDED.narrative_tier,
			commentary             = EXCLUDED.commentary,
			verdict_tag            = EXCLUDED.verdict_tag,
			is_breakout            = EXCLUDED.is_breakout,
			ownership_pct          = EXCLUDED.ownership_pct,
			team_ol_grade          = EXCLUDED.team_ol_grade,
			team_defense_grade     = EXCLUDED.team_defense_grade,
			team_fantasy_env_grade = EXCLUDED.team_fantasy_env_grade,
			last_synced_at         = now()`
	if _, err := ex.ExecContext(ctx, q,
		v.SeasonID, v.Week, v.PlayerID, string(v.ScoringFormat),
		v.RankECR, v.RankMin, v.RankMax, v.RankStdDev, v.PositionRank, v.NumericTier,
		v.ADP, v.ADPStdDev,
		v.ProjectedPoints,
		string(v.NarrativeTier), v.Commentary, v.VerdictTag, v.IsBreakout,
		v.OwnershipPct,
		string(v.TeamOLGrade), string(v.TeamDefenseGrade), string(v.TeamFantasyEnvGrade),
	); err != nil {
		return fmt.Errorf("postgres playerweekview save %d/%d/%s/%s: %w",
			v.SeasonID, v.Week, v.PlayerID, v.ScoringFormat, err)
	}
	return nil
}
