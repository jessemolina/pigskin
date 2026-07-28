package draft

import "context"

// Reader is the read-side capability for Draft.
type Reader interface {
	Get(ctx context.Context, id string) (*Draft, error)
	GetByLeagueID(ctx context.Context, leagueID string) (*Draft, error)
}

// Writer is the write-side capability. Only postgres implements it.
// Save persists the aggregate transactionally (Draft + Picks).
type Writer interface {
	Save(ctx context.Context, d *Draft) error
}

// ReadWriter is the full capability.
type ReadWriter interface {
	Reader
	Writer
}
