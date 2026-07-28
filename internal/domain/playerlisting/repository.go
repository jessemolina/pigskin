package playerlisting

import "context"

// Reader is the read-side capability for PlayerListing.
type Reader interface {
	List(ctx context.Context, filter Filter) ([]*PlayerListing, error)
}

// Writer is the write-side capability. Only postgres implements it.
type Writer interface {
	Save(ctx context.Context, pl *PlayerListing) error
	SaveBatch(ctx context.Context, pls []*PlayerListing) error
}

// ReadWriter is the full capability.
type ReadWriter interface {
	Reader
	Writer
}
