package league

import (
	"context"

	"github.com/google/uuid"
)

// Reader is the canonical-store read capability for League — postgres
// implements it (and any future cache decorator will). Reads include
// Teams + LeagueSettings inline (aggregate boundary). Per ADR-013,
// source adapters do NOT implement Reader; they implement Upstream.
type Reader interface {
	Get(ctx context.Context, id uuid.UUID) (*League, error)
	List(ctx context.Context, seasonID int) ([]*League, error)
}

// Writer is the write-side capability. Only postgres implements it.
// Save persists the entire aggregate transactionally (League + Teams +
// LeagueSettings). SaveBatch persists a slice in a single transaction,
// used by SyncService for whole-source ingest passes.
type Writer interface {
	Save(ctx context.Context, l *League) error
	SaveBatch(ctx context.Context, ls []*League) error
}

// ReadWriter is the full canonical-store capability.
type ReadWriter interface {
	Reader
	Writer
}

// Upstream is the source-adapter capability for League per ADR-013 —
// List-only. Source adapters (file YAML, Yahoo API, ESPN API) return
// partial *League values with Settings populated in domain shape and
// source-native identifiers resolved via the alias table. Biz merges
// partials in SyncLeagues per ADR-007 §5; adapters never satisfy
// Reader and are never asked for a specific canonical UUID.
type Upstream interface {
	List(ctx context.Context, seasonID int) ([]*League, error)
}
