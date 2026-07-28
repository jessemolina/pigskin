package draft

import "time"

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

// Draft is the aggregate root. Identity is source-anchored: Draft.ID =
// League.ID for v0.1.0 (Yahoo's 1:1 relationship).
type Draft struct {
	// ID is the source-anchored external key (equals League.ID in v0.1.0).
	ID string

	// LeagueID references the League this draft belongs to.
	LeagueID string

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

	// TeamID references the Team that made the pick (Team.ID).
	TeamID string

	// PlayerID references the Player picked (Player.ID).
	PlayerID string

	// Cost is set for auction drafts; zero for snake drafts.
	Cost float64

	// PickedAt is when this pick was recorded. May be zero for auction
	// drafts where the source doesn't record per-pick timing.
	PickedAt time.Time
}
