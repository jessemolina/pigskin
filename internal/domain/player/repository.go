package player

import (
	"context"

	"github.com/google/uuid"
)

// Reader is the read-side capability for the canonical store — postgres
// (and, later, a cache decorator in front of it). Keyed on pigskin's
// canonical UUID; both Get and List are cheap primary-key/index reads.
type Reader interface {
	Get(ctx context.Context, id uuid.UUID) (*Player, error)
	List(ctx context.Context, filter Filter) ([]*Player, error)
}

// Upstream is the source-adapter capability — the anti-corruption seam
// per ADR-002. Source adapters (Sleeper, FantasyPros, Yahoo, ...)
// implement Upstream and return partial *Player values populated only
// with the fields their source knows about; biz merges partials per
// ADR-007 §5. Upstream has no Get — sources are keyed on wire-native
// identifiers, and no consumer of pigskin asks a source for a specific
// canonical UUID. See ADR-013.
type Upstream interface {
	List(ctx context.Context, filter Filter) ([]*Player, error)
}

// Writer is the write-side capability. Only postgres implements it —
// pigskin does not write back to source platforms (mirror-only per ADR-006).
type Writer interface {
	Save(ctx context.Context, p *Player) error
	// SaveBatch is a bulk upsert; efficient path for full-source sync.
	SaveBatch(ctx context.Context, ps []*Player) error
}

// ReadWriter is the full canonical-store capability.
type ReadWriter interface {
	Reader
	Writer
}
