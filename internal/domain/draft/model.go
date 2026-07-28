package draft

import (
	"time"

	"github.com/google/uuid"
)

// Status is the lifecycle of a draft.
type Status string

const (
	StatusPredraft   Status = "predraft"
	StatusInProgress Status = "in_progress"
	StatusComplete   Status = "complete"
)

// Type distinguishes snake drafts from auction drafts.
type Type string

const (
	TypeSnake   Type = "snake"
	TypeAuction Type = "auction"
)

// Draft is the aggregate root.
type Draft struct {
	// ID is pigskin's canonical synthetic UUID per ADR-007.
	ID uuid.UUID

	// LeagueID references the League this draft belongs to (canonical UUID).
	LeagueID uuid.UUID

	Status    Status
	Type      Type
	StartedAt time.Time
	// CompletedAt is zero when the draft is in progress or predraft.
	CompletedAt time.Time

	// Picks is the ordered list of DraftPick entities, sorted by
	// PickNumber. Empty for predraft leagues.
	Picks []Pick
}

// Pick is an entity within the Draft aggregate. Identity is composite:
// (DraftID, PickNumber). No independent existence outside the aggregate.
type Pick struct {
	PickNumber int
	Round      int

	// TeamID references the Team that made the pick (canonical UUID).
	TeamID uuid.UUID

	// PlayerID references the Player picked (canonical UUID).
	PlayerID uuid.UUID

	// Cost is set for auction drafts; zero for snake drafts.
	Cost float64

	// PickedAt is when this pick was recorded. May be zero for auction
	// drafts where the source doesn't record per-pick timing.
	PickedAt time.Time
}
