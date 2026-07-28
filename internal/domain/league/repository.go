package league

import (
	"context"

	"github.com/google/uuid"
)

// Reader is the read-side capability for League. Source adapters and
// postgres both implement it. Reads include Teams + LeagueSettings inline
// (aggregate boundary).
type Reader interface {
	Get(ctx context.Context, id uuid.UUID) (*League, error)
	List(ctx context.Context, seasonID int) ([]*League, error)
}

// Writer is the write-side capability. Only postgres implements it.
// Save persists the entire aggregate transactionally (League + Teams +
// LeagueSettings).
type Writer interface {
	Save(ctx context.Context, l *League) error
}

// ReadWriter is the full capability.
type ReadWriter interface {
	Reader
	Writer
}
