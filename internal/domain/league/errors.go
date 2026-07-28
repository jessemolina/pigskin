package league

import "errors"

var (
	// ErrNotFound is returned when no league matches the requested id.
	ErrNotFound = errors.New("league: not found")

	// ErrInvalidSource is returned when a caller passes a Source value
	// outside the yahoo/espn set.
	ErrInvalidSource = errors.New("league: invalid source")

	// ErrInvalidDraftStatus is returned by translators when the source
	// returns a status outside the predraft/in_progress/complete set.
	ErrInvalidDraftStatus = errors.New("league: invalid draft status")
)
