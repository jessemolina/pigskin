package league

import (
	"time"

	"github.com/google/uuid"
)

// DraftStatus is the lifecycle of the league's draft.
type DraftStatus string

const (
	DraftPredraft   DraftStatus = "predraft"
	DraftInProgress DraftStatus = "in_progress"
	DraftComplete   DraftStatus = "complete"
)

// League is the aggregate root.
type League struct {
	// ID is pigskin's canonical synthetic UUID per ADR-007. Source-native
	// external keys live in the league_source_ids alias table; the domain
	// carries no source vocabulary.
	ID uuid.UUID

	SeasonID    int
	Name        string
	NumTeams    int
	CurrentWeek int
	DraftStatus DraftStatus

	Settings LeagueSettings
	Teams    []Team

	LastSyncedAt time.Time
}

// LeagueSettings is an entity within the League aggregate — one per league,
// no independent identity.
type LeagueSettings struct {
	Scoring ScoringSettings
	Roster  RosterConfig
}

// ScoringSettings maps source-provided stat IDs to point values under this
// league's scoring rules. Modeled as an opaque map because different
// sources use different stat ID namespaces; per-source translation lives
// in internal/data/{source}/league.go.
type ScoringSettings struct {
	StatModifiers map[int]float64
}

// RosterConfig is the required position mix for a team's roster
// (e.g., "QB": 1, "RB": 2, "WR": 2, "FLEX": 1, "BN": 6).
type RosterConfig struct {
	Positions map[string]int
}

// Team is an entity within the League aggregate. Referenced from
// PlayerListing.OnTeamID and DraftPick.TeamID by canonical UUID.
type Team struct {
	// ID is pigskin's canonical synthetic UUID per ADR-007.
	ID uuid.UUID

	Name          string
	ManagerName   string
	Wins          int
	Losses        int
	PointsFor     float64
	PointsAgainst float64
	PlayoffSeed   int
	DraftPosition int
}
