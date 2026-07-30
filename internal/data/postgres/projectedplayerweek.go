package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jessemolina/pigskin/internal/domain/projectedplayerweek"
)

// ProjectedPlayerWeekRepository satisfies projectedplayerweek.ReadWriter.
type ProjectedPlayerWeekRepository struct {
	db  *sql.DB
	log *slog.Logger
}

// NewProjectedPlayerWeekRepository constructs a postgres-backed
// ProjectedPlayerWeek repository.
func NewProjectedPlayerWeekRepository(db *sql.DB, log *slog.Logger) *ProjectedPlayerWeekRepository {
	return &ProjectedPlayerWeekRepository{db: db, log: log}
}

const projectedPlayerWeekColumns = `
	season_id, week, player_id,
	pass_attempts, pass_completions, pass_yards, pass_tds, pass_ints,
	rush_attempts, rush_yards, rush_tds,
	targets, receptions, rec_yards, rec_tds,
	fumbles, two_point_conversions,
	fg_made, fg_attempts, xp_made,
	sacks, ints, fum_rec, defensive_tds, safeties,
	last_synced_at`

func scanProjectedPlayerWeek(rs interface {
	Scan(dest ...any) error
}) (*projectedplayerweek.ProjectedPlayerWeek, error) {
	var v projectedplayerweek.ProjectedPlayerWeek
	if err := rs.Scan(
		&v.SeasonID, &v.Week, &v.PlayerID,
		&v.PassAttempts, &v.PassCompletions, &v.PassYards, &v.PassTDs, &v.PassInts,
		&v.RushAttempts, &v.RushYards, &v.RushTDs,
		&v.Targets, &v.Receptions, &v.RecYards, &v.RecTDs,
		&v.Fumbles, &v.TwoPointConversions,
		&v.FGMade, &v.FGAttempts, &v.XPMade,
		&v.Sacks, &v.Ints, &v.FumRec, &v.DefensiveTDs, &v.Safeties,
		&v.LastSyncedAt,
	); err != nil {
		return nil, err
	}
	return &v, nil
}

// Get implements projectedplayerweek.Reader.
func (r *ProjectedPlayerWeekRepository) Get(ctx context.Context, k projectedplayerweek.Key) (*projectedplayerweek.ProjectedPlayerWeek, error) {
	const q = `SELECT ` + projectedPlayerWeekColumns + `
		FROM projected_player_weeks
		WHERE season_id = $1 AND week = $2 AND player_id = $3`
	v, err := scanProjectedPlayerWeek(r.db.QueryRowContext(ctx, q, k.SeasonID, k.Week, k.PlayerID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, projectedplayerweek.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("postgres projectedplayerweek get: %w", err)
	}
	return v, nil
}

// List implements projectedplayerweek.Reader.
func (r *ProjectedPlayerWeekRepository) List(ctx context.Context, filter projectedplayerweek.Filter) ([]*projectedplayerweek.ProjectedPlayerWeek, error) {
	var (
		wheres []string
		args   []any
	)

	if filter.SeasonID != 0 {
		args = append(args, filter.SeasonID)
		wheres = append(wheres, fmt.Sprintf("season_id = $%d", len(args)))
	}
	// Week=0 (preseason snapshot) is treated as "any week" here for
	// symmetry with playerweekview.List — the current draft-only workload
	// stores only Week=0 rows, so no filter is needed to select them.
	// When in-season projections land, revisit both aggregates together.
	if filter.Week != 0 {
		args = append(args, filter.Week)
		wheres = append(wheres, fmt.Sprintf("week = $%d", len(args)))
	}
	if filter.PlayerID != ([16]byte{}) {
		args = append(args, filter.PlayerID)
		wheres = append(wheres, fmt.Sprintf("player_id = $%d", len(args)))
	}

	q := `SELECT ` + projectedPlayerWeekColumns + ` FROM projected_player_weeks`
	if len(wheres) > 0 {
		q += ` WHERE ` + strings.Join(wheres, " AND ")
	}
	q += ` ORDER BY season_id, week, player_id`

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("postgres projectedplayerweek list: %w", err)
	}
	defer rows.Close()

	var out []*projectedplayerweek.ProjectedPlayerWeek
	for rows.Next() {
		v, err := scanProjectedPlayerWeek(rows)
		if err != nil {
			return nil, fmt.Errorf("postgres projectedplayerweek scan: %w", err)
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// Save implements projectedplayerweek.Writer.
func (r *ProjectedPlayerWeekRepository) Save(ctx context.Context, v *projectedplayerweek.ProjectedPlayerWeek) error {
	return r.saveOne(ctx, r.db, v)
}

// SaveBatch implements projectedplayerweek.Writer. Full-week ingest from
// FantasyPros lands here — one transaction, many upserts.
func (r *ProjectedPlayerWeekRepository) SaveBatch(ctx context.Context, vs []*projectedplayerweek.ProjectedPlayerWeek) error {
	if len(vs) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("postgres projectedplayerweek batch begin: %w", err)
	}
	defer tx.Rollback()

	for _, v := range vs {
		if err := r.saveOne(ctx, tx, v); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("postgres projectedplayerweek batch commit: %w", err)
	}
	return nil
}

func (r *ProjectedPlayerWeekRepository) saveOne(ctx context.Context, ex execer, v *projectedplayerweek.ProjectedPlayerWeek) error {
	const q = `
		INSERT INTO projected_player_weeks (
			season_id, week, player_id,
			pass_attempts, pass_completions, pass_yards, pass_tds, pass_ints,
			rush_attempts, rush_yards, rush_tds,
			targets, receptions, rec_yards, rec_tds,
			fumbles, two_point_conversions,
			fg_made, fg_attempts, xp_made,
			sacks, ints, fum_rec, defensive_tds, safeties,
			last_synced_at
		) VALUES (
			$1, $2, $3,
			$4, $5, $6, $7, $8,
			$9, $10, $11,
			$12, $13, $14, $15,
			$16, $17,
			$18, $19, $20,
			$21, $22, $23, $24, $25,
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
			fumbles               = EXCLUDED.fumbles,
			two_point_conversions = EXCLUDED.two_point_conversions,
			fg_made               = EXCLUDED.fg_made,
			fg_attempts           = EXCLUDED.fg_attempts,
			xp_made               = EXCLUDED.xp_made,
			sacks                 = EXCLUDED.sacks,
			ints                  = EXCLUDED.ints,
			fum_rec               = EXCLUDED.fum_rec,
			defensive_tds         = EXCLUDED.defensive_tds,
			safeties              = EXCLUDED.safeties,
			last_synced_at        = now()`
	if _, err := ex.ExecContext(ctx, q,
		v.SeasonID, v.Week, v.PlayerID,
		v.PassAttempts, v.PassCompletions, v.PassYards, v.PassTDs, v.PassInts,
		v.RushAttempts, v.RushYards, v.RushTDs,
		v.Targets, v.Receptions, v.RecYards, v.RecTDs,
		v.Fumbles, v.TwoPointConversions,
		v.FGMade, v.FGAttempts, v.XPMade,
		v.Sacks, v.Ints, v.FumRec, v.DefensiveTDs, v.Safeties,
	); err != nil {
		return fmt.Errorf("postgres projectedplayerweek save %d/%d/%s: %w",
			v.SeasonID, v.Week, v.PlayerID, err)
	}
	return nil
}
