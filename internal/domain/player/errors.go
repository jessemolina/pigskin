package player

import "errors"

var (
	// ErrNotFound is returned when no player matches the requested id.
	ErrNotFound = errors.New("player: not found")

	// ErrInvalidPosition is returned by translators when the source
	// returns a position outside the QB/RB/WR/TE/K/DEF set.
	ErrInvalidPosition = errors.New("player: invalid position")
)
