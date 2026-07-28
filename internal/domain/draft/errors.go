package draft

import "errors"

var (
	// ErrNotFound is returned when no draft matches the requested id or
	// league id.
	ErrNotFound = errors.New("draft: not found")

	// ErrInvalidStatus is returned by translators when the source
	// returns a status outside the predraft/in_progress/complete set.
	ErrInvalidStatus = errors.New("draft: invalid status")

	// ErrInvalidType is returned by translators when the source returns
	// a draft type outside the snake/auction set.
	ErrInvalidType = errors.New("draft: invalid type")
)
