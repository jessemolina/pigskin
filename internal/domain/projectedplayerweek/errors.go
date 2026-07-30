package projectedplayerweek

import "errors"

// Sentinel errors surfaced to callers. Wrap with fmt.Errorf("...: %w", ...)
// when adding context; callers use errors.Is to match.
var (
	// ErrNotFound is returned when no ProjectedPlayerWeek matches the
	// requested composite key.
	ErrNotFound = errors.New("projectedplayerweek: not found")

	// ErrInvalidWeek is returned when a caller supplies a week outside
	// the 0..22 range (0=preseason, 1..18 regular, 19..22 playoffs).
	ErrInvalidWeek = errors.New("projectedplayerweek: invalid week")
)
