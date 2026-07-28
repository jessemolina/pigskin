package player

import (
	"context"

	"github.com/google/uuid"
)

// Reader is the read-side capability for Player. Sleeper (v0.1.0 primary
// source) and postgres (canonical store) both implement it.
type Reader interface {
	Get(ctx context.Context, id uuid.UUID) (*Player, error)
	List(ctx context.Context, filter Filter) ([]*Player, error)
}

// Writer is the write-side capability. Only postgres implements it —
// pigskin does not write back to source platforms (mirror-only per ADR-006).
type Writer interface {
	Save(ctx context.Context, p *Player) error
	// SaveBatch is a bulk upsert; efficient path for full-source sync.
	SaveBatch(ctx context.Context, ps []*Player) error
}

// ReadWriter is the full capability.
type ReadWriter interface {
	Reader
	Writer
}
