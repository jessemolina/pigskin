package playerweekstat

import (
	"time"

	"github.com/google/uuid"
)

// PlayerWeekStat is the aggregate root. Identity is composite:
// (SeasonID, Week, PlayerID). Not ScoringFormat-scoped — raw stats are
// league-agnostic.
//
// Position-conditional fields: a QB row populates passing + a little
// rushing, an RB rushing + receiving, a WR/TE receiving, a K kicking,
// a DEF the defensive block. Unpopulated fields stay zero; the type
// stays flat so a single query returns any position.
type PlayerWeekStat struct {
	SeasonID int
	Week     int
	PlayerID uuid.UUID

	// Passing.
	PassAttempts    int
	PassCompletions int
	PassYards       int
	PassTDs         int
	PassInts        int

	// Rushing.
	RushAttempts int
	RushYards    int
	RushTDs      int

	// Receiving.
	Targets    int
	Receptions int
	RecYards   int
	RecTDs     int

	// Misc offense.
	FumblesLost         int
	TwoPointConversions int

	// Kicking — populated for K.
	FGMade      int
	FGAttempts  int
	XPMade      int
	FGMade0to39 int
	FGMade40to49 int
	FGMade50Plus int

	// Defense / Special Teams — populated for DEF.
	Sacks         int
	Ints          int
	FumRec        int
	DefensiveTDs  int
	Safeties      int
	PointsAllowed int
	YardsAllowed  int

	LastSyncedAt time.Time
}

// Filter narrows a List query. Zero-valued fields are ignored. At least
// one of SeasonID or PlayerID SHOULD be set — an unfiltered list scans
// the whole aggregate.
type Filter struct {
	SeasonID int
	Week     int
	PlayerID uuid.UUID
}
