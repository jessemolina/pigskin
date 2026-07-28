package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"github.com/jessemolina/pigskin/internal/domain/playerlisting"
)

// PlayerListingRepository satisfies playerlisting.ReadWriter.
type PlayerListingRepository struct {
	db  *sql.DB
	log *slog.Logger
}

// NewPlayerListingRepository constructs a postgres-backed PlayerListing repo.
func NewPlayerListingRepository(db *sql.DB, log *slog.Logger) *PlayerListingRepository {
	return &PlayerListingRepository{db: db, log: log}
}

const playerListingColumns = `
	league_id, player_id, ranking, position_rank, adp,
	projected_season_points, ownership_pct, availability,
	on_team_id, last_synced_at`

func scanPlayerListing(rs interface {
	Scan(dest ...any) error
}) (*playerlisting.PlayerListing, error) {
	var (
		pl           playerlisting.PlayerListing
		availability string
		onTeam       uuid.NullUUID
	)
	if err := rs.Scan(
		&pl.LeagueID, &pl.PlayerID, &pl.Ranking, &pl.PositionRank, &pl.ADP,
		&pl.ProjectedSeasonPoints, &pl.OwnershipPct, &availability,
		&onTeam, &pl.LastSyncedAt,
	); err != nil {
		return nil, err
	}
	pl.Availability = playerlisting.Availability(availability)
	if onTeam.Valid {
		pl.OnTeamID = onTeam.UUID
	}
	return &pl, nil
}

// List implements playerlisting.Reader. Filter.LeagueID is effectively
// required — an empty (uuid.Nil) LeagueID returns listings across all
// leagues, which is rarely useful; callers should always scope.
func (r *PlayerListingRepository) List(ctx context.Context, filter playerlisting.Filter) ([]*playerlisting.PlayerListing, error) {
	var (
		wheres []string
		args   []any
	)
	if filter.LeagueID != uuid.Nil {
		args = append(args, filter.LeagueID)
		wheres = append(wheres, fmt.Sprintf("pl.league_id = $%d", len(args)))
	}
	if filter.Availability != "" {
		args = append(args, string(filter.Availability))
		wheres = append(wheres, fmt.Sprintf("pl.availability = $%d", len(args)))
	}
	if filter.Position != "" {
		args = append(args, filter.Position)
		wheres = append(wheres, fmt.Sprintf("p.position = $%d", len(args)))
	}
	if filter.MaxRank > 0 {
		args = append(args, filter.MaxRank)
		wheres = append(wheres, fmt.Sprintf("pl.ranking <= $%d", len(args)))
	}

	q := `SELECT ` + playerListingColumns + `
		FROM player_listings pl
		JOIN players p ON p.id = pl.player_id`
	if len(wheres) > 0 {
		q += ` WHERE ` + strings.Join(wheres, " AND ")
	}
	q += ` ORDER BY pl.adp NULLS LAST, pl.ranking`

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("postgres playerlisting list: %w", err)
	}
	defer rows.Close()

	var out []*playerlisting.PlayerListing
	for rows.Next() {
		pl, err := scanPlayerListing(rows)
		if err != nil {
			return nil, fmt.Errorf("postgres playerlisting scan: %w", err)
		}
		out = append(out, pl)
	}
	return out, rows.Err()
}

// Save implements playerlisting.Writer.
func (r *PlayerListingRepository) Save(ctx context.Context, pl *playerlisting.PlayerListing) error {
	return r.saveOne(ctx, r.db, pl)
}

// SaveBatch implements playerlisting.Writer.
func (r *PlayerListingRepository) SaveBatch(ctx context.Context, pls []*playerlisting.PlayerListing) error {
	if len(pls) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("postgres playerlisting batch begin: %w", err)
	}
	defer tx.Rollback()

	for _, pl := range pls {
		if err := r.saveOne(ctx, tx, pl); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("postgres playerlisting batch commit: %w", err)
	}
	return nil
}

func (r *PlayerListingRepository) saveOne(ctx context.Context, ex execer, pl *playerlisting.PlayerListing) error {
	const q = `
		INSERT INTO player_listings (
			league_id, player_id, ranking, position_rank, adp,
			projected_season_points, ownership_pct, availability,
			on_team_id, last_synced_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now())
		ON CONFLICT (league_id, player_id) DO UPDATE SET
			ranking                 = EXCLUDED.ranking,
			position_rank           = EXCLUDED.position_rank,
			adp                     = EXCLUDED.adp,
			projected_season_points = EXCLUDED.projected_season_points,
			ownership_pct           = EXCLUDED.ownership_pct,
			availability            = EXCLUDED.availability,
			on_team_id              = EXCLUDED.on_team_id,
			last_synced_at          = now()`
	var onTeam any
	if pl.OnTeamID != uuid.Nil {
		onTeam = pl.OnTeamID
	}
	if _, err := ex.ExecContext(ctx, q,
		pl.LeagueID, pl.PlayerID, pl.Ranking, pl.PositionRank, pl.ADP,
		pl.ProjectedSeasonPoints, pl.OwnershipPct, string(pl.Availability), onTeam,
	); err != nil {
		return fmt.Errorf("postgres playerlisting save %s/%s: %w", pl.LeagueID, pl.PlayerID, err)
	}
	return nil
}
