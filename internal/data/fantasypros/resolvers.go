package fantasypros

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
)

// Source label constants — canonical values used in the
// player_source_ids.source column. Keep in one place so adapters don't
// disagree on spelling.
const (
	SourceFantasyPros = "fantasypros"
	SourceYahoo       = "yahoo"
	SourceCBS         = "cbs"
	SourceSportsdata  = "sportsdata"
)

// Resolver owns the interaction with the `player_source_ids` alias
// table. Adapter methods pass the resolver to translate helpers so the
// canonical UUID for a wire row can be looked up (or minted) in one
// call.
//
// Resolver holds a *sql.DB rather than a store package's Writer because
// alias-table access is an adapter-private concern (per ADR-007 and
// docs/design/ontology.md §"Cross-context data flow" — the alias tables
// are data-layer state, not part of the domain interface).
type Resolver struct {
	db  *sql.DB
	log *slog.Logger
}

// NewResolver constructs a Resolver bound to the shared postgres handle.
func NewResolver(db *sql.DB, log *slog.Logger) *Resolver {
	return &Resolver{db: db, log: log}
}

// ResolvePlayerID returns the canonical pigskin UUID for the given
// (source, sourceID). If no alias row exists, ResolvePlayerID mints a
// fresh UUID, inserts a minimal `players` row (empty-string fields so
// the NOT NULL constraints hold; biz's Save later overwrites via
// upsert), and binds the alias — all in a single transaction so a
// concurrent caller cannot race between the check and the insert.
func (r *Resolver) ResolvePlayerID(ctx context.Context, source, sourceID string) (uuid.UUID, error) {
	if source == "" || sourceID == "" {
		return uuid.Nil, fmt.Errorf("fantasypros resolver: source and sourceID required")
	}

	// Fast path — alias exists.
	var id uuid.UUID
	err := r.db.QueryRowContext(ctx,
		`SELECT player_id FROM player_source_ids WHERE source = $1 AND source_id = $2`,
		source, sourceID,
	).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, fmt.Errorf("fantasypros resolver: alias lookup: %w", err)
	}

	// Slow path — mint a canonical UUID, insert minimal player + alias.
	newID := uuid.New()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return uuid.Nil, fmt.Errorf("fantasypros resolver: begin tx: %w", err)
	}
	defer tx.Rollback()

	// Racing insert: another goroutine may have created the alias
	// between our SELECT and this INSERT. Handle via ON CONFLICT and
	// re-read to get the winning canonical UUID.
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO players (id, full_name, first_name, last_name, position, nfl_team)
		 VALUES ($1, '', '', '', '', '')
		 ON CONFLICT (id) DO NOTHING`,
		newID,
	); err != nil {
		return uuid.Nil, fmt.Errorf("fantasypros resolver: insert placeholder player: %w", err)
	}

	res, err := tx.ExecContext(ctx,
		`INSERT INTO player_source_ids (source, source_id, player_id)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (source, source_id) DO NOTHING`,
		source, sourceID, newID,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("fantasypros resolver: insert alias: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		// The alias already exists (concurrent create). Re-read.
		if err := tx.QueryRowContext(ctx,
			`SELECT player_id FROM player_source_ids WHERE source = $1 AND source_id = $2`,
			source, sourceID,
		).Scan(&newID); err != nil {
			return uuid.Nil, fmt.Errorf("fantasypros resolver: re-read alias: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return uuid.Nil, fmt.Errorf("fantasypros resolver: commit: %w", err)
	}
	return newID, nil
}

// BindAlias registers an additional (source, sourceID) → playerID row.
// Idempotent via the alias table's PRIMARY KEY. Used to bootstrap
// Yahoo/CBS/SportRadar aliases from a FantasyPros consensus-rankings
// row (ADR-012 §4 D4) once the canonical UUID is known.
//
// If (source, sourceID) already points at a different canonical UUID,
// BindAlias leaves the existing row alone and returns nil — reconciling
// mismatched claims is out of scope for v0.1.0 (see ontology §Accepted
// simplifications, item 4).
func (r *Resolver) BindAlias(ctx context.Context, playerID uuid.UUID, source, sourceID string) error {
	if source == "" || sourceID == "" {
		return nil
	}
	if _, err := r.db.ExecContext(ctx,
		`INSERT INTO player_source_ids (source, source_id, player_id)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (source, source_id) DO NOTHING`,
		source, sourceID, playerID,
	); err != nil {
		return fmt.Errorf("fantasypros resolver: bind alias %s/%s: %w", source, sourceID, err)
	}
	return nil
}
