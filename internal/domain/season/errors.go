package season

import "errors"

// Sentinel errors surfaced to callers. Wrap with fmt.Errorf("...: %w", ...)
// when adding context; callers use errors.Is to match.
var (
	// ErrNotFound is returned when no season matches the requested id or
	// no season has IsCurrent=true.
	ErrNotFound = errors.New("season: not found")
)
