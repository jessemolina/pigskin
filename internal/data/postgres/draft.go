package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jessemolina/pigskin/internal/domain/draft"
)

// DraftRepository satisfies draft.ReadWriter. Persists the aggregate
// across two tables (drafts + draft_picks) inside a transaction on Save.
type DraftRepository struct {
	db  *sql.DB
	log *slog.Logger
}

// NewDraftRepository constructs a postgres-backed Draft repository.
func NewDraftRepository(db *sql.DB, log *slog.Logger) *DraftRepository {
	return &DraftRepository{db: db, log: log}
}

// Get implements draft.Reader.
func (r *DraftRepository) Get(ctx context.Context, id uuid.UUID) (*draft.Draft, error) {
	return r.getBy(ctx, `id = $1`, id)
}

// GetByLeagueID implements draft.Reader.
func (r *DraftRepository) GetByLeagueID(ctx context.Context, leagueID uuid.UUID) (*draft.Draft, error) {
	return r.getBy(ctx, `league_id = $1`, leagueID)
}

func (r *DraftRepository) getBy(ctx context.Context, whereClause string, arg any) (*draft.Draft, error) {
	const cols = `id, league_id, status, draft_type, started_at, completed_at`
	q := `SELECT ` + cols + ` FROM drafts WHERE ` + whereClause

	var (
		d           draft.Draft
		status, dt  string
		startedAt   sql.NullTime
		completedAt sql.NullTime
	)
	if err := r.db.QueryRowContext(ctx, q, arg).Scan(&d.ID, &d.LeagueID, &status, &dt, &startedAt, &completedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, draft.ErrNotFound
		}
		return nil, fmt.Errorf("postgres draft get: %w", err)
	}
	d.Status = draft.Status(status)
	d.Type = draft.Type(dt)
	if startedAt.Valid {
		d.StartedAt = startedAt.Time
	}
	if completedAt.Valid {
		d.CompletedAt = completedAt.Time
	}

	picks, err := r.loadPicks(ctx, r.db, d.ID)
	if err != nil {
		return nil, err
	}
	d.Picks = picks
	return &d, nil
}

// Save implements draft.Writer. Transactionally upserts the Draft row and
// replaces its Picks.
func (r *DraftRepository) Save(ctx context.Context, d *draft.Draft) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("postgres draft begin tx: %w", err)
	}
	defer tx.Rollback()

	const upsertDraft = `
		INSERT INTO drafts (id, league_id, status, draft_type, started_at, completed_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE SET
			league_id    = EXCLUDED.league_id,
			status       = EXCLUDED.status,
			draft_type   = EXCLUDED.draft_type,
			started_at   = EXCLUDED.started_at,
			completed_at = EXCLUDED.completed_at`
	var startedAt, completedAt any
	if !d.StartedAt.IsZero() {
		startedAt = d.StartedAt
	}
	if !d.CompletedAt.IsZero() {
		completedAt = d.CompletedAt
	}
	if _, err := tx.ExecContext(ctx, upsertDraft, d.ID, d.LeagueID, string(d.Status), string(d.Type), startedAt, completedAt); err != nil {
		return fmt.Errorf("postgres draft upsert: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM draft_picks WHERE draft_id = $1`, d.ID); err != nil {
		return fmt.Errorf("postgres draft clear picks: %w", err)
	}

	const insertPick = `
		INSERT INTO draft_picks (draft_id, pick_number, round, team_id, player_id, cost, picked_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`
	for _, p := range d.Picks {
		var pickedAt any
		if !p.PickedAt.IsZero() {
			pickedAt = p.PickedAt
		}
		if _, err := tx.ExecContext(ctx, insertPick, d.ID, p.PickNumber, p.Round, p.TeamID, p.PlayerID, p.Cost, pickedAt); err != nil {
			return fmt.Errorf("postgres draft insert pick %d: %w", p.PickNumber, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("postgres draft commit: %w", err)
	}
	return nil
}

func (r *DraftRepository) loadPicks(ctx context.Context, q interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}, draftID uuid.UUID) ([]draft.Pick, error) {
	const query = `
		SELECT pick_number, round, team_id, player_id, cost, COALESCE(picked_at, '0001-01-01'::timestamptz)
		FROM draft_picks WHERE draft_id = $1 ORDER BY pick_number`
	rows, err := q.QueryContext(ctx, query, draftID)
	if err != nil {
		return nil, fmt.Errorf("postgres draft load picks: %w", err)
	}
	defer rows.Close()

	var out []draft.Pick
	for rows.Next() {
		var p draft.Pick
		if err := rows.Scan(&p.PickNumber, &p.Round, &p.TeamID, &p.PlayerID, &p.Cost, &p.PickedAt); err != nil {
			return nil, fmt.Errorf("postgres draft scan pick: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
