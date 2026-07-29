package playerweekview

import "errors"

// Sentinel errors surfaced to callers. Wrap with fmt.Errorf("...: %w", ...)
// when adding context; callers use errors.Is to match.
var (
	// ErrNotFound is returned when no PlayerWeekView matches the requested
	// composite key.
	ErrNotFound = errors.New("playerweekview: not found")

	// ErrInvalidScoringFormat is returned by translators when the source
	// returns a scoring format outside the standard/ppr/half_ppr set.
	ErrInvalidScoringFormat = errors.New("playerweekview: invalid scoring format")

	// ErrInvalidTier is returned by translators when the source returns
	// a narrative tier outside the recognized enum.
	ErrInvalidTier = errors.New("playerweekview: invalid tier")

	// ErrInvalidGrade is returned by translators when the source returns
	// a grade outside the Elite / Above Average / Average / Below Average /
	// Weak set.
	ErrInvalidGrade = errors.New("playerweekview: invalid grade")

	// ErrInvalidWeek is returned when a caller supplies a week outside
	// the 0..22 range (0=preseason, 1..18 regular, 19..22 playoffs).
	ErrInvalidWeek = errors.New("playerweekview: invalid week")
)
