package league

import "time"

// Source names the external platform this league is mirrored from.
type Source string

const (
	SourceYahoo Source = "yahoo"
	SourceESPN  Source = "espn"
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
	// ID is the source-anchored external key (Yahoo league key in v0.1.0,
	// e.g., "449.l.12345"). Uniqueness enforced by (source, id) in schema.
	ID string

	SeasonID    int
	Source      Source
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

// ScoringSettings maps Yahoo/ESPN stat IDs to point values under this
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
// PlayerListing.OnTeamID and DraftPick.TeamID by external key (Team.ID).
type Team struct {
	// ID is the source-anchored external key (e.g., "449.l.12345.t.5").
	ID string

	Name          string
	ManagerName   string
	Wins          int
	Losses        int
	PointsFor     float64
	PointsAgainst float64
	PlayoffSeed   int
	DraftPosition int
}
