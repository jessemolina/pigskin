package player

import "context"

// Reader is the read-side capability for Player. Both yahoo (mirrored from
// source) and postgres (canonical store) implement it.
type Reader interface {
	Get(ctx context.Context, id string) (*Player, error)
	List(ctx context.Context, filter Filter) ([]*Player, error)
}

// Writer is the write-side capability. Only postgres implements it —
// pigskin does not write back to Yahoo (mirror-only per ADR-006).
type Writer interface {
	Save(ctx context.Context, p *Player) error
	// SaveBatch is a bulk upsert; efficient path for full-league sync.
	SaveBatch(ctx context.Context, ps []*Player) error
}

// ReadWriter is the full capability.
type ReadWriter interface {
	Reader
	Writer
}
