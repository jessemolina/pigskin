package season

import "time"

// Season is the NFL year that scopes League, PlayerListing, Draft.
// Cross-referenced via SeasonID from League.
type Season struct {
	// ID is the four-digit year (e.g., 2026). This is the domain identity,
	// not a synthetic surrogate.
	ID int

	// YahooGameKey is Yahoo's identifier for the season's NFL game
	// (e.g., "nfl.2026"). Kept on Season so the anti-corruption seam in
	// internal/data/yahoo/ can translate without a separate lookup.
	YahooGameKey string

	// IsCurrent marks the single active season for the current NFL year.
	// Enforced unique via a partial index on the seasons table.
	IsCurrent bool

	// RegularWeeks is the count of regular-season weeks (typically 18).
	RegularWeeks int

	// PlayoffStart is the week number when playoffs begin (typically 15).
	PlayoffStart int

	// UpdatedAt is the last time this row was written.
	UpdatedAt time.Time
}
