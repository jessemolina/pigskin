package season

import "context"

// Reader is the read-side capability for Season. Both postgres (canonical
// store) and — in future — operator-tooling adapters may implement it.
type Reader interface {
	Get(ctx context.Context, id int) (*Season, error)
	GetCurrent(ctx context.Context) (*Season, error)
	List(ctx context.Context) ([]*Season, error)
}

// Writer is the write-side capability for Season. Only postgres implements
// it in v0.1.0. Save is upsert-shaped so idempotent re-runs are safe.
type Writer interface {
	Save(ctx context.Context, s *Season) error
}

// ReadWriter is the full capability. Sync-adjacent code takes ReadWriter;
// query handlers take Reader.
type ReadWriter interface {
	Reader
	Writer
}
