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

// Reader is the read-side capability for the canonical store — postgres
// (and, later, a cache decorator in front of it). Keyed on the composite
// Key; both Get and List are cheap primary-key/index reads.
type Reader interface {
	Get(ctx context.Context, k Key) (*PlayerWeekView, error)
	List(ctx context.Context, filter Filter) ([]*PlayerWeekView, error)
}

// Upstream is the source-adapter capability — the anti-corruption seam
// per ADR-002. Source adapters (FantasyPros, Sleeper, Claude/ChatGPT
// scout loaders) implement Upstream and return partial *PlayerWeekView
// values populated only with the fields their source knows about; biz
// merges partials per ADR-007 §5. Upstream has no Get — sources are
// keyed on wire-native identifiers rather than the composite canonical
// Key. See ADR-013.
type Upstream interface {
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

// ReadWriter is the full canonical-store capability.
type ReadWriter interface {
	Reader
	Writer
}
