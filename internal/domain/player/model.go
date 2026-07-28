package player

import "time"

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
// translation (Yahoo occasionally introduces new abbreviations).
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
	// ID is the source-anchored key (Yahoo player key in v0.1.0).
	ID string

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

	LastSyncedAt time.Time
}

// Filter narrows a List query. Empty-valued fields are ignored.
type Filter struct {
	// LeagueExternalKey scopes the query to players available in a given
	// league. Required by the yahoo Reader (Yahoo's player endpoint is
	// league-scoped); optional for the postgres Reader (which stores
	// players cross-league).
	LeagueExternalKey string

	Position     Position
	InjuryStatus InjuryStatus
	NFLTeam      NFLTeam
}
