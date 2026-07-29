package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jessemolina/pigskin/internal/domain/playerweekstat"
)

// PlayerWeekStatRepository satisfies playerweekstat.ReadWriter.
type PlayerWeekStatRepository struct {
	db  *sql.DB
	log *slog.Logger
}

// NewPlayerWeekStatRepository constructs a postgres-backed PlayerWeekStat
// repository.
func NewPlayerWeekStatRepository(db *sql.DB, log *slog.Logger) *PlayerWeekStatRepository {
	return &PlayerWeekStatRepository{db: db, log: log}
}

const playerWeekStatColumns = `
	season_id, week, player_id,
	pass_attempts, pass_completions, pass_yards, pass_tds, pass_ints,
	rush_attempts, rush_yards, rush_tds,
	targets, receptions, rec_yards, rec_tds,
	fumbles_lost, two_point_conversions,
	fg_made, fg_attempts, xp_made, fg_made_0_39, fg_made_40_49, fg_made_50_plus,
	sacks, ints, fum_rec, defensive_tds, safeties, points_allowed, yards_allowed,
	last_synced_at`

func scanPlayerWeekStat(rs interface {
	Scan(dest ...any) error
}) (*playerweekstat.PlayerWeekStat, error) {
	var s playerweekstat.PlayerWeekStat
	if err := rs.Scan(
		&s.SeasonID, &s.Week, &s.PlayerID,
		&s.PassAttempts, &s.PassCompletions, &s.PassYards, &s.PassTDs, &s.PassInts,
		&s.RushAttempts, &s.RushYards, &s.RushTDs,
		&s.Targets, &s.Receptions, &s.RecYards, &s.RecTDs,
		&s.FumblesLost, &s.TwoPointConversions,
		&s.FGMade, &s.FGAttempts, &s.XPMade, &s.FGMade0to39, &s.FGMade40to49, &s.FGMade50Plus,
		&s.Sacks, &s.Ints, &s.FumRec, &s.DefensiveTDs, &s.Safeties, &s.PointsAllowed, &s.YardsAllowed,
		&s.LastSyncedAt,
	); err != nil {
		return nil, err
	}
	return &s, nil
}

// Get implements playerweekstat.Reader.
func (r *PlayerWeekStatRepository) Get(ctx context.Context, k playerweekstat.Key) (*playerweekstat.PlayerWeekStat, error) {
	const q = `SELECT ` + playerWeekStatColumns + `
		FROM player_week_stats
		WHERE season_id = $1 AND week = $2 AND player_id = $3`
	s, err := scanPlayerWeekStat(r.db.QueryRowContext(ctx, q, k.SeasonID, k.Week, k.PlayerID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, playerweekstat.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("postgres playerweekstat get: %w", err)
	}
	return s, nil
}

// List implements playerweekstat.Reader.
func (r *PlayerWeekStatRepository) List(ctx context.Context, filter playerweekstat.Filter) ([]*playerweekstat.PlayerWeekStat, error) {
	var (
		wheres []string
		args   []any
	)
	if filter.SeasonID != 0 {
		args = append(args, filter.SeasonID)
		wheres = append(wheres, fmt.Sprintf("season_id = $%d", len(args)))
	}
	if filter.Week != 0 {
		args = append(args, filter.Week)
		wheres = append(wheres, fmt.Sprintf("week = $%d", len(args)))
	}
	if filter.PlayerID != ([16]byte{}) {
		args = append(args, filter.PlayerID)
		wheres = append(wheres, fmt.Sprintf("player_id = $%d", len(args)))
	}

	q := `SELECT ` + playerWeekStatColumns + ` FROM player_week_stats`
	if len(wheres) > 0 {
		q += ` WHERE ` + strings.Join(wheres, " AND ")
	}
	q += ` ORDER BY season_id, week, player_id`

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("postgres playerweekstat list: %w", err)
	}
	defer rows.Close()

	var out []*playerweekstat.PlayerWeekStat
	for rows.Next() {
		s, err := scanPlayerWeekStat(rows)
		if err != nil {
			return nil, fmt.Errorf("postgres playerweekstat scan: %w", err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// Save implements playerweekstat.Writer.
func (r *PlayerWeekStatRepository) Save(ctx context.Context, s *playerweekstat.PlayerWeekStat) error {
	return r.saveOne(ctx, r.db, s)
}

// SaveBatch implements playerweekstat.Writer. Full-week ingest from
// FantasyPros /player-points lands here (v0.2+); one transaction, many
// upserts.
func (r *PlayerWeekStatRepository) SaveBatch(ctx context.Context, ss []*playerweekstat.PlayerWeekStat) error {
	if len(ss) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("postgres playerweekstat batch begin: %w", err)
	}
	defer tx.Rollback()

	for _, s := range ss {
		if err := r.saveOne(ctx, tx, s); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("postgres playerweekstat batch commit: %w", err)
	}
	return nil
}

func (r *PlayerWeekStatRepository) saveOne(ctx context.Context, ex execer, s *playerweekstat.PlayerWeekStat) error {
	const q = `
		INSERT INTO player_week_stats (
			season_id, week, player_id,
			pass_attempts, pass_completions, pass_yards, pass_tds, pass_ints,
			rush_attempts, rush_yards, rush_tds,
			targets, receptions, rec_yards, rec_tds,
			fumbles_lost, two_point_conversions,
			fg_made, fg_attempts, xp_made, fg_made_0_39, fg_made_40_49, fg_made_50_plus,
			sacks, ints, fum_rec, defensive_tds, safeties, points_allowed, yards_allowed,
			last_synced_at
		) VALUES (
			$1, $2, $3,
			$4, $5, $6, $7, $8,
			$9, $10, $11,
			$12, $13, $14, $15,
			$16, $17,
			$18, $19, $20, $21, $22, $23,
			$24, $25, $26, $27, $28, $29, $30,
			now()
		)
		ON CONFLICT (season_id, week, player_id) DO UPDATE SET
			pass_attempts         = EXCLUDED.pass_attempts,
			pass_completions      = EXCLUDED.pass_completions,
			pass_yards            = EXCLUDED.pass_yards,
			pass_tds              = EXCLUDED.pass_tds,
			pass_ints             = EXCLUDED.pass_ints,
			rush_attempts         = EXCLUDED.rush_attempts,
			rush_yards            = EXCLUDED.rush_yards,
			rush_tds              = EXCLUDED.rush_tds,
			targets               = EXCLUDED.targets,
			receptions            = EXCLUDED.receptions,
			rec_yards             = EXCLUDED.rec_yards,
			rec_tds               = EXCLUDED.rec_tds,
			fumbles_lost          = EXCLUDED.fumbles_lost,
			two_point_conversions = EXCLUDED.two_point_conversions,
			fg_made               = EXCLUDED.fg_made,
			fg_attempts           = EXCLUDED.fg_attempts,
			xp_made               = EXCLUDED.xp_made,
			fg_made_0_39          = EXCLUDED.fg_made_0_39,
			fg_made_40_49         = EXCLUDED.fg_made_40_49,
			fg_made_50_plus       = EXCLUDED.fg_made_50_plus,
			sacks                 = EXCLUDED.sacks,
			ints                  = EXCLUDED.ints,
			fum_rec               = EXCLUDED.fum_rec,
			defensive_tds         = EXCLUDED.defensive_tds,
			safeties              = EXCLUDED.safeties,
			points_allowed        = EXCLUDED.points_allowed,
			yards_allowed         = EXCLUDED.yards_allowed,
			last_synced_at        = now()`
	if _, err := ex.ExecContext(ctx, q,
		s.SeasonID, s.Week, s.PlayerID,
		s.PassAttempts, s.PassCompletions, s.PassYards, s.PassTDs, s.PassInts,
		s.RushAttempts, s.RushYards, s.RushTDs,
		s.Targets, s.Receptions, s.RecYards, s.RecTDs,
		s.FumblesLost, s.TwoPointConversions,
		s.FGMade, s.FGAttempts, s.XPMade, s.FGMade0to39, s.FGMade40to49, s.FGMade50Plus,
		s.Sacks, s.Ints, s.FumRec, s.DefensiveTDs, s.Safeties, s.PointsAllowed, s.YardsAllowed,
	); err != nil {
		return fmt.Errorf("postgres playerweekstat save %d/%d/%s: %w",
			s.SeasonID, s.Week, s.PlayerID, err)
	}
	return nil
}
