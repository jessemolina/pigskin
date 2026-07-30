package projectedplayerweek

import (
	"time"

	"github.com/google/uuid"
)

// ProjectedPlayerWeek is the aggregate root. Identity is composite:
// (SeasonID, Week, PlayerID). Fields hold source-neutral projected raw
// stats — the same NFL categories [playerweekstat.PlayerWeekStat]
// carries as ints for actuals, held here as float64s because projections
// are expected values (e.g., 4287.3 passing yards).
//
// biz.ComputeProjectedFantasyPoints multiplies this line against a
// league's [league.ScoringSettings] to produce per-league projected
// points on demand. The aggregate itself carries no computed points —
// that would couple projections to a specific league's rules.
//
// Fumble semantics: FantasyPros publishes total projected `fumbles` (all
// fumbles), not `fumbles_lost` (the fantasy-relevant subset). This field
// stores what the source publishes; scoring rules treat it as the
// fumbles-lost approximation. Callers that need distinction should
// consult per-source documentation.
type ProjectedPlayerWeek struct {
	SeasonID int
	Week     int
	PlayerID uuid.UUID

	// Passing.
	PassAttempts    float64
	PassCompletions float64
	PassYards       float64
	PassTDs         float64
	PassInts        float64

	// Rushing.
	RushAttempts float64
	RushYards    float64
	RushTDs      float64

	// Receiving.
	Targets    float64
	Receptions float64
	RecYards   float64
	RecTDs     float64

	// Misc offense. Fumbles is total projected fumbles per the source
	// (see aggregate doc); TwoPointConversions is projected 2PC.
	Fumbles             float64
	TwoPointConversions float64

	// Kicking — populated on K rows. FantasyPros publishes only totals,
	// not distance-split; distance-aware kicker projections are a future
	// aggregate extension.
	FGMade      float64
	FGAttempts  float64
	XPMade      float64

	// Defense / Special Teams — populated on DEF rows.
	Sacks        float64
	Ints         float64
	FumRec       float64
	DefensiveTDs float64
	Safeties     float64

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
