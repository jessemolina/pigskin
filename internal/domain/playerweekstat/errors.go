package playerweekstat

import "errors"

// Sentinel errors surfaced to callers. Wrap with fmt.Errorf("...: %w", ...)
// when adding context; callers use errors.Is to match.
var (
	// ErrNotFound is returned when no PlayerWeekStat matches the requested
	// composite key.
	ErrNotFound = errors.New("playerweekstat: not found")

	// ErrInvalidWeek is returned when a caller supplies a week outside
	// the 1..22 range. Unlike PlayerWeekView, PlayerWeekStat has no
	// week=0 — real-game stats do not exist for a preseason draft
	// snapshot.
	ErrInvalidWeek = errors.New("playerweekstat: invalid week")
)
