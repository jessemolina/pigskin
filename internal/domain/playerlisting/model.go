package playerlisting

import "time"

// Availability is the roster status of a player within a league.
type Availability string

const (
	AvailabilityDrafted    Availability = "drafted"
	AvailabilityAvailable  Availability = "available"
	AvailabilityOnWaivers  Availability = "on_waivers"
)

// PlayerListing is the aggregate root. Identity is composite:
// (LeagueID, PlayerID). No synthetic surrogate id.
type PlayerListing struct {
	LeagueID string
	PlayerID string

	// Ranking is source-provided overall rank across all players in the
	// pool (may be nil if the source hasn't published one).
	Ranking int
	// PositionRank is rank within the player's position.
	PositionRank int
	// ADP is the Average Draft Position across drafts covered by the
	// source (may be zero if not published).
	ADP float64
	// ProjectedSeasonPoints is the source's projection under this
	// league's scoring rules.
	ProjectedSeasonPoints float64
	// OwnershipPct is the fraction of leagues (0.0..1.0) where this
	// player is on a roster.
	OwnershipPct float64

	Availability Availability

	// OnTeamID is the Team.ID that has drafted this player, or empty
	// string if Availability != drafted.
	OnTeamID string

	LastSyncedAt time.Time
}

// Filter narrows a List query.
type Filter struct {
	// LeagueID scopes to a single league. Required for meaningful reads
	// (PlayerListing is per-league by definition).
	LeagueID string

	// Position filters to a single position. Empty = any.
	// Uses the player.Position value type — packages that import both
	// declare the string literal or convert.
	Position string

	// Availability filters by roster status. Empty = any.
	Availability Availability

	// MaxRank filters to listings with Ranking <= MaxRank. Zero = no cap.
	MaxRank int
}
