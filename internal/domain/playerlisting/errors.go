package playerlisting

import "errors"

var (
	// ErrInvalidAvailability is returned by translators when the source
	// returns a status outside the drafted/available/on_waivers set.
	ErrInvalidAvailability = errors.New("playerlisting: invalid availability")
)
