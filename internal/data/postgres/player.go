package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"github.com/jessemolina/pigskin/internal/domain/player"
)

// PlayerRepository satisfies player.ReadWriter.
type PlayerRepository struct {
	db  *sql.DB
	log *slog.Logger
}

// NewPlayerRepository constructs a postgres-backed Player repository.
func NewPlayerRepository(db *sql.DB, log *slog.Logger) *PlayerRepository {
	return &PlayerRepository{db: db, log: log}
}

const playerColumns = `id, full_name, first_name, last_name, position, nfl_team, injury_status, bye_week, active, last_synced_at`

func scanPlayer(rs interface {
	Scan(dest ...any) error
}) (*player.Player, error) {
	var (
		p       player.Player
		byeWeek sql.NullInt64
	)
	if err := rs.Scan(&p.ID, &p.FullName, &p.FirstName, &p.LastName, &p.Position, &p.NFLTeam, &p.InjuryStatus, &byeWeek, &p.Active, &p.LastSyncedAt); err != nil {
		return nil, err
	}
	if byeWeek.Valid {
		p.ByeWeek = int(byeWeek.Int64)
	}
	return &p, nil
}

// Get implements player.Reader.
func (r *PlayerRepository) Get(ctx context.Context, id uuid.UUID) (*player.Player, error) {
	const q = `SELECT ` + playerColumns + ` FROM players WHERE id = $1`
	p, err := scanPlayer(r.db.QueryRowContext(ctx, q, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, player.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("postgres player get: %w", err)
	}
	return p, nil
}

// List implements player.Reader. Postgres reads players cross-league.
func (r *PlayerRepository) List(ctx context.Context, filter player.Filter) ([]*player.Player, error) {
	var (
		wheres []string
		args   []any
	)
	if filter.Position != "" {
		args = append(args, filter.Position)
		wheres = append(wheres, fmt.Sprintf("position = $%d", len(args)))
	}
	if filter.InjuryStatus != "" {
		args = append(args, filter.InjuryStatus)
		wheres = append(wheres, fmt.Sprintf("injury_status = $%d", len(args)))
	}
	if filter.NFLTeam != "" {
		args = append(args, filter.NFLTeam)
		wheres = append(wheres, fmt.Sprintf("nfl_team = $%d", len(args)))
	}

	q := `SELECT ` + playerColumns + ` FROM players`
	if len(wheres) > 0 {
		q += ` WHERE ` + strings.Join(wheres, " AND ")
	}
	q += ` ORDER BY id`

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("postgres player list: %w", err)
	}
	defer rows.Close()

	var out []*player.Player
	for rows.Next() {
		p, err := scanPlayer(rows)
		if err != nil {
			return nil, fmt.Errorf("postgres player scan: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Save implements player.Writer.
func (r *PlayerRepository) Save(ctx context.Context, p *player.Player) error {
	return r.saveOne(ctx, r.db, p)
}

// SaveBatch implements player.Writer.
func (r *PlayerRepository) SaveBatch(ctx context.Context, ps []*player.Player) error {
	if len(ps) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("postgres player batch begin: %w", err)
	}
	defer tx.Rollback()

	for _, p := range ps {
		if err := r.saveOne(ctx, tx, p); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("postgres player batch commit: %w", err)
	}
	return nil
}

// execer is satisfied by both *sql.DB and *sql.Tx.
type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func (r *PlayerRepository) saveOne(ctx context.Context, ex execer, p *player.Player) error {
	const q = `
		INSERT INTO players (id, full_name, first_name, last_name, position, nfl_team, injury_status, bye_week, active, last_synced_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now())
		ON CONFLICT (id) DO UPDATE SET
			full_name      = EXCLUDED.full_name,
			first_name     = EXCLUDED.first_name,
			last_name      = EXCLUDED.last_name,
			position       = EXCLUDED.position,
			nfl_team       = EXCLUDED.nfl_team,
			injury_status  = EXCLUDED.injury_status,
			bye_week       = EXCLUDED.bye_week,
			active         = EXCLUDED.active,
			last_synced_at = now()`
	var byeWeek any
	if p.ByeWeek > 0 {
		byeWeek = p.ByeWeek
	}
	if _, err := ex.ExecContext(ctx, q, p.ID, p.FullName, p.FirstName, p.LastName, p.Position, p.NFLTeam, p.InjuryStatus, byeWeek, p.Active); err != nil {
		return fmt.Errorf("postgres player save %s: %w", p.ID, err)
	}
	return nil
}
