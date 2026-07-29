package playerweekview

import (
	"context"

	"github.com/google/uuid"
)

// Key is the composite identity of a PlayerWeekView row. Passed to Get so
// callers do not have to construct a partial [PlayerWeekView] just to
// look one up.
type Key struct {
	SeasonID      int
	Week          int
	PlayerID      uuid.UUID
	ScoringFormat ScoringFormat
}

// Reader is the read-side capability for PlayerWeekView. Source adapters
// (FantasyPros, Sleeper, Claude/ChatGPT scout loaders) implement Reader
// as partial contributions per ADR-007 §5; postgres also implements
// Reader as the canonical query surface.
type Reader interface {
	Get(ctx context.Context, k Key) (*PlayerWeekView, error)
	List(ctx context.Context, filter Filter) ([]*PlayerWeekView, error)
}

// Writer is the write-side capability. Only postgres implements it —
// pigskin does not write back to source platforms (mirror-only per
// ADR-006). Adapters never call Save; biz merges partial contributions
// and issues a single Writer call per row.
type Writer interface {
	Save(ctx context.Context, v *PlayerWeekView) error
	// SaveBatch is a bulk upsert; efficient path for full-week syncs
	// against FantasyPros.
	SaveBatch(ctx context.Context, vs []*PlayerWeekView) error
}

// ReadWriter is the full capability.
type ReadWriter interface {
	Reader
	Writer
}
