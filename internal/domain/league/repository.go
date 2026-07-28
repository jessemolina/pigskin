package league

import "context"

// Reader is the read-side capability for League. Both yahoo and postgres
// implement it. Reads include Teams + LeagueSettings inline (aggregate
// boundary).
type Reader interface {
	Get(ctx context.Context, id string) (*League, error)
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
