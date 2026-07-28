package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jessemolina/pigskin/internal/domain/season"
)

// SeasonRepository satisfies season.ReadWriter.
type SeasonRepository struct {
	db  *sql.DB
	log *slog.Logger
}

// NewSeasonRepository constructs a postgres-backed Season repository.
func NewSeasonRepository(db *sql.DB, log *slog.Logger) *SeasonRepository {
	return &SeasonRepository{db: db, log: log}
}

const seasonColumns = `id, yahoo_game_key, is_current, regular_weeks, playoff_start, updated_at`

func scanSeason(rs interface {
	Scan(dest ...any) error
}) (*season.Season, error) {
	var s season.Season
	if err := rs.Scan(&s.ID, &s.YahooGameKey, &s.IsCurrent, &s.RegularWeeks, &s.PlayoffStart, &s.UpdatedAt); err != nil {
		return nil, err
	}
	return &s, nil
}

// Get implements season.Reader.
func (r *SeasonRepository) Get(ctx context.Context, id int) (*season.Season, error) {
	const q = `SELECT ` + seasonColumns + ` FROM seasons WHERE id = $1`
	s, err := scanSeason(r.db.QueryRowContext(ctx, q, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, season.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("postgres season get: %w", err)
	}
	return s, nil
}

// GetCurrent implements season.Reader.
func (r *SeasonRepository) GetCurrent(ctx context.Context) (*season.Season, error) {
	const q = `SELECT ` + seasonColumns + ` FROM seasons WHERE is_current = TRUE`
	s, err := scanSeason(r.db.QueryRowContext(ctx, q))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, season.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("postgres season get current: %w", err)
	}
	return s, nil
}

// List implements season.Reader.
func (r *SeasonRepository) List(ctx context.Context) ([]*season.Season, error) {
	const q = `SELECT ` + seasonColumns + ` FROM seasons ORDER BY id DESC`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("postgres season list: %w", err)
	}
	defer rows.Close()

	var out []*season.Season
	for rows.Next() {
		s, err := scanSeason(rows)
		if err != nil {
			return nil, fmt.Errorf("postgres season scan: %w", err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// Save implements season.Writer.
func (r *SeasonRepository) Save(ctx context.Context, s *season.Season) error {
	const q = `
		INSERT INTO seasons (id, yahoo_game_key, is_current, regular_weeks, playoff_start, updated_at)
		VALUES ($1, $2, $3, $4, $5, now())
		ON CONFLICT (id) DO UPDATE SET
			yahoo_game_key = EXCLUDED.yahoo_game_key,
			is_current     = EXCLUDED.is_current,
			regular_weeks  = EXCLUDED.regular_weeks,
			playoff_start  = EXCLUDED.playoff_start,
			updated_at     = now()`
	if _, err := r.db.ExecContext(ctx, q, s.ID, s.YahooGameKey, s.IsCurrent, s.RegularWeeks, s.PlayoffStart); err != nil {
		return fmt.Errorf("postgres season save: %w", err)
	}
	return nil
}
