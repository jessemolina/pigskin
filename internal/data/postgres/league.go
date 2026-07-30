package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jessemolina/pigskin/internal/domain/league"
)

// LeagueRepository satisfies league.ReadWriter. Persists the aggregate
// across two tables (leagues + teams) inside a transaction on Save.
type LeagueRepository struct {
	db  *sql.DB
	log *slog.Logger
}

// NewLeagueRepository constructs a postgres-backed League repository.
func NewLeagueRepository(db *sql.DB, log *slog.Logger) *LeagueRepository {
	return &LeagueRepository{db: db, log: log}
}

// settingsBlob is the JSONB shape used to store LeagueSettings inline on
// the leagues row. Kept private — external callers use domain types.
// Version is inlined for forward compatibility; the loader ignores
// unknown versions rather than failing hard so a rolling schema change
// can be staged.
type settingsBlob struct {
	Version         int                    `json:"version"`
	Scoring         league.ScoringSettings `json:"scoring"`
	RosterPositions map[string]int         `json:"roster_positions,omitempty"`
}

const settingsBlobVersion = 1

func encodeSettings(s league.LeagueSettings) ([]byte, error) {
	b := settingsBlob{
		Version:         settingsBlobVersion,
		Scoring:         s.Scoring,
		RosterPositions: s.Roster.Positions,
	}
	return json.Marshal(b)
}

func decodeSettings(raw []byte) (league.LeagueSettings, error) {
	if len(raw) == 0 {
		return league.LeagueSettings{}, nil
	}
	var b settingsBlob
	if err := json.Unmarshal(raw, &b); err != nil {
		return league.LeagueSettings{}, err
	}
	return league.LeagueSettings{
		Scoring: b.Scoring,
		Roster:  league.RosterConfig{Positions: b.RosterPositions},
	}, nil
}

// Get implements league.Reader. Loads the League row + its Teams in two
// queries; combines into a single aggregate.
func (r *LeagueRepository) Get(ctx context.Context, id uuid.UUID) (*league.League, error) {
	const q = `
		SELECT id, season_id, name, num_teams, current_week, draft_status, settings, last_synced_at
		FROM leagues WHERE id = $1`
	row := r.db.QueryRowContext(ctx, q, id)

	var (
		lg          league.League
		settingsRaw []byte
		ds          string
	)
	if err := row.Scan(&lg.ID, &lg.SeasonID, &lg.Name, &lg.NumTeams, &lg.CurrentWeek, &ds, &settingsRaw, &lg.LastSyncedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, league.ErrNotFound
		}
		return nil, fmt.Errorf("postgres league get: %w", err)
	}
	lg.DraftStatus = league.DraftStatus(ds)

	settings, err := decodeSettings(settingsRaw)
	if err != nil {
		return nil, fmt.Errorf("postgres league decode settings: %w", err)
	}
	lg.Settings = settings

	teams, err := r.loadTeams(ctx, r.db, id)
	if err != nil {
		return nil, err
	}
	lg.Teams = teams
	return &lg, nil
}

// List implements league.Reader.
func (r *LeagueRepository) List(ctx context.Context, seasonID int) ([]*league.League, error) {
	const q = `
		SELECT id, season_id, name, num_teams, current_week, draft_status, settings, last_synced_at
		FROM leagues WHERE season_id = $1 ORDER BY id`
	rows, err := r.db.QueryContext(ctx, q, seasonID)
	if err != nil {
		return nil, fmt.Errorf("postgres league list: %w", err)
	}
	defer rows.Close()

	var out []*league.League
	for rows.Next() {
		var (
			lg          league.League
			settingsRaw []byte
			ds          string
		)
		if err := rows.Scan(&lg.ID, &lg.SeasonID, &lg.Name, &lg.NumTeams, &lg.CurrentWeek, &ds, &settingsRaw, &lg.LastSyncedAt); err != nil {
			return nil, fmt.Errorf("postgres league scan: %w", err)
		}
		lg.DraftStatus = league.DraftStatus(ds)
		s, err := decodeSettings(settingsRaw)
		if err != nil {
			return nil, fmt.Errorf("postgres league decode settings: %w", err)
		}
		lg.Settings = s
		out = append(out, &lg)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Load Teams for each league. Fine for v0.1.0 volumes (one league,
	// ~10 teams); revisit with a single JOIN if this grows.
	for _, lg := range out {
		teams, err := r.loadTeams(ctx, r.db, lg.ID)
		if err != nil {
			return nil, err
		}
		lg.Teams = teams
	}
	return out, nil
}

// Save implements league.Writer. Transactionally upserts the League row,
// replaces its Teams (delete + insert), and updates LeagueSettings JSONB.
func (r *LeagueRepository) Save(ctx context.Context, lg *league.League) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("postgres league begin tx: %w", err)
	}
	defer tx.Rollback()

	if err := r.saveInTx(ctx, tx, lg); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("postgres league commit: %w", err)
	}
	return nil
}

// SaveBatch implements league.Writer. Persists a slice of Leagues in a
// single transaction — the whole-source sync pattern per ADR-013.
// Empty slice is a no-op.
func (r *LeagueRepository) SaveBatch(ctx context.Context, lgs []*league.League) error {
	if len(lgs) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("postgres league batch begin: %w", err)
	}
	defer tx.Rollback()

	for _, lg := range lgs {
		if err := r.saveInTx(ctx, tx, lg); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("postgres league batch commit: %w", err)
	}
	return nil
}

// saveInTx is the League-aggregate write body reused by Save and
// SaveBatch. Caller owns tx lifecycle.
func (r *LeagueRepository) saveInTx(ctx context.Context, tx *sql.Tx, lg *league.League) error {
	settingsRaw, err := encodeSettings(lg.Settings)
	if err != nil {
		return fmt.Errorf("postgres league encode settings: %w", err)
	}

	const upsertLeague = `
		INSERT INTO leagues (id, season_id, name, num_teams, current_week, draft_status, settings, last_synced_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, now())
		ON CONFLICT (id) DO UPDATE SET
			season_id      = EXCLUDED.season_id,
			name           = EXCLUDED.name,
			num_teams      = EXCLUDED.num_teams,
			current_week   = EXCLUDED.current_week,
			draft_status   = EXCLUDED.draft_status,
			settings       = EXCLUDED.settings,
			last_synced_at = now()`
	if _, err := tx.ExecContext(ctx, upsertLeague,
		lg.ID, lg.SeasonID, lg.Name, lg.NumTeams, lg.CurrentWeek, string(lg.DraftStatus), settingsRaw,
	); err != nil {
		return fmt.Errorf("postgres league upsert: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM teams WHERE league_id = $1`, lg.ID); err != nil {
		return fmt.Errorf("postgres league clear teams: %w", err)
	}

	const insertTeam = `
		INSERT INTO teams (id, league_id, name, manager_name, wins, losses, points_for, points_against, playoff_seed, draft_position)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	for _, t := range lg.Teams {
		var seed, dp any
		if t.PlayoffSeed > 0 {
			seed = t.PlayoffSeed
		}
		if t.DraftPosition > 0 {
			dp = t.DraftPosition
		}
		if _, err := tx.ExecContext(ctx, insertTeam,
			t.ID, lg.ID, t.Name, t.ManagerName, t.Wins, t.Losses, t.PointsFor, t.PointsAgainst, seed, dp,
		); err != nil {
			return fmt.Errorf("postgres league insert team %s: %w", t.ID, err)
		}
	}
	return nil
}

func (r *LeagueRepository) loadTeams(ctx context.Context, q interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}, leagueID uuid.UUID) ([]league.Team, error) {
	const query = `
		SELECT id, name, manager_name, wins, losses, points_for, points_against,
		       COALESCE(playoff_seed, 0), COALESCE(draft_position, 0)
		FROM teams WHERE league_id = $1 ORDER BY id`
	rows, err := q.QueryContext(ctx, query, leagueID)
	if err != nil {
		return nil, fmt.Errorf("postgres league load teams: %w", err)
	}
	defer rows.Close()

	var out []league.Team
	for rows.Next() {
		var t league.Team
		if err := rows.Scan(&t.ID, &t.Name, &t.ManagerName, &t.Wins, &t.Losses, &t.PointsFor, &t.PointsAgainst, &t.PlayoffSeed, &t.DraftPosition); err != nil {
			return nil, fmt.Errorf("postgres league scan team: %w", err)
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
