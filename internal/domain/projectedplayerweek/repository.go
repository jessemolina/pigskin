package projectedplayerweek

import (
	"context"

	"github.com/google/uuid"
)

// Key is the composite identity of a ProjectedPlayerWeek row.
type Key struct {
	SeasonID int
	Week     int
	PlayerID uuid.UUID
}

// Reader is the read-side capability for the canonical store — postgres
// today. Get and List are cheap primary-key/index reads.
type Reader interface {
	Get(ctx context.Context, k Key) (*ProjectedPlayerWeek, error)
	List(ctx context.Context, filter Filter) ([]*ProjectedPlayerWeek, error)
}

// Upstream is the source-adapter capability — the anti-corruption seam
// per ADR-002. Source adapters (FantasyPros today; Sleeper, scout
// loaders later) implement Upstream and return partial rows populated
// only with the stat categories their source publishes. Upstream has no
// Get — sources are keyed on wire-native identifiers rather than the
// canonical composite Key. See ADR-013.
type Upstream interface {
	List(ctx context.Context, filter Filter) ([]*ProjectedPlayerWeek, error)
}

// Writer is the write-side capability. Only postgres implements it —
// pigskin does not write projections back to source platforms
// (mirror-only per ADR-006).
type Writer interface {
	Save(ctx context.Context, v *ProjectedPlayerWeek) error
	// SaveBatch is a bulk upsert; efficient path for full-week syncs.
	SaveBatch(ctx context.Context, vs []*ProjectedPlayerWeek) error
}

// ReadWriter is the full canonical-store capability.
type ReadWriter interface {
	Reader
	Writer
}
