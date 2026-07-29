package playerweekstat

import (
	"context"

	"github.com/google/uuid"
)

// Key is the composite identity of a PlayerWeekStat row.
type Key struct {
	SeasonID int
	Week     int
	PlayerID uuid.UUID
}

// Reader is the read-side capability for PlayerWeekStat. FantasyPros
// (`/nfl/{season}/player-points`) is primary in v0.1.0; Sleeper stats
// are fallback/cross-check per ADR-010. Postgres also implements Reader
// as the canonical query surface.
type Reader interface {
	Get(ctx context.Context, k Key) (*PlayerWeekStat, error)
	List(ctx context.Context, filter Filter) ([]*PlayerWeekStat, error)
}

// Writer is the write-side capability. Only postgres implements it —
// pigskin does not write back to source platforms (mirror-only per
// ADR-006 as amended by ADR-010).
type Writer interface {
	Save(ctx context.Context, s *PlayerWeekStat) error
	// SaveBatch is a bulk upsert; efficient path for full-week syncs.
	SaveBatch(ctx context.Context, ss []*PlayerWeekStat) error
}

// ReadWriter is the full capability.
type ReadWriter interface {
	Reader
	Writer
}
