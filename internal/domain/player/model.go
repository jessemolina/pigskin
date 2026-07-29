package player

import (
	"time"

	"github.com/google/uuid"
)

// Position is a fantasy-eligible role.
type Position string

const (
	PositionQB  Position = "QB"
	PositionRB  Position = "RB"
	PositionWR  Position = "WR"
	PositionTE  Position = "TE"
	PositionK   Position = "K"
	PositionDEF Position = "DEF"
)

// NFLTeam is the real NFL team's short abbreviation ("KC", "BUF", "SF").
// Kept as a value type instead of an enum so unknown teams don't crash
// translation (sources occasionally introduce new abbreviations).
type NFLTeam string

// InjuryStatus captures the player's availability for the coming game.
type InjuryStatus string

const (
	InjuryHealthy      InjuryStatus = "healthy"
	InjuryQuestionable InjuryStatus = "questionable"
	InjuryDoubtful     InjuryStatus = "doubtful"
	InjuryOut          InjuryStatus = "out"
	InjuryIR           InjuryStatus = "IR"
)

// Player is the aggregate root. Cross-season, cross-league.
type Player struct {
	// ID is pigskin's canonical synthetic UUID per ADR-007. Source-native
	// identifiers (Sleeper's, Yahoo's, etc.) live in the player_source_ids
	// alias table and are resolved by adapters in internal/data/{source}/.
	ID uuid.UUID

	FullName     string
	FirstName    string
	LastName     string
	Position     Position
	NFLTeam      NFLTeam
	InjuryStatus InjuryStatus

	// ByeWeek is season-scoped attribute parked on Player for v0.1.0
	// (single active season). If pigskin goes multi-season live, move to
	// player_season_attributes per docs/design/ontology.md#3.
	ByeWeek int

	// Active flags the roster-status of a Player — false for retired,
	// released, or otherwise not on any NFL roster. Distinct from
	// InjuryStatus, which describes availability for the next game.
	Active bool

	LastSyncedAt time.Time
}

// Filter narrows a List query. Empty-valued fields are ignored.
type Filter struct {
	Position     Position
	InjuryStatus InjuryStatus
	NFLTeam      NFLTeam
}
